package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	perrors "gitua/pkg/errors"

	"gitua/internal/model"
	"gitua/internal/repository"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"gorm.io/gorm"
)

type RepoService struct {
	PathResolver *repository.RepoPathResolver
	DB           repository.DBStore
}

func NewRepoService(db repository.DBStore, pr *repository.RepoPathResolver) *RepoService {
	return &RepoService{DB: db, PathResolver: pr}
}

type CreateRepoReq struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=500"`
	IsPrivate   bool   `json:"is_private"`
	OwnerID     uint   `json:"-"` // 从 JWT 安全上下文中提取
}

// CreateRepository 🛡️ 工业级双向事务：本地裸仓库初始化与持久化
func (s *RepoService) CreateRepository(ctx context.Context, req CreateRepoReq) (*model.Repository, error) {
	repoDiskPath := s.PathResolver.ResolveDiskPath(req.OwnerID, req.Name)

	var exist model.Repository
	err := s.DB.WithContext(ctx).
		Where("owner_id = ? AND name = ?", req.OwnerID, req.Name).
		First(&exist).Error
	if err == nil {
		return nil, fmt.Errorf("%w: 您旗下已存在同名的代码仓库", perrors.ErrConflict)
	}

	// 检查是否存在软删除的同名仓库，有则恢复
	var deleted model.Repository
	if err := s.DB.WithContext(ctx).Unscoped().Where("owner_id = ? AND name = ? AND deleted_at IS NOT NULL", req.OwnerID, req.Name).First(&deleted).Error; err == nil {
		s.DB.WithContext(ctx).Unscoped().Model(&deleted).Update("deleted_at", nil)
		// 确保磁盘目录存在，并设置 push 配置
		if _, err := os.Stat(repoDiskPath); os.IsNotExist(err) {
			gogit.PlainInit(repoDiskPath, false)
		}
		if repoObj, err := gogit.PlainOpen(repoDiskPath); err == nil {
			if cfg, err := repoObj.Config(); err == nil {
				cfg.Raw.Section("receive").AddOption("denyCurrentBranch", "ignore")
				repoObj.SetConfig(cfg)
			}
		}
		return &deleted, nil
	}

	var newRepo model.Repository
	txErr := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		newRepo = model.Repository{
			OwnerID:     req.OwnerID,
			Name:        req.Name,
			Description: req.Description,
			IsPrivate:   req.IsPrivate,
			Size:        0,
			MaxQuota:    1073741824,
		}
		if err := tx.Create(&newRepo).Error; err != nil {
			return fmt.Errorf("数据库记录创建失败: %v", err)
		}

		member := model.RepositoryMember{
			RepositoryID: newRepo.ID,
			UserID:       req.OwnerID,
			Role:         "owner",
		}
		if err := tx.Create(&member).Error; err != nil {
			return fmt.Errorf("仓库成员初始化失败: %v", err)
		}

		_, err = gogit.PlainInit(repoDiskPath, false)
		if err != nil {
			return fmt.Errorf("???????????: %v", err)
		}

		// ??????? push ?? + ???? README
		if repoObj, err := gogit.PlainOpen(repoDiskPath); err == nil {
			// ?????????????????????
			if cfg, err := repoObj.Config(); err == nil {
				cfg.Raw.Section("receive").AddOption("denyCurrentBranch", "ignore")
				repoObj.SetConfig(cfg)
			}
			// ???? README ??
			if wt, err := repoObj.Worktree(); err == nil {
				readmePath := filepath.Join(repoDiskPath, "README.md")
				os.WriteFile(readmePath, []byte("# "+req.Name+"\n\n"+req.Description+"\n"), 0644)
				wt.Add("README.md")
				wt.Commit("chore: ?????", &gogit.CommitOptions{
					Author: &object.Signature{Name: "gitua", Email: "gitua@localhost", When: time.Now()},
				})
			}
		}

		return nil
	})

	if txErr != nil {
		if _, err := os.Stat(repoDiskPath); err == nil {
			_ = os.RemoveAll(repoDiskPath)
		}
		return nil, txErr
	}

	return &newRepo, nil
}

// BranchResp 分支轻量级标准返回实体
type BranchResp struct {
	Name     string `json:"name"`
	IsHead   bool   `json:"is_head"`
	CommitID string `json:"commit_id"`
}

