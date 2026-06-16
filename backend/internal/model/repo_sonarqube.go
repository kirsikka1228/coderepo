package model

import "time"

type RepoSonarQube struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint      `gorm:"not null;uniqueIndex" json:"repository_id"`
	BaseURL      string    `gorm:"type:varchar(500);not null" json:"base_url"`
	ProjectKey   string    `gorm:"type:varchar(200);not null" json:"project_key"`
	AuthToken    string    `gorm:"type:varchar(255);not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
