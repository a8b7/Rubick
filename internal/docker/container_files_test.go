package docker

import (
	"archive/tar"
	"bytes"
	"testing"
	"time"
)

// buildTestTar 构造 CopyFromContainer 返回形态的 tar 流：
// 首条目为请求目录本身（带尾部斜杠），其后为子项（含子目录与嵌套层级）。
func buildTestTar(t *testing.T) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	now := time.Unix(1700000000, 0)
	addDir := func(name string) {
		if err := tw.WriteHeader(&tar.Header{
			Name: name + "/", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: now,
		}); err != nil {
			t.Fatalf("写目录头失败: %v", err)
		}
	}
	addFile := func(name string, size int64) {
		if err := tw.WriteHeader(&tar.Header{
			Name: name, Typeflag: tar.TypeReg, Size: size, Mode: 0o644, ModTime: now,
		}); err != nil {
			t.Fatalf("写文件头失败: %v", err)
		}
		if _, err := tw.Write(make([]byte, size)); err != nil {
			t.Fatalf("写内容失败: %v", err)
		}
	}

	addDir("data")
	addFile("data/a.txt", 3)
	addDir("data/sub")
	addFile("data/sub/b.bin", 5)
	addDir("data/deep")

	if err := tw.Close(); err != nil {
		t.Fatalf("关闭 tar 失败: %v", err)
	}
	return bytes.NewReader(buf.Bytes())
}

// TestParseContainerTarListsDirs 子目录必须出现，且 Path 为子项自身绝对路径。
func TestParseContainerTarListsDirs(t *testing.T) {
	files, err := parseContainerTar(buildTestTar(t), "/data")
	if err != nil {
		t.Fatalf("parseContainerTar: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("直接子项数 = %d, want 3 (a.txt/sub/deep): %+v", len(files), files)
	}
	byName := map[string]ContainerFile{}
	for _, f := range files {
		byName[f.Name] = f
	}
	sub, ok := byName["sub"]
	if !ok {
		t.Fatalf("子目录 sub 未列出: %+v", files)
	}
	if !sub.IsDir {
		t.Fatal("sub 应为目录")
	}
	if sub.Path != "/data/sub" {
		t.Fatalf("sub.Path = %q, want /data/sub", sub.Path)
	}
	a, ok := byName["a.txt"]
	if !ok || a.IsDir || a.Path != "/data/a.txt" || a.Size != 3 {
		t.Fatalf("a.txt 不符: %+v", a)
	}
	deep, ok := byName["deep"]
	if !ok || !deep.IsDir || deep.Path != "/data/deep" {
		t.Fatalf("deep 目录不符: %+v", deep)
	}
}

// TestParseContainerTarSingleFile 请求单个文件时返回该文件自身。
func TestParseContainerTarSingleFile(t *testing.T) {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	if err := tw.WriteHeader(&tar.Header{
		Name: "etc/hostname", Typeflag: tar.TypeReg, Size: 4, Mode: 0o644,
		ModTime: time.Unix(1700000000, 0),
	}); err != nil {
		t.Fatalf("写头失败: %v", err)
	}
	tw.Write([]byte("test"))
	tw.Close()

	files, err := parseContainerTar(bytes.NewReader(buf.Bytes()), "/etc/hostname")
	if err != nil {
		t.Fatalf("parseContainerTar: %v", err)
	}
	if len(files) != 1 || files[0].Name != "hostname" || files[0].IsDir || files[0].Path != "/etc/hostname" {
		t.Fatalf("单文件返回不符: %+v", files)
	}
}
