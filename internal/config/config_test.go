package config

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTestConfig 在临时目录写入一份 yaml 配置文件，返回其路径。
// 显式传 configPath，避免测试结果受仓库内配置文件存在与否的影响。
func writeTestConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("写入测试配置文件失败: %v", err)
	}
	return path
}

// TestLoadBaseDataDir 表驱动验证基础数据目录注入语义：
// 无注入（浏览器部署模式行为不变）/ 注入 + 默认相对路径 / 注入 + 相对路径 / 注入 + 绝对路径。
func TestLoadBaseDataDir(t *testing.T) {
	// 各用例独立的注入目录与期望值，在建表前一次性算好
	defaultDataDir := t.TempDir() // 用例：未显式配置 path，走 viper 默认值 ./data/rubick.db
	relDataDir := t.TempDir()     // 用例：显式相对路径 ./data/rubick.db
	// 绝对路径样例：指向一个不会被重定位的临时路径
	absPath := filepath.Join(t.TempDir(), "abs", "rubick.db")

	tests := []struct {
		name       string
		configYAML string // 配置文件内容；不含 database 段时走 viper 默认值
		dataDir    string // WithBaseDataDir 注入值；空表示不注入
		wantPath   string // 期望解析后的 database.path
	}{
		{
			name:       "无注入_相对路径保持原样",
			configYAML: "database:\n  path: ./custom/rubick.db\n",
			dataDir:    "",
			wantPath:   "./custom/rubick.db",
		},
		{
			name:       "注入_默认相对路径落dataDir根",
			configYAML: "server:\n  port: 8081\n", // 不含 database 段
			dataDir:    defaultDataDir,
			wantPath:   filepath.Join(defaultDataDir, "rubick.db"),
		},
		{
			name:       "注入_相对路径丢弃目录段落dataDir根",
			configYAML: "database:\n  path: ./data/rubick.db\n",
			dataDir:    relDataDir,
			wantPath:   filepath.Join(relDataDir, "rubick.db"),
		},
		{
			name:       "注入_绝对路径直接生效不重定位",
			configYAML: "database:\n  path: " + absPath + "\n",
			dataDir:    t.TempDir(),
			wantPath:   absPath,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := writeTestConfig(t, tt.configYAML)

			var opts []Option
			if tt.dataDir != "" {
				opts = append(opts, WithBaseDataDir(tt.dataDir))
			}

			cfg, err := Load(configPath, opts...)
			if err != nil {
				t.Fatalf("加载配置失败: %v", err)
			}
			if cfg.Database.Path != tt.wantPath {
				t.Errorf("database.path = %q, want %q", cfg.Database.Path, tt.wantPath)
			}
		})
	}
}
