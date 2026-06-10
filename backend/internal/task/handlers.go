package task

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"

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

// HandleSonarScan triggers a SonarQube code quality scan (stub — implemented in M3)
func HandleSonarScan(ctx context.Context, t *asynq.Task) error {
	log.Println("[sonar:scan] received scan task (handler pending full implementation in M3)")
	return nil
}
