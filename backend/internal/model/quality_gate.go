package model

import "time"

// QualityGate records the result of a code quality analysis for a repository or MR
type QualityGate struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	RepositoryID uint      `gorm:"not null;index" json:"repository_id"`
	MRID         *uint     `gorm:"index" json:"mr_id,omitempty"`
	Status       string    `gorm:"type:varchar(20);not null;index" json:"status"` // passed / failed / scanning
	ScanURL      string    `gorm:"type:varchar(500)" json:"scan_url,omitempty"`
	Metrics      string    `gorm:"type:text" json:"metrics,omitempty"` // JSON blob of SonarQube metrics
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
