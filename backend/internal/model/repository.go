package model

import (
	"time"

	"gorm.io/gorm"
)

// Repository 对应 repositories 表，记录 Git 裸仓库元数据及空间限额
type Repository struct {
	ID          uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	OwnerID     uint           `gorm:"not null;index" json:"owner_id"`
	User        User           `gorm:"foreignKey:OwnerID" json:"owner,omitempty"` // 建立与用户的关联
	Name        string         `gorm:"type:varchar(100);not null;uniqueIndex:idx_owner_repo" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	IsPrivate   bool           `gorm:"type:boolean;not null;default:false;index" json:"is_private"`
	Size        int64          `gorm:"type:bigint;not null;default:0" json:"size"`
	MaxQuota    int64          `gorm:"type:bigint;not null;default:1073741824" json:"max_quota"` // 默认 1GB
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// RepositoryMember 对应 repository_members 表，维护轻量级 RBAC 权限矩阵
type RepositoryMember struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint      `gorm:"not null;uniqueIndex:idx_repo_user" json:"repository_id"`
	UserID       uint      `gorm:"not null;uniqueIndex:idx_repo_user" json:"user_id"`
	Role         string    `gorm:"type:varchar(20);not null" json:"role"` // owner/maintainer/developer/reporter
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
