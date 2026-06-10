package task

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSonarScanPayload_Defaults(t *testing.T) {
	p := SonarScanPayload{RepoID: 42, MRID: 7, ProjectKey: "test"}
	assert.Equal(t, uint(42), p.RepoID)
	assert.Equal(t, uint(7), p.MRID)
}

func TestRepoPurgePayload_Defaults(t *testing.T) {
	p := RepoPurgePayload{RetentionDays: 15}
	assert.Equal(t, 15, p.RetentionDays)
}

func TestTaskTypeConstants(t *testing.T) {
	assert.Equal(t, "sonar:scan", TypeSonarScan)
	assert.Equal(t, "orphan:cleanup", TypeOrphanCleanup)
	assert.Equal(t, "repo:purge", TypeRepoPurge)
	assert.Equal(t, "webhook:deliver", TypeWebhookDeliver)
}
