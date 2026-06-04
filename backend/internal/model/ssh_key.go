package model

import (
	"time"

	"gorm.io/gorm"
)

// UserSSHKey 对应 user_ssh_keys 表，存储多租户架构下用户的 Git 凭证公钥
type UserSSHKey struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`                             // 归属的用户 ID
	Title       string         `gorm:"type:varchar(100);not null" json:"title"`                   // 密钥别名，如 "Macbook Pro"
	KeyType     string         `gorm:"type:varchar(30);not null" json:"key_type"`                 // e.g., "ssh-rsa", "ssh-ed25519"
	PublicKey   string         `gorm:"type:text;not null;uniqueIndex" json:"public_key"`          // 原始公钥长文本（加唯一索引）
	Fingerprint string         `gorm:"type:varchar(100);not null;uniqueIndex" json:"fingerprint"` // 物理特征指纹 (MD5/SHA256)
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
