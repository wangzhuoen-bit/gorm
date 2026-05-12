package models

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 基础模型，包含通用字段
type BaseModel struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate GORM钩子：创建前
func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
	// 可以在这里添加创建前的逻辑
	return nil
}

// AfterCreate GORM钩子：创建后
func (m *BaseModel) AfterCreate(tx *gorm.DB) error {
	// 可以在这里添加创建后的逻辑
	return nil
}

// BeforeUpdate GORM钩子：更新前
func (m *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	// 可以在这里添加更新前的逻辑
	return nil
}

// AfterUpdate GORM钩子：更新后
func (m *BaseModel) AfterUpdate(tx *gorm.DB) error {
	// 可以在这里添加更新后的逻辑
	return nil
}

// BeforeDelete GORM钩子：删除前
func (m *BaseModel) BeforeDelete(tx *gorm.DB) error {
	// 可以在这里添加删除前的逻辑
	return nil
}

// AfterDelete GORM钩子：删除后
func (m *BaseModel) AfterDelete(tx *gorm.DB) error {
	// 可以在这里添加删除后的逻辑
	return nil
}
