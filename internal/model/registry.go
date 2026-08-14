package model

import (
	"rubick/internal/crypto"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Registry 镜像仓库（Registry）凭据
type Registry struct {
	ID            string    `gorm:"primaryKey" json:"id"`
	Name          string    `gorm:"not null" json:"name"`
	ServerAddress string    `gorm:"not null" json:"server_address"` // 如 https://index.docker.io/v1/ 或 https://ghcr.io
	Username      string    `json:"username"`
	Password      string    `json:"password,omitempty"` // 加密存储，响应中默认省略
	Email         string    `json:"email,omitempty"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// 未加密的临时字段（用于内部使用）
	passwordPlain string
}

// ClearSensitiveFields 清除敏感字段（用于 API 响应）
func (r *Registry) ClearSensitiveFields() {
	r.Password = ""
}

// BeforeCreate 创建前钩子
func (r *Registry) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return r.encryptSensitiveFields()
}

// BeforeUpdate 更新前钩子
func (r *Registry) BeforeUpdate(tx *gorm.DB) error {
	return r.encryptSensitiveFields()
}

// AfterFind 查询后钩子
func (r *Registry) AfterFind(tx *gorm.DB) error {
	return r.decryptSensitiveFields()
}

// encryptSensitiveFields 加密敏感字段
func (r *Registry) encryptSensitiveFields() error {
	var err error

	if r.Password != "" && r.passwordPlain == "" {
		r.Password, err = crypto.Encrypt(r.Password)
		if err != nil {
			return err
		}
	}

	return nil
}

// decryptSensitiveFields 解密敏感字段
func (r *Registry) decryptSensitiveFields() error {
	var err error

	if r.Password != "" {
		r.passwordPlain, err = crypto.Decrypt(r.Password)
		if err != nil {
			return err
		}
		r.Password = r.passwordPlain
	}

	return nil
}
