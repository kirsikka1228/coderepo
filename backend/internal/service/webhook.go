package service

import (
	"context"
	"errors"

	"gitua/internal/model"
	"gitua/internal/repository"
)

type WebhookService struct {
	DB repository.DBStore
}

func NewWebhookService(db repository.DBStore) *WebhookService {
	return &WebhookService{DB: db}
}


type CreateWebhookReq struct {
	URL    string `json:"url" binding:"required,url"`
	Secret string `json:"secret" binding:"max=100"`
	Events string `json:"events" binding:"required"` // 逗号分隔, 如 "push,release"
}

func (s *WebhookService) AddWebhook(ctx context.Context, repoID uint, req CreateWebhookReq) (*model.Webhook, error) {
	hook := model.Webhook{
		RepositoryID: repoID,
		URL:          req.URL,
		Secret:       req.Secret,
		Events:       req.Events,
		IsActive:     true,
	}
	if err := s.DB.WithContext(ctx).Create(&hook).Error; err != nil {
		return nil, errors.New("Webhook 配置持久化失败")
	}
	return &hook, nil
}

func (s *WebhookService) ListWebhooks(ctx context.Context, repoID uint) ([]model.Webhook, error) {
	var hooks []model.Webhook
	err := s.DB.WithContext(ctx).Where("repository_id = ?", repoID).Find(&hooks).Error
	return hooks, err
}
