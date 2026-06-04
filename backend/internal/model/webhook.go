package model

import (
	"time"

	"gorm.io/gorm"
)

// Webhook 对应 webhooks 表，存储第三方自动化回调钩子
type Webhook struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint           `gorm:"not null;index" json:"repository_id"`
	URL          string         `gorm:"type:varchar(500);not null" json:"url"`    // 接收推送的第三方外链
	Secret       string         `gorm:"type:varchar(255)" json:"secret"`          // 加签密钥，用于验证 Payload 真实性
	Events       string         `gorm:"type:varchar(255);not null" json:"events"` // 订阅事件以逗号分隔，例如 "push,merge_request,release"
	IsActive     bool           `gorm:"type:boolean;not null;default:true" json:"is_active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