// CommitResp 提交历史标准分页返回实体
type CommitResp struct {
	Hash        string    `json:"hash"`
	AuthorName  string    `json:"author_name"`
	AuthorEmail string    `json:"author_email"`
	Message     string    `json:"message"`
	CommittedAt time.Time `json:"committed_at"`
}

// DiffFileResp 单个文件的行级改动差异实体
type DiffFileResp struct {
	OldPath  string      `json:"old_path"`  // 旧文件路径
	NewPath  string      `json:"new_path"`  // 新文件路径
	IsBinary bool        `json:"is_binary"` // 是否为二进制
	IsNew    bool        `json:"is_new"`    // 是否完全新建
	IsDelete bool        `json:"is_delete"` // 是否完全删除
	Chunks   []DiffChunk `json:"chunks"`    // 改动块集合
}

// DiffChunk 代码改动块
type DiffChunk struct {
	Content string `json:"content"` // 差异行文本
	Type    string `json:"type"`    // normal / add / del
}

// GetRepositoryBranches 🌿 核心解析：流式提取本地物理裸仓库的所有分支树
func (s *RepoService) GetRepositoryBranches(ctx context.Context, repoID uint) ([]BranchResp, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("打开物理仓库失败: %v", err)
	}

	headRef, err := repoObj.Head()
	if err != nil && !errors.Is(err, plumbing.ErrReferenceNotFound) {
		return nil, fmt.Errorf("解析仓库安全 HEAD 失败: %v", err)
	}

	refIter, err := repoObj.References()
	if err != nil {
		return nil, err
	}
	defer refIter.Close()

	var branches []BranchResp
	_ = refIter.ForEach(func(ref *plumbing.Reference) error {
		if ref.Name().IsBranch() {
			isHead := false
			if headRef != nil && headRef.Name() == ref.Name() {
				isHead = true
			}
			branches = append(branches, BranchResp{
				Name:     ref.Name().Short(),
				IsHead:   isHead,
				CommitID: ref.Hash().String(),
			})
		}
		return nil
	})

	return branches, nil
}

// GetRepositoryCommits 🌲 核心解析：沿 Commit 历史拓扑图向下分页追溯
func (s *RepoService) GetRepositoryCommits(ctx context.Context, repoID uint, branchName string, page, pageSize int) ([]CommitResp, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("打开物理仓库失败: %v", err)
	}

	var targetHash plumbing.Hash
	if branchName == "" {
		headRef, err := repoObj.Head()
		if err != nil {
			return []CommitResp{}, nil
		}
		targetHash = headRef.Hash()
	} else {
		branchRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(branchName), true)
		if err != nil {
			return nil, fmt.Errorf("未找到分支: %s", branchName)
		}
		targetHash = branchRef.Hash()
	}

	logIter, err := repoObj.Log(&gogit.LogOptions{From: targetHash})
	if err != nil {
		return nil, err
	}
	defer logIter.Close()

	offset := (page - 1) * pageSize
	limit := pageSize

	var commits []CommitResp
	currentIndex := 0

	err = logIter.ForEach(func(commit *object.Commit) error {
		if currentIndex >= offset && len(commits) < limit {
			commits = append(commits, CommitResp{
				Hash:        commit.Hash.String(),
				AuthorName:  commit.Author.Name,
				AuthorEmail: commit.Author.Email,
				Message:     commit.Message,
				CommittedAt: commit.Committer.When,
			})
		}
		currentIndex++
		if len(commits) >= limit {
			return errors.New("EOF_STOP")
		}
		return nil
	})

	if err != nil && err.Error() != "EOF_STOP" {
		return nil, err
	}

	return commits, nil
}

