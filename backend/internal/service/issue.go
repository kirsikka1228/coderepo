package service

import (
	"context"
	"time"

	"gitua/internal/model"
	"gitua/internal/repository"
)

type IssueService struct {
	DB repository.DBStore
}

func NewIssueService(db repository.DBStore) *IssueService {
	return &IssueService{DB: db}
}

type CreateIssueReq struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

func (s *IssueService) CreateIssue(ctx context.Context, repoID, userID uint, req CreateIssueReq) (*model.Issue, error) {
	issue := model.Issue{
		RepositoryID: repoID,
		CreatorID:    userID,
		Title:        req.Title,
		Description:  req.Description,
		Status:       "open",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.DB.WithContext(ctx).Create(&issue).Error; err != nil {
		return nil, err
	}
	return &issue, nil
}

func (s *IssueService) ListIssues(ctx context.Context, repoID uint, status string, page, pageSize int) ([]model.Issue, error) {
	var issues []model.Issue
	db := s.DB.WithContext(ctx).Where("repository_id = ?", repoID)
	if status != "" {
		db = db.Where("status = ?", status)
	}
	offset := (page - 1) * pageSize
	db.Order("id desc").Offset(offset).Limit(pageSize).Find(&issues)
	return issues, db.Error
}

func (s *IssueService) UpdateIssueStatus(ctx context.Context, repoID, issueID uint, status string) error {
	return s.DB.WithContext(ctx).Model(&model.Issue{}).
		Where("id = ? AND repository_id = ?", issueID, repoID).
		Update("status", status).Error
}
