package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"gitua/internal/model"
	"gitua/internal/repository"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"gorm.io/gorm"
)

type MRService struct{}

type CreateMRReq struct {
	Title        string `json:"title" binding:"required,min=1,max=255"`
	Description  string `json:"description" binding:"max=1000"`
	SourceBranch string `json:"source_branch" binding:"required"`
	TargetBranch string `json:"target_branch" binding:"required"`
	CreatorID    uint   `json:"-"`
}

type SetProtectionReq struct {
	BranchName        string `json:"branch_name" binding:"required"`
	MergeRequiredRole string `json:"merge_required_role" binding:"required,oneof=maintainer owner"`
}

type MRDetailResp struct {
	model.MergeRequest
	CreatorNickname string `json:"creator_nickname"`
	DiffPatch       string `json:"diff_patch,omitempty"` // 包含原子级代码改动补丁
}

var roleWeightsMap = map[string]int{
	"reporter":   5,
	"developer":  10,
	"maintainer": 20,
	"owner":      30,
}

// CreateMergeRequest 🚀 发起合并请求状态机
func (s *MRService) CreateMergeRequest(ctx context.Context, repoID uint, req CreateMRReq) (*model.MergeRequest, error) {
	if req.SourceBranch == req.TargetBranch {
		return nil, errors.New("源分支与目标分支不能相同")
	}

	var repo model.Repository
	if err := repository.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("目标代码仓库不存在")
	}
	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))

	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return nil, fmt.Errorf("物理仓库打开失败: %v", err)
	}

	if _, err := repoObj.Reference(plumbing.NewBranchReferenceName(req.SourceBranch), true); err != nil {
		return nil, fmt.Errorf("源分支 '%s' 在物理仓库中不存在", req.SourceBranch)
	}
	if _, err := repoObj.Reference(plumbing.NewBranchReferenceName(req.TargetBranch), true); err != nil {
		return nil, fmt.Errorf("目标分支 '%s' 在物理仓库中不存在", req.TargetBranch)
	}

	var count int64
	repository.DB.WithContext(ctx).Model(&model.MergeRequest{}).
		Where("repository_id = ? AND source_branch = ? AND target_branch = ? AND status = 'open'", repoID, req.SourceBranch, req.TargetBranch).
		Count(&count)
	if count > 0 {
		return nil, errors.New("409 Conflict: 相同的分支合并请求已存在且处于开放中")
	}

	mr := model.MergeRequest{
		RepositoryID: repoID,
		CreatorID:    req.CreatorID,
		Title:        req.Title,
		Description:  req.Description,
		SourceBranch: req.SourceBranch,
		TargetBranch: req.TargetBranch,
		Status:       "open",
	}

	if err := repository.DB.WithContext(ctx).Create(&mr).Error; err != nil {
		return nil, fmt.Errorf("合并请求单据创建失败: %v", err)
	}

	return &mr, nil
}

// HandleMergeExecution 💥 核心合并履约引擎：分支保护拦截与裸仓库引用指针平移
func (s *MRService) HandleMergeExecution(ctx context.Context, repoID, mrID, userID uint) error {
	var mr model.MergeRequest
	if err := repository.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return errors.New("未找到指定的合并请求记录")
	}

	if mr.RepositoryID != repoID {
		return errors.New("安全预检失败：请求上下文与单据所属仓库不匹配")
	}

	if mr.Status != "open" {
		return fmt.Errorf("状态机冲突：当前合并请求状态为 '%s'，只有 'open' 状态才能合并", mr.Status)
	}

	var protection model.BranchProtection
	err := repository.DB.WithContext(ctx).
		Where("repository_id = ? AND branch_name = ?", repoID, mr.TargetBranch).
		First(&protection).Error

	if err == nil {
		var member model.RepositoryMember
		if err := repository.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, userID).First(&member).Error; err != nil {
			return errors.New("越权拦截：您无权操作受保护分支")
		}

		if roleWeightsMap[member.Role] < roleWeightsMap[protection.MergeRequiredRole] {
			return fmt.Errorf("分支保护拦截：目标分支 '%s' 已启动安全保护，合入该分支至少需要 '%s' 角色权限", mr.TargetBranch, protection.MergeRequiredRole)
		}
	}

	var repo model.Repository
	_ = repository.DB.WithContext(ctx).First(&repo, repoID)
	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))

	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return fmt.Errorf("打开物理仓库失败: %v", err)
	}

	srcRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(mr.SourceBranch), true)
	if err != nil {
		return fmt.Errorf("提取源分支最新提交失败: %v", err)
	}
	srcHash := srcRef.Hash()

	txErr := repository.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		mr.Status = "merged"
		if err := tx.Save(&mr).Error; err != nil {
			return err
		}

		targetRefName := plumbing.NewBranchReferenceName(mr.TargetBranch)
		newTargetRef := plumbing.NewHashReference(targetRefName, srcHash)

		if err := repoObj.Storer.SetReference(newTargetRef); err != nil {
			return fmt.Errorf("裸仓库物理引用更迭失败: %v", err)
		}

		return nil
	})

	return txErr
}

