package docker

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// NewDockerfileContext 根据 Dockerfile 内容生成构建上下文 tar 流
func NewDockerfileContext(dockerfileContent, dockerfileName string) (io.ReadCloser, error) {
	if strings.TrimSpace(dockerfileContent) == "" {
		return nil, fmt.Errorf("Dockerfile 内容不能为空")
	}

	if dockerfileName == "" {
		dockerfileName = "Dockerfile"
	}

	pr, pw := io.Pipe()
	go func() {
		tw := tar.NewWriter(pw)
		// 写入 Dockerfile
		content := []byte(dockerfileContent)
		header := &tar.Header{
			Name:    dockerfileName,
			Mode:    0644,
			Size:    int64(len(content)),
			ModTime: time.Now(),
		}
		if err := tw.WriteHeader(header); err != nil {
			pw.CloseWithError(err)
			return
		}
		if _, err := tw.Write(content); err != nil {
			pw.CloseWithError(err)
			return
		}
		if err := tw.Close(); err != nil {
			pw.CloseWithError(err)
			return
		}
		pw.Close()
	}()
	return pr, nil
}

// ZipToTar 将 zip 流转换为 tar 流（Docker 构建上下文需要 tar）
func ZipToTar(reader io.Reader) (io.ReadCloser, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("读取 zip 文件失败: %w", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("解析 zip 文件失败: %w", err)
	}

	pr, pw := io.Pipe()
	go func() {
		tw := tar.NewWriter(pw)
		writeErr := func() error {
			for _, f := range zr.File {
				info := f.FileInfo()
				header, err := tar.FileInfoHeader(info, "")
				if err != nil {
					return err
				}
				// 使用 zip 内的相对路径
				header.Name = filepath.ToSlash(f.Name)
				if err := tw.WriteHeader(header); err != nil {
					return err
				}
				if info.IsDir() {
					continue
				}
				rc, err := f.Open()
				if err != nil {
					return err
				}
				_, err = io.Copy(tw, rc)
				rc.Close()
				if err != nil {
					return err
				}
			}
			return nil
		}()

		if err := tw.Close(); err != nil && writeErr == nil {
			writeErr = err
		}
		if writeErr != nil {
			pw.CloseWithError(writeErr)
			return
		}
		pw.Close()
	}()
	return pr, nil
}

// tarDirSkip 构建目录默认排除项（大目录/版本库，与 .dockerignore 常见条目对齐）
var tarDirSkip = map[string]bool{
	".git": true, ".hg": true, ".svn": true,
	"node_modules": true, ".DS_Store": true,
}

// TarDirectory 把本地目录打成构建上下文 tar 流（相对路径为条目名）。
// v1 用内置排除项（.git/node_modules 等），不解析 .dockerignore。
func TarDirectory(dir string) (io.ReadCloser, error) {
	pr, pw := io.Pipe()
	go func() {
		err := func() error {
			tw := tar.NewWriter(pw)
			defer tw.Close()
			return filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}
				rel, err := filepath.Rel(dir, path)
				if err != nil {
					return err
				}
				if rel == "." {
					return nil
				}
				// 按路径段排除（任意一级命中即跳过整个子树）
				for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
					if tarDirSkip[seg] {
						if info.IsDir() {
							return filepath.SkipDir
						}
						return nil
					}
				}
				header, err := tar.FileInfoHeader(info, "")
				if err != nil {
					return err
				}
				header.Name = filepath.ToSlash(rel)
				if info.IsDir() {
					header.Name += "/"
				}
				if err := tw.WriteHeader(header); err != nil {
					return err
				}
				if info.IsDir() {
					return nil
				}
				f, err := os.Open(path)
				if err != nil {
					return err
				}
				defer f.Close()
				_, err = io.Copy(tw, f)
				return err
			})
		}()
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		pw.Close()
	}()
	return pr, nil
}
