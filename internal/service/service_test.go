package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"rubick/internal/config"
	"rubick/internal/database"
	"rubick/internal/model"
	"rubick/internal/repository"
)

// TestMain 初始化临时库与加密密钥（Host 敏感字段加密依赖 RUBICK_ENCRYPTION_KEY）。
func TestMain(m *testing.M) {
	os.Setenv("RUBICK_ENCRYPTION_KEY", "test-encryption-key-0123456789abcdef")
	code := m.Run()
	_ = database.Close()
	os.Exit(code)
}

// newTestService 每个用例独立的临时 SQLite + Service。
func newTestService(t *testing.T) *Service {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	if _, err := database.Initialize(&config.DatabaseConfig{Path: dbPath}); err != nil {
		t.Fatalf("初始化数据库失败: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return New()
}

// TestHostCRUD 主机增删改查与默认主机切换。
func TestHostCRUD(t *testing.T) {
	svc := newTestService(t)

	// 初始数据：自动创建的本地主机且为默认
	hosts, err := svc.ListHosts()
	if err != nil {
		t.Fatalf("ListHosts: %v", err)
	}
	if len(hosts) != 1 || hosts[0].Type != "local" || !hosts[0].IsDefault {
		t.Fatalf("初始主机状态不符合预期: %+v", hosts)
	}

	// 非法类型被拒绝
	if err := svc.CreateHost(&model.Host{Name: "bad", Type: "ftp"}); err == nil {
		t.Fatal("非法主机类型应报错")
	}

	// 创建 TCP 主机并设为默认 → 默认标记迁移
	tcp := &model.Host{Name: "prod", Type: "tcp", Host: "192.168.1.10", DockerPort: 2375, IsDefault: true}
	if err := svc.CreateHost(tcp); err != nil {
		t.Fatalf("CreateHost(tcp): %v", err)
	}
	def, err := repository.GetDefaultHost()
	if err != nil {
		t.Fatalf("GetDefaultHost: %v", err)
	}
	if def.ID != tcp.ID {
		t.Fatalf("默认主机应为新 TCP 主机, got %s", def.Name)
	}
	// 敏感字段不应出现在列表结果
	for _, h := range hosts {
		if h.SSHPassword != "" || h.SSHPrivateKey != "" {
			t.Fatalf("列表返回了敏感字段: %+v", h)
		}
	}

	// 更新：描述可清空、端口生效、不触碰 is_active
	desc := "生产环境"
	port := 2376
	if err := svc.UpdateHost(tcp.ID, HostUpdate{Description: &desc, DockerPort: &port}); err != nil {
		t.Fatalf("UpdateHost: %v", err)
	}
	got, err := repository.GetHostByID(tcp.ID)
	if err != nil {
		t.Fatalf("GetHostByID: %v", err)
	}
	if got.Description != "生产环境" || got.DockerPort != 2376 || !got.IsActive {
		t.Fatalf("更新结果不符合预期: %+v", got)
	}

	// 本地主机不可删除
	local, err := repository.GetHostByName("local")
	if err != nil {
		t.Fatalf("GetHostByName(local): %v", err)
	}
	if err := svc.DeleteHost(local.ID); err == nil {
		t.Fatal("本地主机删除应报错")
	}

	// 删除 TCP 主机成功
	if err := svc.DeleteHost(tcp.ID); err != nil {
		t.Fatalf("DeleteHost(tcp): %v", err)
	}
	if _, err := repository.GetHostByID(tcp.ID); err == nil {
		t.Fatal("删除后主机仍存在")
	}
}

// TestUpdateHostClearsDefault 更新设为默认时清除其他主机的默认标记。
func TestUpdateHostClearsDefault(t *testing.T) {
	svc := newTestService(t)

	a := &model.Host{Name: "a", Type: "tcp", Host: "10.0.0.1"}
	if err := svc.CreateHost(a); err != nil {
		t.Fatalf("CreateHost(a): %v", err)
	}
	yes := true
	if err := svc.UpdateHost(a.ID, HostUpdate{IsDefault: &yes}); err != nil {
		t.Fatalf("UpdateHost(default): %v", err)
	}

	local, _ := repository.GetHostByName("local")
	if local.IsDefault {
		t.Fatal("原默认主机 local 的默认标记应被清除")
	}
	def, err := repository.GetDefaultHost()
	if err != nil {
		t.Fatalf("GetDefaultHost: %v", err)
	}
	if def.ID != a.ID {
		t.Fatalf("默认主机应为 a, got %s", def.Name)
	}
}

// TestAudit埋点 Host 变更操作应产生审计记录（保留原 HTTP 中间件的审计能力）。
func TestAuditEntries(t *testing.T) {
	svc := newTestService(t)

	h := &model.Host{Name: "audited", Type: "tcp", Host: "10.0.0.5"}
	if err := svc.CreateHost(h); err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	if err := svc.DeleteHost(h.ID); err != nil {
		t.Fatalf("DeleteHost: %v", err)
	}

	logs, total, err := repository.ListAuditLogs(1, 50, "", "")
	if err != nil {
		t.Fatalf("ListAuditLogs: %v", err)
	}
	if total < 2 {
		t.Fatalf("审计记录不足: total=%d", total)
	}
	// ListAuditLogs 按 created_at DESC 返回，第一条是删除，第二条是创建
	if logs[0].Method != "DELETE" || logs[0].Path != "/hosts/"+h.ID[:12] {
		t.Fatalf("删除审计不符合预期: %+v", logs[0])
	}
	if logs[1].Method != "POST" || logs[1].Path != "/hosts" || logs[1].Status != 200 {
		t.Fatalf("创建审计不符合预期: %+v", logs[1])
	}
	if logs[1].UserAgent != "rubick-desktop" {
		t.Fatalf("UserAgent 应为 rubick-desktop: %+v", logs[1])
	}
}

// TestResolveHostFallback 空 hostID 应回退默认主机。
func TestResolveHostFallback(t *testing.T) {
	svc := newTestService(t)

	host, err := svc.resolveHost("")
	if err != nil {
		t.Fatalf("resolveHost(\"\"): %v", err)
	}
	if host.Type != "local" {
		t.Fatalf("应回退到本地主机, got %s", host.Type)
	}

	host, err = svc.resolveHost("not-exists")
	if err == nil {
		t.Fatal("不存在的 hostID 应报错")
	}
	_ = host
	_ = context.Background()
}

// TestShortID 短 ID 截断。
func TestShortID(t *testing.T) {
	if got := shortID("abcdef1234567890"); got != "abcdef123456" {
		t.Fatalf("shortID = %s", got)
	}
	if got := shortID("abc"); got != "abc" {
		t.Fatalf("shortID = %s", got)
	}
}