// ListMergeRequests 📋 核心业务：多租户下的 MR 条件分页看板列表
func (s *MRService) ListMergeRequests(ctx context.Context, repoID uint, status string, page, pageSize int) ([]model.MergeRequest, error) {
	var mrs []model.MergeRequest
	db := repository.DB.WithContext(ctx).Where("repository_id = ?", repoID)

	if status != "" {
		db = db.Where("status = ?", status)
	}

	offset := (page - 1) * pageSize
	if err := db.Order("id desc").Offset(offset).Limit(pageSize).Find(&mrs).Error; err != nil {
		return nil, errors.New("拉取合并请求看板失败")
	}

	return mrs, nil
}

// GetMergeRequestDetail 🔍 核心业务：MR 详情追溯与原子树物理 Diff 逆向运算
func (s *MRService) GetMergeRequestDetail(ctx context.Context, repoID, mrID uint) (*MRDetailResp, error) {
	var mr model.MergeRequest
	if err := repository.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return nil, errors.New("合并请求不存在")
	}

	if mr.RepositoryID != repoID {
		return nil, errors.New("越权窃取：数据与代码仓库上下文不符")
	}

	// 捞取创建者昵称
	var creator model.User
	creatorNickname := "未知贡献者"
	if repository.DB.WithContext(ctx).First(&creator, mr.CreatorID).Error == nil {
		creatorNickname = creator.Nickname
	}

	// 🛠️ 硬核底层物理演算：逆向比对两端分支树差异计算 Patch
	var repo model.Repository
	_ = repository.DB.WithContext(ctx).First(&repo, repoID)
	repoDiskPath := filepath.Join("./data/repos", fmt.Sprintf("owner_%d", repo.OwnerID), fmt.Sprintf("%s.git", repo.Name))

	diffPatchStr := "暂无改动差异或无法提取物理变更"
	if repoObj, err := gogit.PlainOpen(repoDiskPath); err == nil {
		// 抓取源分支和目标分支的最新 Commit 节点
		if srcRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(mr.SourceBranch), true); err == nil {
			if tgtRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(mr.TargetBranch), true); err == nil {
				srcCommit, _ := repoObj.CommitObject(srcRef.Hash())
				tgtCommit, _ := repoObj.CommitObject(tgtRef.Hash())

				if srcCommit != nil && tgtCommit != nil {
					srcTree, _ := srcCommit.Tree()
					tgtTree, _ := tgtCommit.Tree()

					// 计算两个文件树之间的 Diff
					if patch, err := tgtTree.Patch(srcTree); err == nil {
						diffPatchStr = patch.String()
					}
				}
			}
		}
	}

	return &MRDetailResp{
		MergeRequest:    mr,
		CreatorNickname: creatorNickname,
		DiffPatch:       diffPatchStr,
	}, nil
}

// UpsertBranchProtection 🔒 核心业务：配置或更迭敏感分支保护规则
func (s *MRService) UpsertBranchProtection(ctx context.Context, repoID uint, req SetProtectionReq) error {
	var bp model.BranchProtection
	err := repository.DB.WithContext(ctx).
		Where("repository_id = ? AND branch_name = ?", repoID, req.BranchName).
		First(&bp).Error

	if err != nil {
		// 说明规则不存在，直接新建
		bp = model.BranchProtection{
			RepositoryID:      repoID,
			BranchName:        req.BranchName,
			MergeRequiredRole: req.MergeRequiredRole,
		}
		if err := repository.DB.WithContext(ctx).Create(&bp).Error; err != nil {
			return errors.New("建立分支保护规则失败")
		}
	} else {
		// 规则存在，执行动态更新
		bp.MergeRequiredRole = req.MergeRequiredRole
		if err := repository.DB.WithContext(ctx).Save(&bp).Error; err != nil {
			return errors.New("更新分支保护规则失败")
		}
	}

	return nil
}