// GetRepositoryDiff 💥 核心引擎：对比两个 Commit Hash 之间的物理行级差异
func (s *RepoService) GetRepositoryDiff(ctx context.Context, repoID uint, fromHashStr, toHashStr string) ([]DiffFileResp, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("打开物理仓库失败: %v", err)
	}

	if fromHashStr == "" || toHashStr == "" {
		return nil, errors.New("缺少比对的目标 Commit Hash 凭证")
	}

	fromCommit, err := repoObj.CommitObject(plumbing.NewHash(fromHashStr))
	if err != nil {
		return nil, fmt.Errorf("无效的基准 Commit: %v", err)
	}
	toCommit, err := repoObj.CommitObject(plumbing.NewHash(toHashStr))
	if err != nil {
		return nil, fmt.Errorf("无效的对比 Commit: %v", err)
	}

	fromTree, err := fromCommit.Tree()
	if err != nil {
		return nil, err
	}
	toTree, err := toCommit.Tree()
	if err != nil {
		return nil, err
	}

	patch, err := fromTree.PatchContext(ctx, toTree)
	if err != nil {
		return nil, fmt.Errorf("生成树形 Patch 失败: %v", err)
	}

	var diffResult []DiffFileResp

	for _, filePatch := range patch.FilePatches() {
		fromFile, toFile := filePatch.Files()

		diffFile := DiffFileResp{
			IsBinary: filePatch.IsBinary(),
			Chunks:   []DiffChunk{},
		}

		if fromFile == nil {
			diffFile.IsNew = true
			diffFile.NewPath = toFile.Path()
		} else if toFile == nil {
			diffFile.IsDelete = true
			diffFile.OldPath = fromFile.Path()
		} else {
			diffFile.OldPath = fromFile.Path()
			diffFile.NewPath = toFile.Path()
		}

		if diffFile.IsBinary {
			diffResult = append(diffResult, diffFile)
			continue
		}

		for _, chunk := range filePatch.Chunks() {
			// ✨ 核心修复点：将 chunk.Lines() 升级为跨版本兼容的 chunk.Content() 解析机制
			content := chunk.Content()
			if content == "" {
				continue
			}

			// 以换行符安全切割出代码行行流
			lines := strings.Split(content, "\n")

			// 🛡️ 熔断风险防御：若单文件改动内容行数超过 10000 行则强行阻断，防止 OOM 宕机
			if len(lines) > 10000 {
				diffFile.Chunks = append(diffFile.Chunks, DiffChunk{
					Content: "⚠️ [文件改动过大，后端引擎已自动阻断行级渲染以保护服务器，请在本地 Git 客户端查看详情]",
					Type:    "normal",
				})
				break
			}

			var opType string
			switch chunk.Type() {
			case 1: // Add
				opType = "add"
			case 2: // Delete
				opType = "del"
			default:
				opType = "normal"
			}

			for _, line := range lines {
				// 过滤标准 Diff 生成时尾部可能遗留的空串
				if line == "" && opType == "normal" {
					continue
				}
				diffFile.Chunks = append(diffFile.Chunks, DiffChunk{
					Content: line,
					Type:    opType,
				})
			}
		}

		diffResult = append(diffResult, diffFile)
	}

	return diffResult, nil
}

// DeleteRepository soft-deletes a repository. Only the owner can delete.
func (s *RepoService) DeleteRepository(ctx context.Context, repoID uint, userID uint) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}

	if repo.OwnerID != userID {
		return fmt.Errorf("%w: only the repository owner can delete it", perrors.ErrForbidden)
	}

	if err := s.DB.WithContext(ctx).Delete(&repo).Error; err != nil {
		return fmt.Errorf("soft delete failed: %w", err)
	}

	return nil
}

// RestoreRepository restores a soft-deleted repository.
func (s *RepoService) RestoreRepository(ctx context.Context, repoID uint) error {
	if err := s.DB.WithContext(ctx).Unscoped().Model(&model.Repository{}).Where("id = ?", repoID).Update("deleted_at", nil).Error; err != nil {
		return fmt.Errorf("restore failed: %w", err)
	}

	return nil
}

// PurgeExpiredRepositories hard-deletes repositories that have been soft-deleted for more than retentionDays.
// Returns the count of purged repositories.
func (s *RepoService) PurgeExpiredRepositories(ctx context.Context, retentionDays int) (int, error) {
	cutoff := fmt.Sprintf("NOW() - INTERVAL '%d days'", retentionDays)

	var repos []model.Repository
	if err := s.DB.WithContext(ctx).Unscoped().Where("deleted_at IS NOT NULL AND deleted_at < " + cutoff).Find(&repos).Error; err != nil {
		return 0, fmt.Errorf("query expired repos failed: %w", err)
	}

	purged := 0
	for _, repo := range repos {
		diskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
		_ = os.RemoveAll(diskPath)

		if err := s.DB.WithContext(ctx).Unscoped().Delete(&repo).Error; err != nil {
			fmt.Printf("Purge error for repo %d: %v\n", repo.ID, err)
			continue
		}
		purged++
		fmt.Printf("Purged repository %d (%s)\n", repo.ID, repo.Name)
	}

	return purged, nil
}

