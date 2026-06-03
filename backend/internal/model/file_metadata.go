package model

import (
	"time"

	"gorm.io/gorm"
)

// FileMetadata 对应 files_metadata 表，支撑云盘管理能力（秒传、断点续传、虚拟树渲染）
type FileMetadata struct {
	ID              uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID    uint           `gorm:"not null;uniqueIndex:idx_files_lookup,priority:1" json:"repository_id"`
	BranchName      string         `gorm:"type:varchar(100);not null;default:'main';uniqueIndex:idx_files_lookup,priority:2" json:"branch_name"`
	FilePath        string         `gorm:"type:text;not null;uniqueIndex:idx_files_lookup,priority:3" json:"file_path"`         // 虚拟父级目录，如 /src/utils/
	FileName        string         `gorm:"type:varchar(255);not null;uniqueIndex:idx_files_lookup,priority:4" json:"file_name"` // 文件名，如 math.go
	FileSize        int64          `gorm:"type:bigint;not null;default:0" json:"file_size"`
	FileMD5         string         `gorm:"type:varchar(32);index:idx_files_md5" json:"file_md5"` // 用于秒传校验
	MinioObjectName string         `gorm:"type:varchar(512)" json:"minio_object_name"`           // MinIO 中的实际 Key
	IsDir           bool           `gorm:"type:boolean;not null;default:false" json:"is_dir"`    // 是否为文件夹
	Status          string         `gorm:"type:varchar(20);not null;default:'completed'" json:"status"`
	UploadID        string         `gorm:"type:varchar(255)" json:"upload_id"` // 🎯 将 100 改为 255，包容 MinIO 的超长 Token
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"uniqueIndex:idx_files_lookup,priority:5" json:"-"` // 软删除也作为联合索引一部分
}
