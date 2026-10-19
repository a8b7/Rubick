package repository

import (
	"rubick/internal/crypto"
	"rubick/internal/database"
	"rubick/internal/model"

	"gorm.io/gorm"
)

// ListHosts 获取所有主机
func ListHosts() ([]model.Host, error) {
	var hosts []model.Host
	if err := database.GetDB().Order("is_default DESC, name ASC").Find(&hosts).Error; err != nil {
		return nil, err
	}
	return hosts, nil
}

// GetHostByID 根据 ID 获取主机
func GetHostByID(id string) (*model.Host, error) {
	var host model.Host
	if err := database.GetDB().First(&host, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &host, nil
}

// GetHostByName 根据名称获取主机
func GetHostByName(name string) (*model.Host, error) {
	var host model.Host
	if err := database.GetDB().First(&host, "name = ?", name).Error; err != nil {
		return nil, err
	}
	return &host, nil
}

// GetDefaultHost 获取默认主机
func GetDefaultHost() (*model.Host, error) {
	var host model.Host
	if err := database.GetDB().First(&host, "is_default = ?", true).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// 如果没有默认主机，返回本地主机
			return GetHostByName("local")
		}
		return nil, err
	}
	return &host, nil
}

// CreateHost 创建主机
func CreateHost(host *model.Host) error {
	return database.GetDB().Create(host).Error
}

// toInt 兼容多种数值入参：HTTP JSON 解码后是 float64，
// service 层直调传的是 int/int64，统一转 int。
func toInt(v interface{}) (int, bool) {
	switch n := v.(type) {
	case float64:
		return int(n), n > 0
	case int:
		return n, n > 0
	case int64:
		return int(n), n > 0
	default:
		return 0, false
	}
}

// UpdateHost 按提交的字段更新主机（fields 为请求 JSON 解析后的映射，
// 只更新出现的键，避免把未提交的 is_active/skip_tls_verify 等字段误清零）
func UpdateHost(id string, fields map[string]interface{}) error {
	updateMap := map[string]interface{}{}

	if v, ok := fields["name"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["name"] = s
		}
	}
	if v, ok := fields["host"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["host"] = s
		}
	}
	if v, ok := fields["type"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["type"] = s
		}
	}
	if v, ok := fields["description"]; ok {
		updateMap["description"], _ = v.(string)
	}

	// 布尔字段仅在请求中明确提供时才更新
	if v, ok := fields["is_default"]; ok {
		updateMap["is_default"], _ = v.(bool)
	}
	if v, ok := fields["is_active"]; ok {
		updateMap["is_active"], _ = v.(bool)
	}
	if v, ok := fields["skip_tls_verify"]; ok {
		updateMap["skip_tls_verify"], _ = v.(bool)
	}

	// 数字字段（JSON 数字解析为 float64；service 直调为 int）
	if v, ok := fields["docker_port"]; ok {
		if n, ok := toInt(v); ok {
			updateMap["docker_port"] = n
		}
	}
	if v, ok := fields["ssh_port"]; ok {
		if n, ok := toInt(v); ok {
			updateMap["ssh_port"] = n
		}
	}

	// SSH 配置
	if v, ok := fields["ssh_user"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["ssh_user"] = s
		}
	}
	if v, ok := fields["ssh_auth_type"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["ssh_auth_type"] = s
		}
	}

	// 敏感字段 - 只在提供了新值时才更新（需要加密）
	if v, ok := fields["ssh_password"]; ok {
		if s, _ := v.(string); s != "" {
			encrypted, err := crypto.Encrypt(s)
			if err != nil {
				return err
			}
			updateMap["ssh_password"] = encrypted
		}
	}
	if v, ok := fields["ssh_private_key"]; ok {
		if s, _ := v.(string); s != "" {
			encrypted, err := crypto.Encrypt(s)
			if err != nil {
				return err
			}
			updateMap["ssh_private_key"] = encrypted
		}
	}

	// TLS 配置
	if v, ok := fields["tls_cert_id"]; ok {
		if s, _ := v.(string); s != "" {
			updateMap["tls_cert_id"] = s
		}
	}

	if len(updateMap) == 0 {
		return nil
	}

	return database.GetDB().Model(&model.Host{}).Where("id = ?", id).Updates(updateMap).Error
}

// SetHostActive 更新主机连接状态
func SetHostActive(id string, active bool) error {
	return database.GetDB().Model(&model.Host{}).Where("id = ?", id).Update("is_active", active).Error
}

// DeleteHost 删除主机
func DeleteHost(id string) error {
	return database.GetDB().Delete(&model.Host{}, "id = ?", id).Error
}

// ClearDefaultHost 清除默认主机的默认标记
func ClearDefaultHost() error {
	return database.GetDB().Model(&model.Host{}).Where("is_default = ?", true).Update("is_default", false).Error
}

// SetDefaultHost 设置默认主机
func SetDefaultHost(id string) error {
	tx := database.GetDB().Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 清除所有默认标记
	if err := tx.Model(&model.Host{}).Where("is_default = ?", true).Update("is_default", false).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 设置新的默认主机
	if err := tx.Model(&model.Host{}).Where("id = ?", id).Update("is_default", true).Error; err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
