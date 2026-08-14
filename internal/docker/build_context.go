package docker

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"fmt"
	"io"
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
