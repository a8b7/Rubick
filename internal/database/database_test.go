package database

import (
	"path/filepath"
	"testing"

	"rubick/internal/config"
	"rubick/internal/model"
)

// TestInitializeWithPureGoDriver 验证纯 Go SQLite 驱动（glebarez/sqlite）的核心链路：
// 建库（临时文件）-> 自动迁移全部模型 -> 默认数据初始化 -> 插入 + 查询。
func TestInitializeWithPureGoDriver(t *testing.T) {
	cfg := &config.DatabaseConfig{
		Type: "sqlite",
		Path: filepath.Join(t.TempDir(), "test.db"),
	}

	gormDB, err := Initialize(cfg)
	if err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	t.Cleanup(func() {
		if err := Close(); err != nil {
			t.Errorf("关闭数据库失败: %v", err)
		}
	})

	// 查询 initDefaultData 创建的默认本地主机，验证迁移与默认数据写入
	var localHost model.Host
	if err := gormDB.Where("type = ?", "local").First(&localHost).Error; err != nil {
		t.Fatalf("查询默认本地主机失败: %v", err)
	}
	if localHost.Name != "local" || !localHost.IsDefault {
		t.Errorf("默认本地主机数据异常: name=%q isDefault=%v", localHost.Name, localHost.IsDefault)
	}

	// 插入一条远程主机记录
	remote := &model.Host{
		ID:          "test-remote-1",
		Name:        "test-remote",
		Type:        "tcp",
		Host:        "192.168.1.100",
		Description: "测试用远程主机",
	}
	if err := gormDB.Create(remote).Error; err != nil {
		t.Fatalf("插入主机记录失败: %v", err)
	}

	// 查询并校验插回的记录
	var got model.Host
	if err := gormDB.First(&got, "id = ?", remote.ID).Error; err != nil {
		t.Fatalf("查询主机记录失败: %v", err)
	}
	if got.Name != remote.Name || got.Host != remote.Host || got.Type != remote.Type {
		t.Errorf("记录回读不一致: got %+v, want %+v", got, *remote)
	}
}
