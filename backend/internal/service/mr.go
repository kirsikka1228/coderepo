package service

import (
	"context"
	"errors"
	"fmt"

	perrors "gitua/pkg/errors"

	"gitua/internal/model"
	"gitua/internal/repository"

	"log"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"

	"gitua/internal/task"
)

type MRService struct {
	PathResolver *repository.RepoPathResolver
	DB           repository.DBStore
}

func NewMRService(db repository.DBStore, pr *repository.RepoPathResolver) *MRService {
	return &MRService{DB: db, PathResolver: pr}
}

type CreateMRReq struct {
	Title        string `json:"title" binding:"required,min=1,max=255"`
	Description  string `json:"description" binding:"max=1000"`
	SourceBranch string `json:"source_branch" binding:"required"`
	TargetBranch string `json:"target_branch" binding:"required"`
	CreatorID    uint   `json:"-"`
}

type SetProtectionReq struct {
	BranchName         string `json:"branch_name" binding:"required"`
	MergeRequiredRole  string
	RequireQualityGate *bool `json:"merge_required_role" binding:"required,oneof=maintainer owner"`
}

type MRDetailResp struct {
	model.MergeRequest
	CreatorNickname string `json:"creator_nickname"`
	DiffPatch       string `json:"diff_patch,omitempty"` // 包含原子级代码改动补丁
}

// CreateMergeRequest 🚀 发起合并请求状态机
func (s *MRService) CreateMergeRequest(ctx context.Context, repoID uint, req CreateMRReq) (*model.MergeRequest, error) {
	if req.SourceBranch == req.TargetBranch {
		return nil, errors.New("源分支与目标分支不能相同")
	}

	var repo model.Repository
	if err := s.DB.WithContext(ctx).First(&repo, repoID).Error; err != nil {
		return nil, errors.New("目标代码仓库不存在")
	}
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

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
	s.DB.WithContext(ctx).Model(&model.MergeRequest{}).
		Where("repository_id = ? AND source_branch = ? AND target_branch = ? AND status = 'open'", repoID, req.SourceBranch, req.TargetBranch).
		Count(&count)
	if count > 0 {
		return nil, fmt.Errorf("%w: 相同的分支合并请求已存在且处于开放中", perrors.ErrConflict)
	}
	conflict, _ := s.detectMergeConflicts(repoDiskPath, req.SourceBranch, req.TargetBranch)

	mr := model.MergeRequest{
		RepositoryID: repoID,
		CreatorID:    req.CreatorID,
		Title:        req.Title,
		Description:  req.Description,
		SourceBranch: req.SourceBranch,
		TargetBranch: req.TargetBranch,
		Status:       "open",
		HasConflicts: conflict,
	}

	if err := s.DB.WithContext(ctx).Create(&mr).Error; err != nil {
		return nil, fmt.Errorf("合并请求单据创建失败: %v", err)
	}

	// Enqueue SonarQube scan asynchronously
	taskClient := task.NewClient()
	scanPayload := task.SonarScanPayload{
		RepoID:     repoID,
		MRID:       mr.ID,
		ProjectKey: fmt.Sprintf("gitua:repo:%d", repoID),
	}
	if enqErr := taskClient.Enqueue(task.TypeSonarScan, scanPayload, asynq.MaxRetry(3)); enqErr != nil {
		log.Printf("Failed to enqueue sonar scan for MR %d: %v", mr.ID, enqErr)
	}
	taskClient.Close()
	return &mr, nil
}

// HandleMergeExecution 💥 核心合并履约引擎：分支保护拦截与裸仓库引用指针平移
func (s *MRService) MergeMR(ctx context.Context, repoID, mrID, userID uint) error {
	var mr model.MergeRequest
	if err := s.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return errors.New("未找到指定的合并请求记录")
	}

	if mr.RepositoryID != repoID {
		return errors.New("安全预检失败：请求上下文与单据所属仓库不匹配")
	}

	if mr.Status != "open" {
		return fmt.Errorf("状态机冲突：当前合并请求状态为 '%s'，只有 'open' 状态才能合并", mr.Status)
	}

	var protection model.BranchProtection
	err := s.DB.WithContext(ctx).
		Where("repository_id = ? AND branch_name = ?", repoID, mr.TargetBranch).
		First(&protection).Error

	if err == nil {
		var member model.RepositoryMember
		if err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, userID).First(&member).Error; err != nil {
			return errors.New("越权拦截：您无权操作受保护分支")
		}

		userRole := model.Role(member.Role)
		requiredRole := model.Role(protection.MergeRequiredRole)
		if !userRole.HasMinRole(requiredRole) {
			return fmt.Errorf("branch protection: target branch '%s' requires at least '%s' role to merge", mr.TargetBranch, protection.MergeRequiredRole)
		}

		// Quality gate enforcement for protected branches
		if protection.RequireQualityGate {
			if mr.QualityGateStatus == "fail" {
				return fmt.Errorf("%w: quality gate failed — merge blocked. Use force merge with Maintainer+ role to override", perrors.ErrForbidden)
			}
			if mr.QualityGateStatus == "scanning" {
				return fmt.Errorf("%w: quality gate scan in progress — please wait for results or use force merge", perrors.ErrForbidden)
			}
		}
	}

	return s.executeMerge(ctx, &mr, repoID, userID)
}