// ListRepositories returns all repositories owned by or accessible to the given user
func (s *RepoService) ListRepositories(ctx context.Context, userID uint) ([]model.Repository, error) {
	var repos []model.Repository
	s.DB.WithContext(ctx).Preload("User").Where("owner_id = ?", userID).Find(&repos)

	var repoIDs []uint
	s.DB.WithContext(ctx).Model(&model.RepositoryMember{}).Where("user_id = ?", userID).Pluck("repository_id", &repoIDs)
	if len(repoIDs) > 0 {
		var memberRepos []model.Repository
		s.DB.WithContext(ctx).Preload("User").Where("id IN ? AND owner_id != ?", repoIDs, userID).Find(&memberRepos)
		repos = append(repos, memberRepos...)
	}
	return repos, nil
}

// ForkRepository creates a copy of a repository for the given user
func (s *RepoService) ForkRepository(ctx context.Context, sourceRepoID, targetUserID uint, newName string) (*model.Repository, error) {
	var src model.Repository
	if err := s.DB.WithContext(ctx).First(&src, sourceRepoID).Error; err != nil {
		return nil, fmt.Errorf("source repository not found")
	}
	// Create new repo via CreateRepository
	req := CreateRepoReq{Name: newName, Description: "Forked from " + src.Name, OwnerID: targetUserID}
	newRepo, err := s.CreateRepository(ctx, req)
	if err != nil { return nil, err }

	// Copy files from source
	srcPath := s.PathResolver.ResolveDiskPath(src.OwnerID, src.Name)
	dstPath := s.PathResolver.ResolveDiskPath(targetUserID, newName)
	// Use go-git to fetch from source
	srcObj, _ := gogit.PlainOpen(srcPath)
	dstObj, _ := gogit.PlainOpen(dstPath)
	if srcObj != nil && dstObj != nil {
		if remote, err := dstObj.CreateRemote(&config.RemoteConfig{Name: "origin", URLs: []string{srcPath}}); err == nil {
			remote.Fetch(&gogit.FetchOptions{RefSpecs: []config.RefSpec{"+refs/heads/*:refs/heads/*"}})
		}
	}
	return newRepo, nil
}

// GetRepoByOwnerName resolves a repository by its owner nickname and repo name
func (s *RepoService) GetRepoByOwnerName(ctx context.Context, ownerName, repoName string) (*model.Repository, error) {
	var user model.User
	if err := s.DB.WithContext(ctx).Where("nickname = ?", ownerName).First(&user).Error; err != nil {
		return nil, fmt.Errorf("%w: owner not found", perrors.ErrNotFound)
	}
	var repo model.Repository
	if err := s.DB.WithContext(ctx).Where("owner_id = ? AND name = ?", user.ID, repoName).First(&repo).Error; err != nil {
		return nil, fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	return &repo, nil
}

// FileEntry represents a file or directory in the repository tree
type FileEntry struct {
	Name string `json:"name"`
	Type string `json:"type"` // "dir" or "file"
	Size int64  `json:"size"`
	Path string `json:"path"`
}

// GetFileTree returns the file tree at the given path in a repository
func (s *RepoService) GetFileTree(ctx context.Context, repoID uint, branch, dirPath string) ([]FileEntry, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}

	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("open repo failed: %w", err)
	}

	var ref *plumbing.Reference
	if branch == "" {
		ref, err = repoObj.Head()
	} else {
		ref, err = repoObj.Reference(plumbing.NewBranchReferenceName(branch), true)
	}
	if err != nil {
		return []FileEntry{}, nil
	}

	commit, err := repoObj.CommitObject(ref.Hash())
	if err != nil {
		return nil, err
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}

	if dirPath != "" {
		tree, err = tree.Tree(dirPath)
		if err != nil {
			return []FileEntry{}, nil
		}
	}

	if tree == nil {
		return []FileEntry{}, nil
	}

	var entries []FileEntry
	for _, e := range tree.Entries {
		isDir := e.Mode.IsFile()
		entry := FileEntry{
			Name: e.Name,
			Path: e.Name,
			Type: "file",
		}
		if !isDir {
			entry.Type = "dir"
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// GetFileBlob returns the content of a file at the given path in a repository
func (s *RepoService) GetFileBlob(ctx context.Context, repoID uint, branch, filePath string) ([]byte, error) {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}

	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("open repo failed: %w", err)
	}

	var ref *plumbing.Reference
	if branch == "" {
		ref, err = repoObj.Head()
	} else {
		ref, err = repoObj.Reference(plumbing.NewBranchReferenceName(branch), true)
	}
	if err != nil {
		return nil, fmt.Errorf("branch not found: %w", err)
	}

	commit, err := repoObj.CommitObject(ref.Hash())
	if err != nil {
		return nil, err
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, err
	}

	file, err := tree.File(filePath)
	if err != nil {
		return nil, fmt.Errorf("%w: file not found in tree", perrors.ErrNotFound)
	}
	blobData, err := file.Contents()
	if err != nil {
		return nil, err
	}
	return []byte(blobData), nil
}

