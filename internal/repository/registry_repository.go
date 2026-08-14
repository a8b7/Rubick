package repository

import (
	"rubick/internal/crypto"
	"rubick/internal/database"
	"rubick/internal/model"
)

// ListRegistries 获取所有 Registry
func ListRegistries() ([]model.Registry, error) {
	var registries []model.Registry
	if err := database.GetDB().Order("name ASC").Find(&registries).Error; err != nil {
		return nil, err
	}
	return registries, nil
}

// GetRegistryByID 根据 ID 获取 Registry
func GetRegistryByID(id string) (*model.Registry, error) {
	var reg model.Registry
	if err := database.GetDB().First(&reg, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &reg, nil
}

// CreateRegistry 创建 Registry
func CreateRegistry(reg *model.Registry) error {
	return database.GetDB().Create(reg).Error
}

// UpdateRegistry 更新 Registry
func UpdateRegistry(id string, updates *model.Registry) error {
	// 构建更新映射，只更新非空字段
	updateMap := map[string]interface{}{}

	if updates.Name != "" {
		updateMap["name"] = updates.Name
	}
	if updates.ServerAddress != "" {
		updateMap["server_address"] = updates.ServerAddress
	}
	if updates.Username != "" {
		updateMap["username"] = updates.Username
	}
	if updates.Email != "" {
		updateMap["email"] = updates.Email
	}
	if updates.Description != "" {
		updateMap["description"] = updates.Description
	}

	// 敏感字段 - 只在提供了新值时才更新（需要加密）
	if updates.Password != "" {
		encrypted, err := crypto.Encrypt(updates.Password)
		if err != nil {
			return err
		}
		updateMap["password"] = encrypted
	}

	return database.GetDB().Model(&model.Registry{}).Where("id = ?", id).Updates(updateMap).Error
}

// DeleteRegistry 删除 Registry
func DeleteRegistry(id string) error {
	return database.GetDB().Delete(&model.Registry{}, "id = ?", id).Error
}
