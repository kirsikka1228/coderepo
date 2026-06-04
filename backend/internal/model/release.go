package model

import (
	"time"

	"gorm.io/gorm"
)

// Release 对应 releases 表，定义仓库的代码资产里程碑
type Release struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint           `gorm:"not null;index" json:"repository_id"`
	CreatorID    uint           `gorm:"not null;index" json:"creator_id"`
	TagName      string         `gorm:"type:varchar(100);not null;uniqueIndex:idx_repo_tag" json:"tag_name"` // 物理 Git 标签名，如 "v1.0.0"
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Note         string         `gorm:"type:text" json:"note"` // 更新日志 Changelog
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
