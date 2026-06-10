package model

import (
	"time"

	"gorm.io/gorm"
)

// BranchProtection 对应 branch_protections 表，管理敏感分支的合并准入门槛
type BranchProtection struct {
	ID                uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID      uint           `gorm:"not null;uniqueIndex:idx_repo_branch" json:"repository_id"`
	BranchName        string         `gorm:"type:varchar(100);not null;uniqueIndex:idx_repo_branch" json:"branch_name"` // 例如 "main", "master"
	MergeRequiredRole string         `gorm:"type:varchar(20);not null;default:'maintainer'" json:"merge_required_role"` // 允许合入的最低角色级别
	RequireQualityGate bool         "gorm:\"type:boolean;not null;default:true\" json:\"require_quality_gate\""
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

// MergeRequest 对应 merge_requests 表，维护合并请求状态机
type MergeRequest struct {
	ID           uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint           `gorm:"not null;index" json:"repository_id"`
	CreatorID    uint           `gorm:"not null;index" json:"creator_id"`
	Title        string         `gorm:"type:varchar(255);not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	SourceBranch string         `gorm:"type:varchar(100);not null" json:"source_branch"`              // 源分支
	TargetBranch string         `gorm:"type:varchar(100);not null" json:"target_branch"`              // 目标分支
	Status             string         `gorm:"type:varchar(20);not null;default:'open';index" json:"status"`
	QualityGateStatus  string         `gorm:"type:varchar(20);not null;default:'pending'" json:"quality_gate_status"` // pending/scanning/pass/fail/error
	HasConflicts bool           `gorm:"type:boolean;not null;default:false" json:"has_conflicts"` // 状态机状态: open / merged / closed
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}