// ListMergeRequests 📋 核心业务：多租户下的 MR 条件分页看板列表
func (s *MRService) GetMergeRequestList(ctx context.Context, repoID uint, status string, page, pageSize int) ([]model.MergeRequest, error) {
	var mrs []model.MergeRequest
	db := s.DB.WithContext(ctx).Where("repository_id = ?", repoID)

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
	if err := s.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return nil, errors.New("合并请求不存在")
	}

	if mr.RepositoryID != repoID {
		return nil, errors.New("越权窃取：数据与代码仓库上下文不符")
	}

	// 捞取创建者昵称
	var creator model.User
	creatorNickname := "未知贡献者"
	if s.DB.WithContext(ctx).First(&creator, mr.CreatorID).Error == nil {
		creatorNickname = creator.Nickname
	}

	// 🛠️ 硬核底层物理演算：逆向比对两端分支树差异计算 Patch
	var repo model.Repository
	_ = s.DB.WithContext(ctx).First(&repo, repoID)
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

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
	err := s.DB.WithContext(ctx).
		Where("repository_id = ? AND branch_name = ?", repoID, req.BranchName).
		First(&bp).Error

	if err != nil {
		// 说明规则不存在，直接新建
		bp = model.BranchProtection{
			RepositoryID:      repoID,
			BranchName:        req.BranchName,
			MergeRequiredRole: req.MergeRequiredRole,
		}
		if err := s.DB.WithContext(ctx).Create(&bp).Error; err != nil {
			return errors.New("建立分支保护规则失败")
		}
	} else {
		// 规则存在，执行动态更新
		bp.MergeRequiredRole = req.MergeRequiredRole
		if err := s.DB.WithContext(ctx).Save(&bp).Error; err != nil {
			return errors.New("更新分支保护规则失败")
		}
	}

	return nil
}

// executeMerge performs the low-level git merge of the source branch into the target branch.
// It does NOT check quality gates or branch protection — those are handled by callers.
func (s *MRService) executeMerge(ctx context.Context, mr *model.MergeRequest, repoID, userID uint) error {
	var repo model.Repository
	_ = s.DB.WithContext(ctx).First(&repo, repoID)
	repoDiskPath := s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)

	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return fmt.Errorf("repo open failed: %v", err)
	}

	srcRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(mr.SourceBranch), true)
	if err != nil {
		return fmt.Errorf("source branch ref failed: %v", err)
	}
	tgtRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(mr.TargetBranch), true)
	if err != nil {
		return fmt.Errorf("target branch ref failed: %v", err)
	}

	srcCommit, err := repoObj.CommitObject(srcRef.Hash())
	if err != nil {
		return fmt.Errorf("source commit parse failed: %v", err)
	}
	tgtCommit, err := repoObj.CommitObject(tgtRef.Hash())
	if err != nil {
		return fmt.Errorf("target commit parse failed: %v", err)
	}

	isAncestor, err := tgtCommit.IsAncestor(srcCommit)
	if err != nil {
		return fmt.Errorf("ancestor check failed: %v", err)
	}
	if !isAncestor {
		conflict, _ := s.detectMergeConflicts(repoDiskPath, mr.SourceBranch, mr.TargetBranch)
		if conflict {
			return fmt.Errorf("merge refused: source %s has conflicts with target %s", mr.SourceBranch, mr.TargetBranch)
		}
		return fmt.Errorf("merge refused: source %s is not a descendant of target %s (non-ff)", mr.SourceBranch, mr.TargetBranch)
	}

	srcHash := srcRef.Hash()

	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		mr.Status = "merged"
		if err := tx.Save(&mr).Error; err != nil {
			return err
		}
		targetRefName := plumbing.NewBranchReferenceName(mr.TargetBranch)
		newTargetRef := plumbing.NewHashReference(targetRefName, srcHash)
		if err := repoObj.Storer.SetReference(newTargetRef); err != nil {
			return fmt.Errorf("bare repo ref update failed: %v", err)
		}
		return nil
	})
}