// CreateBranch creates a new branch from the given base ref
func (s *RepoService) CreateBranch(ctx context.Context, repoID uint, branchName, baseRef string) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return fmt.Errorf("open repo failed: %w", err)
	}
	var hash plumbing.Hash
	if plumbing.IsHash(baseRef) {
		hash = plumbing.NewHash(baseRef)
	} else {
		ref, err := repoObj.Reference(plumbing.NewBranchReferenceName(baseRef), true)
		if err != nil {
			return fmt.Errorf("base ref not found: %s", baseRef)
		}
		hash = ref.Hash()
	}
	newRef := plumbing.NewHashReference(plumbing.NewBranchReferenceName(branchName), hash)
	return repoObj.Storer.SetReference(newRef)
}

// DeleteBranch removes a branch reference (prevents deleting HEAD)
func (s *RepoService) DeleteBranch(ctx context.Context, repoID uint, branchName string) error {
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
	if err == nil && headRef.Name().Short() == branchName {
		return fmt.Errorf("%w: cannot delete the default branch", perrors.ErrForbidden)
	}
	return repoObj.Storer.RemoveReference(plumbing.NewBranchReferenceName(branchName))
}

// UpdateRepoReq is the request body for updating repository settings
type UpdateRepoReq struct {
	Description *string `json:"description"`
	IsPrivate   *bool   `json:"is_private"`
}

// UpdateRepository modifies repo metadata (description, visibility). Owner only.
func (s *RepoService) UpdateRepository(ctx context.Context, repoID, userID uint, req UpdateRepoReq) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	if repo.OwnerID != userID {
		return fmt.Errorf("%w: only owner can update settings", perrors.ErrForbidden)
	}
	updates := map[string]interface{}{}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.IsPrivate != nil {
		updates["is_private"] = *req.IsPrivate
	}
	return s.DB.WithContext(ctx).Model(&repo).Updates(updates).Error
}

// CommitFileReq is the request for Web IDE file editing
type CommitFileReq struct {
	Branch   string `json:"branch" binding:"required"`
	FilePath string `json:"file_path" binding:"required"`
	Content  string `json:"content" binding:"required"`
	Message  string `json:"message" binding:"required"`
	BaseHash string `json:"base_hash" binding:"required"`
}

// CommitFile writes file content and creates a commit with optimistic locking
func (s *RepoService) CommitFile(ctx context.Context, repoID, userID uint, req CommitFileReq) error {
	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return fmt.Errorf("%w: repository not found", perrors.ErrNotFound)
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return fmt.Errorf("open repo failed: %w", err)
	}
	branchRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(req.Branch), true)
	if err != nil {
		return fmt.Errorf("branch not found: %s", req.Branch)
	}
	if branchRef.Hash().String() != req.BaseHash {
		return fmt.Errorf("%w: file was modified by another user, please refresh and retry", perrors.ErrConflict)
	}
	wt, err := repoObj.Worktree()
	if err != nil {
		return fmt.Errorf("worktree failed: %w", err)
	}
	fullPath := repoDiskPath + "/" + req.FilePath
	os.MkdirAll(fullPath[:len(fullPath)-len(req.FilePath)+strings.LastIndex(req.FilePath, "/")], 0755)
	os.WriteFile(fullPath, []byte(req.Content), 0644)
	wt.Add(req.FilePath)
	var user model.User
	if s.DB.WithContext(ctx).First(&user, userID).Error != nil {
		user.Nickname = "unknown"
	}
	_, err = wt.Commit(req.Message, &gogit.CommitOptions{
		Author: &object.Signature{Name: user.Nickname, Email: user.Email, When: time.Now()},
	})
	return err
}
