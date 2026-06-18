package service

import (
	"context"
	"fmt"

	perrors "gitua/pkg/errors"
	"gitua/internal/model"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type CommitFileEntry struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

func (s *RepoService) RenameBranch(ctx context.Context, repoID uint, oldName, newName string) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return fmt.Errorf("open repo failed: %w", err)
	}
	headRef, err := repoObj.Head()
	if err == nil && headRef.Name().Short() == oldName {
		return fmt.Errorf("%w: cannot rename the default branch", perrors.ErrForbidden)
	}
	oldRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(oldName), true)
	if err != nil {
		return fmt.Errorf("branch not found: %s", oldName)
	}
	newRef := plumbing.NewHashReference(plumbing.NewBranchReferenceName(newName), oldRef.Hash())
	if err := repoObj.Storer.SetReference(newRef); err != nil {
		return fmt.Errorf("create new branch ref failed: %w", err)
	}
	return repoObj.Storer.RemoveReference(plumbing.NewBranchReferenceName(oldName))
}

func (s *RepoService) GetCommitFiles(ctx context.Context, repoID uint, hashStr string) ([]CommitFileEntry, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("open repo failed: %w", err)
	}
	hash := plumbing.NewHash(hashStr)
	commit, err := repoObj.CommitObject(hash)
	if err != nil {
		return nil, fmt.Errorf("commit not found: %s", hashStr)
	}
	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}
	parentTree := &object.Tree{}
	if commit.NumParents() > 0 {
		parent, _ := commit.Parent(0)
		if parent != nil {
			parentTree, _ = parent.Tree()
		}
	}
	patch, err := parentTree.Patch(tree)
	if err != nil {
		return nil, err
	}
	var entries []CommitFileEntry
	for _, fp := range patch.FilePatches() {
		from, to := fp.Files()
		entry := CommitFileEntry{Status: "modified"}
		if from == nil {
			entry.Path = to.Path(); entry.Status = "added"
		} else if to == nil {
			entry.Path = from.Path(); entry.Status = "deleted"
		} else {
			entry.Path = to.Path()
			if from.Path() != to.Path() { entry.Status = "renamed" }
		}
		entries = append(entries, entry)
	}
	if entries == nil { entries = []CommitFileEntry{} }
	return entries, nil
}

func (s *RepoService) SetDefaultBranch(ctx context.Context, repoID uint, branchName string) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil { return fmt.Errorf("open repo failed: %w", err) }
	branchRef := plumbing.NewBranchReferenceName(branchName)
	if _, err := repoObj.Reference(branchRef, true); err != nil {
		return fmt.Errorf("branch not found: %s", branchName)
	}
	headRef := plumbing.NewSymbolicReference(plumbing.HEAD, branchRef)
	return repoObj.Storer.SetReference(headRef)
}

func (s *RepoService) GetDefaultBranch(ctx context.Context, repoID uint) (string, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return "", fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil { return "", fmt.Errorf("open repo failed: %w", err) }
	headRef, err := repoObj.Head()
	if err != nil { return "", err }
	return headRef.Name().Short(), nil
}

func (s *RepoService) StarRepo(ctx context.Context, userID, repoID uint) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	star := model.Star{UserID: userID, RepositoryID: repoID}
	if err := s.DB.WithContext(ctx).Create(&star).Error; err != nil {
		return fmt.Errorf("%w: already starred or database error", perrors.ErrConflict)
	}
	return nil
}

func (s *RepoService) UnstarRepo(ctx context.Context, userID, repoID uint) error {
	result := s.DB.WithContext(ctx).Where("user_id = ? AND repository_id = ?", userID, repoID).Delete(&model.Star{})
	if result.RowsAffected == 0 {
		return fmt.Errorf("%w: star not found", perrors.ErrNotFound)
	}
	return result.Error
}

func (s *RepoService) ListStarredRepos(ctx context.Context, userID uint) ([]model.Repository, error) {
	var repoIDs []uint
	s.DB.WithContext(ctx).Model(&model.Star{}).Where("user_id = ?", userID).Pluck("repository_id", &repoIDs)
	if len(repoIDs) == 0 { return []model.Repository{}, nil }
	var repos []model.Repository
	s.DB.WithContext(ctx).Preload("User").Where("id IN ?", repoIDs).Find(&repos)
	return repos, nil
}

func (s *RepoService) IsStarred(ctx context.Context, userID, repoID uint) (bool, error) {
	var count int64
	s.DB.WithContext(ctx).Model(&model.Star{}).Where("user_id = ? AND repository_id = ?", userID, repoID).Count(&count)
	return count > 0, nil
}
