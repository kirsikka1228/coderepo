package task

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/internal/sonarqube"

	"github.com/hibiken/asynq"
	minio "github.com/minio/minio-go/v7"
)

// HandleOrphanCleanup aborts abandoned MinIO multipart uploads older than 24h
func HandleOrphanCleanup(ctx context.Context, t *asynq.Task) error {
	var p OrphanCleanupPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}

	cutoff := time.Now().Add(-24 * time.Hour)
	var metas []model.FileMetadata
	if err := repository.DB.WithContext(ctx).
		Where("status = ? AND updated_at < ?", "uploading", cutoff).
		Find(&metas).Error; err != nil {
		return err
	}

	if len(metas) == 0 {
		return nil
	}

	bucketName := config.GlobalConfig.Minio.BucketName
	coreClient := minio.Core{Client: repository.MinioClient}

	for _, meta := range metas {
		if meta.UploadID != "" && meta.MinioObjectName != "" {
			coreClient.AbortMultipartUpload(ctx, bucketName, meta.MinioObjectName, meta.UploadID)
		}
		repository.DB.WithContext(ctx).Delete(&meta)
	}

	log.Printf("[orphan:cleanup] cleaned %d abandoned uploads", len(metas))
	return nil
}

// HandleRepoPurge hard-deletes repositories soft-deleted beyond retentionDays
func HandleRepoPurge(ctx context.Context, t *asynq.Task) error {
	var p RepoPurgePayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}
	if p.RetentionDays <= 0 {
		p.RetentionDays = 15
	}

	cutoff := time.Now().AddDate(0, 0, -p.RetentionDays)
	var repos []model.Repository
	if err := repository.DB.WithContext(ctx).Unscoped().
		Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).
		Find(&repos).Error; err != nil {
		return err
	}

	for _, repo := range repos {
		log.Printf("[repo:purge] permanently removing repo %d (%s)", repo.ID, repo.Name)
		if err := repository.DB.WithContext(ctx).Unscoped().Delete(&repo).Error; err != nil {
			log.Printf("[repo:purge] failed to purge repo %d: %v", repo.ID, err)
		}
	}

	log.Printf("[repo:purge] purged %d expired repositories", len(repos))
	return nil
}

// HandleSonarScan triggers a SonarQube scan and updates the MR quality gate status
func HandleSonarScan(ctx context.Context, t *asynq.Task) error {
	var p SonarScanPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return err
	}

	cfg := config.GlobalConfig.SonarQube
	if cfg.BaseURL == "" {
		log.Println("[sonar:scan] SonarQube not configured, skipping")
		return nil
	}

	// Check for per-repo SonarQube configuration
	var repoSQ model.RepoSonarQube
	if err := repository.DB.WithContext(ctx).Where("repository_id = ?", p.RepoID).First(&repoSQ).Error; err == nil {
		cfg.BaseURL = repoSQ.BaseURL
		cfg.AuthToken = repoSQ.AuthToken
	}
	sq := sonarqube.NewClient(cfg.BaseURL, cfg.AuthToken)
	_, err := sq.TriggerScan(p.ProjectKey, fmt.Sprintf("mr-%d", p.MRID))
	if err != nil {
		repository.DB.Model(&model.MergeRequest{}).Where("id = ?", p.MRID).
			Update("quality_gate_status", "error")
		log.Printf("[sonar:scan] scan trigger failed for MR %d: %v", p.MRID, err)
		return err
	}

	repository.DB.Model(&model.MergeRequest{}).Where("id = ?", p.MRID).
		Update("quality_gate_status", "scanning")

	log.Printf("[sonar:scan] scan triggered for repo %d, MR %d", p.RepoID, p.MRID)
	return nil
}

// HandleScanTimeoutCheck polls SonarQube for MRs stuck in "scanning" state > 10 minutes
func HandleScanTimeoutCheck(ctx context.Context, t *asynq.Task) error {
	cfg := config.GlobalConfig.SonarQube
	if cfg.BaseURL == "" {
		return nil
	}

	cutoff := time.Now().Add(-10 * time.Minute)
	var mrs []model.MergeRequest
	repository.DB.WithContext(ctx).
		Where("quality_gate_status = ? AND updated_at < ?", "scanning", cutoff).
		Find(&mrs)

	sq := sonarqube.NewClient(cfg.BaseURL, cfg.AuthToken)
	for _, mr := range mrs {
		status, err := sq.GetQualityGateStatus(fmt.Sprintf("gitua:repo:%d", mr.RepositoryID))
		if err != nil {
			repository.DB.Model(&mr).Update("quality_gate_status", "error")
			continue
		}
		switch status.ProjectStatus.Status {
		case "OK":
			repository.DB.Model(&mr).Update("quality_gate_status", "pass")
		case "ERROR", "WARN":
			repository.DB.Model(&mr).Update("quality_gate_status", "fail")
		}
	}

	log.Printf("[sonar:timeout] checked %d stuck MRs", len(mrs))
	return nil
}
