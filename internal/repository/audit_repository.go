package repository

import (
	"errors"
	"log"

	"rubick/internal/database"
	"rubick/internal/model"
)

// CreateAuditLog 创建审计日志
// 审计是旁路能力：DB 未初始化时（如路由级单测、启动早期）记录并放弃，
// 避免异步写入 goroutine 因 nil DB panic 拖垮整个进程。
func CreateAuditLog(entry *model.AuditLog) error {
	db := database.GetDB()
	if db == nil {
		log.Printf("[audit] 数据库未初始化，跳过审计: %s %s", entry.Method, entry.Path)
		return errDBNotInitialized
	}
	return db.Create(entry).Error
}

// errDBNotInitialized 表示 DB 尚未初始化时审计写入被跳过
var errDBNotInitialized = errors.New("audit: database not initialized")

// ListAuditLogs 获取审计日志列表
func ListAuditLogs(page, pageSize int, method, path string) ([]model.AuditLog, int64, error) {
	var logs []model.AuditLog
	var total int64

	query := database.GetDB().Model(&model.AuditLog{})

	if method != "" {
		query = query.Where("method = ?", method)
	}
	if path != "" {
		query = query.Where("path LIKE ?", "%"+path+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
