package service

import (
	"context"
	"fmt"

	perrors "gitua/pkg/errors"
	"gitua/internal/model"
)

func (s *RepoService) UpsertSonarQubeConfig(ctx context.Context, repoID uint, baseURL, projectKey, authToken string) error {
	var cfg model.RepoSonarQube
	err := s.DB.WithContext(ctx).Where("repository_id = ?", repoID).First(&cfg).Error
	if err == nil {
		cfg.BaseURL = baseURL
		cfg.ProjectKey = projectKey
		cfg.AuthToken = authToken
		return s.DB.WithContext(ctx).Save(&cfg).Error
	}
	cfg = model.RepoSonarQube{RepositoryID: repoID, BaseURL: baseURL, ProjectKey: projectKey, AuthToken: authToken}
	return s.DB.WithContext(ctx).Create(&cfg).Error
}

func (s *RepoService) GetSonarQubeConfig(ctx context.Context, repoID uint) (*model.RepoSonarQube, error) {
	var cfg model.RepoSonarQube
	if err := s.DB.WithContext(ctx).Where("repository_id = ?", repoID).First(&cfg).Error; err != nil {
		return nil, fmt.Errorf("%w: sonarqube config not found for this repository", perrors.ErrNotFound)
	}
	return &cfg, nil
}