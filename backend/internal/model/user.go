package model

import (
	"time"

	"gorm.io/gorm"
)

// User 对应 users 表，存储平台用户的核心凭证及基本资料
type User struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Email        string         `gorm:"type:varchar(150);not null;uniqueIndex" json:"email"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"` // 转 JSON 时隐藏密码
	Nickname     string         `gorm:"type:varchar(50);not null" json:"nickname"`
	AvatarURL    string         `gorm:"type:varchar(255)" json:"avatar_url"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"` // GORM 软删除支持
}
