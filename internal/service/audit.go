package service

import (
	"log"
	"time"

	"rubick/internal/model"
	"rubick/internal/repository"
)

// dockerProbeTimeout 本地 daemon 探测超时（与原 docker-status HTTP 端点一致）
const dockerProbeTimeout = 2 * time.Second

// audit 审计埋点：App 模式下 service 是唯一数据入口，原 HTTP 审计中间件的
// 能力改为在业务方法里埋点保留。
//
// 字段语义沿用 AuditLog，审计查询页（按 Method/Path 过滤）无需改动：
//   - Method/Path 存操作语义，如 "POST" + "/containers/abc123/start"；
//   - Status 沿用 200/500 表示成败；
//   - IP/UserAgent 固定为 local/rubick-desktop（无 HTTP 语义）。
//
// 同步写入：桌面场景单条本地 SQLite 写入耗时可忽略，同步保证审计顺序、
// 也让单测可断言；写入失败只记日志（审计是旁路能力，不阻塞业务）。
func (s *Service) audit(method, path string, start time.Time, opErr error) {
	status, message := 200, "成功"
	if opErr != nil {
		status, message = 500, "操作失败: "+opErr.Error()
	}
	entry := &model.AuditLog{
		Method:    method,
		Path:      path,
		Status:    status,
		IP:        "local",
		UserAgent: "rubick-desktop",
		Latency:   time.Since(start).Milliseconds(),
		Message:   message,
	}
	if err := repository.CreateAuditLog(entry); err != nil {
		log.Printf("[audit] 写入审计日志失败: %v", err)
	}
}