// detectMergeConflicts performs a three-way merge check using the merge base.
// Returns true if the source and target branches have conflicting changes.
func (s *MRService) detectMergeConflicts(repoDiskPath, sourceBranch, targetBranch string) (bool, error) {
	repoObj, err := gogit.PlainOpen(repoDiskPath)
	if err != nil {
		return false, err
	}

	srcRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(sourceBranch), true)
	if err != nil {
		return false, err
	}
	tgtRef, err := repoObj.Reference(plumbing.NewBranchReferenceName(targetBranch), true)
	if err != nil {
		return false, err
	}

	srcCommit, err := repoObj.CommitObject(srcRef.Hash())
	if err != nil {
		return false, err
	}
	tgtCommit, err := repoObj.CommitObject(tgtRef.Hash())
	if err != nil {
		return false, err
	}

	// Find merge base (best common ancestor)
	bases, err := srcCommit.MergeBase(tgtCommit)
	if err != nil || len(bases) == 0 {
		// No common ancestor, treat as conflict (unrelated histories)
		return true, nil
	}
	baseCommit := bases[0]

	// Get patches from merge base to source and target
	srcTree, _ := srcCommit.Tree()
	tgtTree, _ := tgtCommit.Tree()
	baseTree, _ := baseCommit.Tree()

	srcPatch, err := baseTree.Patch(srcTree)
	if err != nil {
		return false, err
	}
	tgtPatch, err := baseTree.Patch(tgtTree)
	if err != nil {
		return false, err
	}

	// Collect file paths modified in each branch
	filesInSrc := make(map[string]bool)
	for _, fp := range srcPatch.FilePatches() {
		from, to := fp.Files()
		if from != nil {
			filesInSrc[from.Path()] = true
		}
		if to != nil {
			filesInSrc[to.Path()] = true
		}
	}

	// Check for overlapping modifications (same file changed in both branches)
	for _, fp := range tgtPatch.FilePatches() {
		from, to := fp.Files()
		if from != nil && filesInSrc[from.Path()] {
			return true, nil
		}
		if to != nil && filesInSrc[to.Path()] {
			return true, nil
		}
	}

	return false, nil
}

// ForceMergeMR bypasses quality gate enforcement. Only maintainer+ can invoke.
func (s *MRService) ForceMergeMR(ctx context.Context, repoID, mrID, userID uint, reason string) error {
	var mr model.MergeRequest
	if err := s.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return fmt.Errorf("%w: MR not found", perrors.ErrNotFound)
	}
	if mr.RepositoryID != repoID {
		return fmt.Errorf("%w: security context mismatch", perrors.ErrForbidden)
	}
	var member model.RepositoryMember
	if err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, userID).First(&member).Error; err != nil {
		return fmt.Errorf("%w: not a repository member", perrors.ErrForbidden)
	}
	if !model.Role(member.Role).HasMinRole(model.RoleMaintainer) {
		return fmt.Errorf("%w: only maintainer+ can force merge", perrors.ErrForbidden)
	}
	s.auditAction(ctx, repoID, userID, "force_merge", fmt.Sprintf(
		"Force merged MR #%d (%s -> %s). Reason: %s", mrID, mr.SourceBranch, mr.TargetBranch, reason,
	))
	return s.executeMerge(ctx, &mr, repoID, userID)
}

// CloseMR closes a merge request without merging
func (s *MRService) CloseMR(ctx context.Context, repoID, mrID, userID uint) error {
	var mr model.MergeRequest
	if err := s.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return fmt.Errorf("%w: MR not found", perrors.ErrNotFound)
	}
	if mr.RepositoryID != repoID {
		return fmt.Errorf("%w: security context mismatch", perrors.ErrForbidden)
	}
	if mr.Status != "open" {
		return fmt.Errorf("only open MRs can be closed")
	}
	var member model.RepositoryMember
	if err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, userID).First(&member).Error; err != nil {
		return fmt.Errorf("%w: not a repository member", perrors.ErrForbidden)
	}
	if !model.Role(member.Role).HasMinRole(model.RoleDeveloper) {
		return fmt.Errorf("%w: insufficient permissions", perrors.ErrForbidden)
	}
	s.DB.WithContext(ctx).Model(&mr).Update("status", "closed")
	s.auditAction(ctx, repoID, userID, "close_mr", fmt.Sprintf("Closed MR #%d (%s -> %s)", mrID, mr.SourceBranch, mr.TargetBranch))
	return nil
}

// DeleteMR soft-deletes a merge request
func (s *MRService) DeleteMR(ctx context.Context, repoID, mrID, userID uint) error {
	var mr model.MergeRequest
	if err := s.DB.WithContext(ctx).First(&mr, mrID).Error; err != nil {
		return fmt.Errorf("%w: MR not found", perrors.ErrNotFound)
	}
	if mr.RepositoryID != repoID {
		return fmt.Errorf("%w: security context mismatch", perrors.ErrForbidden)
	}
	var member model.RepositoryMember
	if err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, userID).First(&member).Error; err != nil {
		return fmt.Errorf("%w: not a repository member", perrors.ErrForbidden)
	}
	if !model.Role(member.Role).HasMinRole(model.RoleMaintainer) {
		return fmt.Errorf("%w: only maintainer+ can delete MRs", perrors.ErrForbidden)
	}
	s.DB.WithContext(ctx).Delete(&mr)
	return nil
}

// auditAction records an audit log entry
func (s *MRService) auditAction(ctx context.Context, repoID, userID uint, action, detail string) {
	repository.DB.WithContext(ctx).Create(&model.AuditLog{
		RepositoryID: repoID,
		UserID:       userID,
		Action:       action,
		Detail:       detail,
	})
}
