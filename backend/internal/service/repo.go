package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings" // ✨ 新增：用于标准切分 Diff 文本行
	"time"

	"gitua/internal/model"
	"gitua/internal/repository"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"gorm.io/gorm"
)

type RepoService struct{}

type CreateRepoReq struct {
	Name        string `json:"name" binding:"required,min=1,max=100"`
	Description string `json:"description" binding:"max=500"`
	IsPrivate   bool   `json:"is_private"`
	OwnerID     uint   `json:"-"` // 从 JWT 安全上下文中提取
}

// CreateRepository 🛡️ 工业级双向事务：本地裸仓库初始化与持久化
func (s *RepoService) CreateRepository(ctx context.Context, req CreateRepoReq) (*model.Repository, error) {
	basePath := "./data/repos"
	repoDiskPath := filepath.Join(basePath, fmt.Sprintf("owner_%d", req.OwnerID), fmt.Sprintf("%s.git", req.Name))

	var exist model.Repository
	err := repository.DB.WithContext(ctx).
		Where("owner_id = ? AND name = ?", req.OwnerID, req.Name).
		First(&exist).Error
	if err == nil {
		return nil, errors.New("409 Conflict: 您旗下已存在同名的代码仓库")
	}

	var newRepo model.Repository
	txErr := repository.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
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

		_, err = gogit.PlainInit(repoDiskPath, true)
		if err != nil {
			return fmt.Errorf("磁盘物理裸仓库初始化失败: %v", err)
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
	if err := repository.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))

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
	if err := repository.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))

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
	if err := repository.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("仓库不存在")
	}

	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))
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
