package docker

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	containerTypes "github.com/docker/docker/api/types/container"
)

// ContainerFile 容器内文件信息
type ContainerFile struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	IsDir      bool   `json:"is_dir"`
	IsSymlink  bool   `json:"is_symlink"`
	Size       int64  `json:"size"`
	Mode       string `json:"mode"`
	ModTime    int64  `json:"mod_time"`
	LinkTarget string `json:"link_target,omitempty"`
}

// ListContainerFiles 列出容器内目录内容
// path 可以是目录或文件；返回直接子项（或单个文件信息）
func (s *ContainerService) ListFiles(ctx context.Context, containerID, p string) ([]ContainerFile, error) {
	if p == "" {
		p = "/"
	}

	reader, _, err := s.client.CopyFromContainer(ctx, containerID, p)
	if err != nil {
		return nil, fmt.Errorf("读取容器路径失败: %w", err)
	}
	defer reader.Close()

	return parseContainerTar(reader, p)
}

// parseContainerTar 解析容器复制出的 tar 流，返回目录列表（或单文件）
func parseContainerTar(reader io.Reader, reqPath string) ([]ContainerFile, error) {
	tr := tar.NewReader(reader)

	// 读取第一个条目：通常是目录本身或单个文件
	first, err := tr.Next()
	if err == io.EOF {
		return []ContainerFile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("解析目录内容失败: %w", err)
	}
	firstFile := tarEntryToFile(first, reqPath)

	// 尝试读取第二个条目判断是否为目录
	second, err := tr.Next()
	if err == io.EOF {
		// 只有一个条目：若是文件则返回单文件列表
		if !firstFile.IsDir {
			return []ContainerFile{firstFile}, nil
		}
		return []ContainerFile{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("解析目录内容失败: %w", err)
	}

	// 目录模式：first 是目录本身，从 second 开始是子项
	prefix := strings.TrimSuffix(first.Name, "/") + "/"
	files := []ContainerFile{}
	seen := map[string]bool{}

	process := func(header *tar.Header) {
		rel := strings.TrimPrefix(header.Name, prefix)
		rel = strings.TrimPrefix(rel, "./")
		rel = strings.TrimPrefix(rel, "/")
		// 目录条目名带尾部斜杠（如 "sub/"），必须先剥掉再判断层级，
		// 否则所有子目录都会被下面的 Contains("/",) 误杀
		rel = strings.TrimSuffix(rel, "/")
		// 只保留直接子项
		if rel == "" || strings.Contains(rel, "/") {
			return
		}
		if seen[rel] {
			return
		}
		seen[rel] = true
		files = append(files, tarEntryToFile(header, path.Join(reqPath, rel)))
	}

	process(second)
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("解析目录内容失败: %w", err)
		}
		process(header)
	}

	return files, nil
}

// tarEntryToFile 将 tar 条目转换为文件信息；absPath 为该条目自身的绝对路径
//（首条目 = 请求路径本身，子项 = 父目录 + 相对名）。
func tarEntryToFile(header *tar.Header, absPath string) ContainerFile {
	name := strings.TrimSuffix(header.Name, "/")
	base := path.Base(name)
	if base == "." || base == "/" || base == "" {
		base = name
	}
	return ContainerFile{
		Name:       base,
		Path:       absPath,
		IsDir:      header.FileInfo().IsDir(),
		IsSymlink:  header.Typeflag == tar.TypeSymlink || header.Typeflag == tar.TypeLink,
		Size:       header.Size,
		Mode:       header.FileInfo().Mode().String(),
		ModTime:    header.ModTime.Unix(),
		LinkTarget: header.Linkname,
	}
}

// ContainerDownload 容器内路径下载结果
type ContainerDownload struct {
	IsDir    bool   `json:"-"`
	Filename string `json:"-"`
	Content  []byte `json:"-"`
}

// maxDownloadSize 下载大小上限（512MB）
const maxDownloadSize = 512 << 20

// Download 下载容器内路径：文件返回内容，目录返回 tar 字节
func (s *ContainerService) Download(ctx context.Context, containerID, p string) (*ContainerDownload, error) {
	reader, _, err := s.client.CopyFromContainer(ctx, containerID, p)
	if err != nil {
		return nil, fmt.Errorf("读取容器路径失败: %w", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(io.LimitReader(reader, maxDownloadSize))
	if err != nil {
		return nil, fmt.Errorf("读取容器文件失败: %w", err)
	}
	if len(data) >= maxDownloadSize {
		return nil, fmt.Errorf("文件过大，超过下载上限 512MB")
	}

	// 解析 tar 判断是文件还是目录
	tr := tar.NewReader(bytes.NewReader(data))
	first, err := tr.Next()
	if err == io.EOF || err != nil {
		return nil, fmt.Errorf("路径内容为空或解析失败: %w", err)
	}

	if !first.FileInfo().IsDir() {
		// 单文件：提取内容
		content, err := io.ReadAll(tr)
		if err != nil {
			return nil, fmt.Errorf("读取文件内容失败: %w", err)
		}
		return &ContainerDownload{
			IsDir:    false,
			Filename: path.Base(strings.TrimSuffix(first.Name, "/")),
			Content:  content,
		}, nil
	}

	// 目录：返回整个 tar
	name := path.Base(strings.TrimSuffix(p, "/"))
	if name == "." || name == "/" || name == "" {
		name = "container"
	}
	return &ContainerDownload{
		IsDir:    true,
		Filename: name + ".tar",
		Content:  data,
	}, nil
}

// UploadFileItem 上传文件项
type UploadFileItem struct {
	Name    string // 相对路径，如 "sub/file.txt"
	Content []byte
	IsDir   bool
}

// BuildUploadTar 将上传文件构建为 tar 流
func BuildUploadTar(files []UploadFileItem) (io.Reader, error) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)

	for _, f := range files {
		name := strings.TrimPrefix(path.Clean(f.Name), "/")
		if name == "" || name == "." {
			continue
		}
		if f.IsDir {
			hdr := &tar.Header{
				Name:     name + "/",
				Mode:     0755,
				Typeflag: tar.TypeDir,
				ModTime:  time.Now(),
			}
			if err := tw.WriteHeader(hdr); err != nil {
				return nil, err
			}
			continue
		}
		hdr := &tar.Header{
			Name:    name,
			Mode:    0644,
			Size:    int64(len(f.Content)),
			ModTime: time.Now(),
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return nil, err
		}
		if _, err := tw.Write(f.Content); err != nil {
			return nil, err
		}
	}

	if err := tw.Close(); err != nil {
		return nil, err
	}
	return &buf, nil
}

// CopyTo 将 tar 内容复制进容器（docker cp 进）
func (s *ContainerService) CopyTo(ctx context.Context, containerID, dstPath string, content io.Reader) error {
	if err := s.client.CopyToContainer(ctx, containerID, dstPath, content, containerTypes.CopyToContainerOptions{
		AllowOverwriteDirWithFile: false,
	}); err != nil {
		return fmt.Errorf("复制文件到容器失败: %w", err)
	}
	return nil
}
