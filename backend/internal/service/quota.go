package service

import (
	"context"
	"errors"
	"fmt"

	perrors "gitua/pkg/errors"

	"gitua/internal/model"
	"gitua/internal/repository"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// QuotaService enforces repository storage limits
type QuotaService struct {
	DB repository.DBStore
}

func NewQuotaService(db repository.DBStore) *QuotaService {
	return &QuotaService{DB: db}
}

// ReserveQuota atomically checks quota and reserves space in a transaction.
// Returns error if quota would be exceeded; otherwise atomically increments Size and returns nil.
func (s *QuotaService) ReserveQuota(ctx context.Context, repoID uint, delta int64) error {
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var repo model.Repository
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&repo, repoID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
			}
			return err
		}

		if repo.Size+delta > repo.MaxQuota {
			return fmt.Errorf("%w: exceeding repository capacity (used: %d, max: %d, requested: %d)",
				perrors.ErrForbidden, repo.Size, repo.MaxQuota, delta)
		}

		if err := tx.Model(&model.Repository{}).Where("id = ?", repoID).
			Update("size", gorm.Expr("size + ?", delta)).Error; err != nil {
			return fmt.Errorf("update repo size failed: %w", err)
		}
		return nil
	})
}

// CheckEnoughQuota verifies that adding delta bytes won't exceed the repository's max quota.
// DEPRECATED: prefer ReserveQuota for atomic check-and-reserve in upload flows.
func (s *QuotaService) CheckEnoughQuota(ctx context.Context, repoID uint, delta int64) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
		}
		return err
	}

	if repo.Size+delta > repo.MaxQuota {
		return fmt.Errorf("%w: exceeding repository capacity (used: %d, max: %d, requested: %d)",
			perrors.ErrForbidden, repo.Size, repo.MaxQuota, delta)
	}

	return nil
}

// RecordUsage atomically increments the repository's Size by delta
func (s *QuotaService) RecordUsage(ctx context.Context, repoID uint, delta int64) error {
	result := s.DB.WithContext(ctx).Model(&model.Repository{}).Where("id = ?", repoID).
		Update("size", gorm.Expr("size + ?", delta))
	if result.Error != nil {
		return fmt.Errorf("update repo size failed: %w", result.Error)
	}
	return nil
}

// GetUsage returns the current and maximum storage for a repository
func (s *QuotaService) GetUsage(ctx context.Context, repoID uint) (used int64, max int64, err error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return 0, 0, err
	}
	return repo.Size, repo.MaxQuota, nil
}
