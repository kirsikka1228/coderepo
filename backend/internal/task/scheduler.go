package task

import (
	"encoding/json"
	"fmt"
	"log"

	"gitua/internal/config"

	"github.com/hibiken/asynq"
)

// Scheduler wraps Asynq periodic task scheduling
type Scheduler struct {
	scheduler *asynq.Scheduler
}

// NewScheduler creates a new periodic task scheduler backed by Redis
func NewScheduler() *Scheduler {
	redisCfg := config.GlobalConfig.Redis
	addr := fmt.Sprintf("%s:%d", redisCfg.Host, redisCfg.Port)
	s := asynq.NewScheduler(
		asynq.RedisClientOpt{Addr: addr, Password: redisCfg.Password, DB: redisCfg.DB},
		nil,
	)
	return &Scheduler{scheduler: s}
}

// Start begins periodic task scheduling in a background goroutine
func (s *Scheduler) Start() {
	// Clean up orphaned MinIO uploads every hour
	orphanTask := asynq.NewTask(TypeOrphanCleanup, nil)
	s.scheduler.Register("@every 1h", orphanTask)

	// Purge expired repositories daily at 3 AM
	purgePayload, _ := json.Marshal(RepoPurgePayload{RetentionDays: 15})
	purgeTask := asynq.NewTask(TypeRepoPurge, purgePayload)
	s.scheduler.Register("0 3 * * *", purgeTask)

	
	// Check for stuck SonarQube scans every 5 minutes
	timeoutTask := asynq.NewTask("sonar:scan:timeout_check", nil)
	s.scheduler.Register("@every 5m", timeoutTask)

	log.Println("[scheduler] periodic tasks registered: orphan cleanup (@every 1h), repo purge (daily 3am)")
	go func() {
		if err := s.scheduler.Run(); err != nil {
			log.Fatalf("[scheduler] error: %v", err)
		}
	}()
}
