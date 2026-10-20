package appui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"rubick/internal/docker"
	"rubick/internal/ui/icons"
)

// 容器文件 tab（映射表 containers detail 的 files；CopyFromContainer 浏览 +
// 下载到本地 + 上传到当前目录）。挂载的路径浏览经容器 tar，只读。

// filesViewState 文件 tab 状态
type filesViewState struct {
	path    string // 当前目录（"/" 起始）
	items   []docker.ContainerFile
	loading bool
	err     string
	list    ui.ListState
	rows    []docker.ContainerFile // 当前帧渲染顺序
	busy    string                 // 进行中的操作提示（下载/上传）
}

// containerFilesView 文件 tab
func (app *App) containerFilesView(c *ui.Context) {
	d := &app.detailPage
	f := &d.files
	if f.path == "" {
		f.path = "/"
		app.loadContainerFiles()
	}
	t := c.Theme()

	// 路径工具条
	ui.Row(c).Gap(8).AlignItems(ui.Center).Padding(0, 20, 8, 20).Children(func() {
		if f.path != "/" {
			ui.Button(c, "").Tooltip("上级目录").OnClick(func() {
				f.path = filepath.Dir(strings.TrimSuffix(f.path, "/"))
				if f.path == "" || !strings.HasPrefix(f.path, "/") {
					f.path = "/"
				}
				app.loadContainerFiles()
			}).Children(func() {
				ui.Icon(c, icons.ArrowLeft)
			})
		}
		ui.Text(c, f.path).Font(logFontFamily).FontSize(12).Grow(1).SingleLine()
		if f.busy != "" {
			ui.Spinner(c)
			ui.Text(c, f.busy).FontSize(12).TextColor(t.TextMuted)
		}
		ui.Button(c, "").Tooltip("刷新").OnClick(app.loadContainerFiles).Children(func() {
			ui.Icon(c, icons.Refresh)
		})
		ui.PrimaryButton(c, "").OnClick(func() { app.pickUploadFiles() }).Children(func() {
			ui.Icon(c, icons.Plus)
			ui.Text(c, "上传到此目录")
		})
	})

	if f.err != "" {
		errorBanner(c, f.err, "", app.loadContainerFiles)
	}

	if f.loading && len(f.items) == 0 {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c)
			ui.Text(c, "读取目录…").TextColor(t.TextMuted)
		})
		return
	}

	f.rows = f.items
	cols := []ui.TableColumn{
		{Title: "名称"},
		{Title: "大小", Width: 100, Align: ui.End},
		{Title: "权限", Width: 110},
		{Title: "修改时间", Width: 150},
	}
	f.list.Key = func(i int) any { return f.rows[i].Path }
	tb := ui.Table(c, &f.list, cols, len(f.rows), func(row, col int) {
		file := f.rows[row]
		switch col {
		case 0:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if file.IsDir {
					ui.Icon(c, icons.Folder).TextColor(t.Accent)
				}
				name := ui.Text(c, file.Name).SingleLine()
				if file.IsDir {
					// 目录单击即进入（双击/回车亦可，见下方 Submitted）
					name.Cursor(ui.CursorPointer).OnClick(func() {
						f.path = strings.TrimSuffix(file.Path, "/")
						app.loadContainerFiles()
					})
				}
			}).ContextMenu(func(m *ui.Menu) {
				if file.IsDir {
					if m.Item("打开目录").Chosen() {
						f.path = strings.TrimSuffix(file.Path, "/")
						app.loadContainerFiles()
					}
					return
				}
				if m.Item("下载到…").Chosen() {
					app.downloadContainerFile(file)
				}
			})
		case 1:
			if file.IsDir {
				ui.Text(c, "—").TextColor(t.TextMuted)
			} else {
				ui.Text(c, humanSize(file.Size))
			}
		case 2:
			ui.Text(c, file.Mode).TextColor(t.TextMuted)
		case 3:
			ui.Text(c, formatTime(file.ModTime)).TextColor(t.TextMuted)
		}
	}).Grow(1)

	// 回车/双击：目录进入，文件下载
	if tb.Submitted() && f.list.Selected != nil &&
		*f.list.Selected >= 0 && *f.list.Selected < len(f.rows) {
		sel := f.rows[*f.list.Selected]
		if sel.IsDir {
			f.path = strings.TrimSuffix(sel.Path, "/")
			app.loadContainerFiles()
		} else {
			app.downloadContainerFile(sel)
		}
	}

	if len(f.rows) == 0 && !f.loading && f.err == "" {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "目录为空").TextColor(t.TextMuted)
		})
	}
}

// loadContainerFiles 后台读取当前目录。
func (app *App) loadContainerFiles() {
	d := &app.detailPage
	f := &d.files
	if f.loading || app.win == nil {
		return
	}
	hostID, id, path := d.hostID, d.id, f.path
	f.loading = true
	go func() {
		items, err := app.svc.ContainerFiles(context.Background(), hostID, id, path)
		app.update(func() {
			f.loading = false
			if d.hostID != hostID || d.id != id || f.path != path {
				return
			}
			if err != nil {
				f.err = err.Error()
				f.items = nil
				return
			}
			f.err = ""
			f.items = items
		})
	}()
}

// downloadContainerFile 选择保存位置并下载（对话框与下载都在 goroutine）。
func (app *App) downloadContainerFile(file docker.ContainerFile) {
	d := &app.detailPage
	if d.files.busy != "" {
		return
	}
	hostID, id, path, name := d.hostID, d.id, file.Path, file.Name
	go func() {
		dest, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
			Title:       "保存到…",
			DefaultPath: name,
		})
		if err != nil || dest == "" {
			app.update(func() { d.files.busy = "" })
			return
		}
		app.update(func() { d.files.busy = "下载 " + name })
		dl, err := app.svc.DownloadContainerFile(context.Background(), hostID, id, path)
		if err == nil {
			err = os.WriteFile(dest, dl.Content, 0o644)
		}
		app.update(func() {
			d.files.busy = ""
			if err != nil {
				app.showToast("下载失败：" + err.Error())
				return
			}
			app.showToast("已保存到 " + filepath.Base(dest))
		})
	}()
}

// pickUploadFiles 选择本地文件并上传到当前容器目录。
func (app *App) pickUploadFiles() {
	d := &app.detailPage
	if d.files.busy != "" {
		return
	}
	hostID, id, dstDir := d.hostID, d.id, d.files.path
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Title:    "选择要上传的文件",
			Multiple: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		app.update(func() { d.files.busy = fmt.Sprintf("上传 %d 个文件", len(paths)) })
		items := make([]docker.UploadFileItem, 0, len(paths))
		for _, p := range paths {
			data, rerr := os.ReadFile(p)
			if rerr != nil {
				err = rerr
				break
			}
			items = append(items, docker.UploadFileItem{
				Name:    filepath.Base(p),
				Content: data,
			})
		}
		if err == nil {
			err = app.svc.UploadContainerFiles(context.Background(), hostID, id, dstDir, items)
		}
		app.update(func() {
			d.files.busy = ""
			if err != nil {
				app.showToast("上传失败：" + err.Error())
				return
			}
			app.showToast("上传完成")
			app.loadContainerFiles()
		})
	}()
}
