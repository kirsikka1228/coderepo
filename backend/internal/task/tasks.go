package task

// Task type constants for Asynq
const (
	TypeSonarScan      = "sonar:scan"      // Trigger SonarQube code quality scan
	TypeOrphanCleanup  = "orphan:cleanup"  // Clean up orphaned chunk files in MinIO
	TypeRepoPurge      = "repo:purge"      // Hard-delete expired repositories
	TypeWebhookDeliver = "webhook:deliver" // Deliver webhook event to external URL
)

// SonarScanPayload carries data for a SonarQube scan task
type SonarScanPayload struct {
	RepoID       uint   `json:"repo_id"`
	MRID         uint   `json:"mr_id,omitempty"`
	ProjectKey   string `json:"project_key"`
	AnalysisMode string `json:"analysis_mode"`
}

// OrphanCleanupPayload carries data for an orphan chunk cleanup task
type OrphanCleanupPayload struct {
	RepoID uint `json:"repo_id"`
}

// RepoPurgePayload carries data for an expired repo purge task
type RepoPurgePayload struct {
	RetentionDays int `json:"retention_days"`
}
