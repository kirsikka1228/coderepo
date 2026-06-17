package model

import "time"

// Star represents a user starring a repository
type Star struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint      `gorm:"not null;uniqueIndex:idx_user_repo" json:"user_id"`
	RepositoryID uint      `gorm:"not null;uniqueIndex:idx_user_repo" json:"repository_id"`
	CreatedAt    time.Time `json:"created_at"`
}
