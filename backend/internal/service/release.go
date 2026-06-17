package service

import (
	"context"
	"errors"
	"fmt"

	"gitua/internal/model"
	"gitua/internal/repository"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"gorm.io/gorm"
)

type ReleaseService struct {
	DB           repository.DBStore
	PathResolver *repository.RepoPathResolver
}

func NewReleaseService(db repository.DBStore, pr *repository.RepoPathResolver) *ReleaseService {
	return &ReleaseService{DB: db, PathResolver: pr}
}


type CreateReleaseReq struct {
	TagName   string `json:"tag_name" binding:"required,min=1,max=50"`
	Title     string `json:"title" binding:"required,min=1,max=255"`
	Note      string `json:"note" binding:"max=2000"`
	CreatorID uint   `json:"-"`
}

// CreateRelease 🚀 核心物理联动：落库里程碑并物理创建 Git Tag 节点
func (s *ReleaseService) CreateRelease(ctx context.Context, repoID uint, req CreateReleaseReq) (*model.Release, error) {
	// 1. 预检目标仓库
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("目标代码仓库不存在")
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	// 2. 物理打开裸仓库并萃取 HEAD 指针指向的最新 Commit Hash
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("打开物理裸仓库失败: %v", err)
	}

	headRef, err := repoObj.Head()
	if err != nil {
		return nil, fmt.Errorf("发布版本失败：当前仓库尚无 Commit 记录，无法锁死版本: %v", err)
	}
	currentHeadHash := headRef.Hash()

	// 3. 校验该标签名在 Git 裸仓库底层中是否已存在
	tagRefName := plumbing.NewTagReferenceName(req.TagName)
	if _, err := repoObj.Reference(tagRefName, true); err == nil {
		return nil, fmt.Errorf("409 Conflict: Git 物理标签 '%s' 在该仓库中已经存在", req.TagName)
	}

	// 4. 双向一致性事务：本地持久化发布单据 + 裸仓库底层 SetReference
	release := model.Release{
		RepositoryID: repoID,
		CreatorID:    req.CreatorID,
		TagName:      req.TagName,
		Title:        req.Title,
		Note:         req.Note,
	}

	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&release).Error; err != nil {
			return err
		}

		// 🔩 操控物理存储：创建物理 Lightweight Tag
		newTagRef := plumbing.NewHashReference(tagRefName, currentHeadHash)
		if err := repoObj.Storer.SetReference(newTagRef); err != nil {
			return fmt.Errorf("裸仓库物理 Tag 写入失败: %v", err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 5. 📡 顺水推舟：向总线丢入异步事件，激活动态自动化联动！
	GlobalEventBus.PushEvent(repoID, "release", map[string]interface{}{
		"release_id":  release.ID,
		"tag_name":    release.TagName,
		"title":       release.Title,
		"commit_hash": currentHeadHash.String(),
	})

	return &release, nil
}

// ListReleases 获取版本发布里程碑分页看板
func (s *ReleaseService) ListReleases(ctx context.Context, repoID uint, page, pageSize int) ([]model.Release, error) {
	var list []model.Release
	offset := (page - 1) * pageSize
	err := s.DB.WithContext(ctx).
		Where("repository_id = ?", repoID).
		Order("id desc").Offset(offset).Limit(pageSize).
		Find(&list).Error
	return list, err
}

// DeleteRelease soft-deletes a release
func (s *ReleaseService) DeleteRelease(ctx context.Context, repoID, releaseID uint) error {
	var rel model.Release
	if err := s.DB.WithContext(ctx).First(&rel, releaseID).Error; err != nil {
		return fmt.Errorf("release not found")
	}
	if rel.RepositoryID != repoID {
		return fmt.Errorf("release does not belong to this repository")
	}
	return s.DB.WithContext(ctx).Delete(&rel).Error
}
