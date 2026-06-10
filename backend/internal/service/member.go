package service

import (
	"context"
	"errors"
	"fmt"

	perrors "gitua/pkg/errors"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gorm.io/gorm"
)

type MemberService struct {
	DB repository.DBStore
}

func NewMemberService(db repository.DBStore) *MemberService {
	return &MemberService{DB: db}
}


type AddMemberReq struct {
	UserID uint   `json:"user_id" binding:"required"`
	Role   string `json:"role" binding:"required,oneof=maintainer developer reporter"` // 禁止直接邀请推选 Owner
}

type MemberResp struct {
	UserID   uint   `json:"user_id"`
	Nickname string `json:"nickname"`
	Role     string `json:"role"`
}

// AddMember 🤝 核心业务：向仓库协同矩阵添加新成员
func (s *MemberService) AddMember(ctx context.Context, repoID uint, req AddMemberReq) error {
	// 1. 预检：校验被邀请的用户是否真实存在
	var user model.User
	if err := s.DB.WithContext(ctx).First(&user, req.UserID).Error; err != nil {
		return errors.New("目标邀请用户不存在")
	}

	// 2. 预检：校验该用户是否已经是仓库成员
	var existing model.RepositoryMember
	err := s.DB.WithContext(ctx).
		Where("repository_id = ? AND user_id = ?", repoID, req.UserID).
		First(&existing).Error
	if err == nil {
		return errors.New("409 Conflict: 该用户已经是团队成员，请勿重复添加")
	}

	// 3. 写入协同矩阵
	newMember := model.RepositoryMember{
		RepositoryID: repoID,
		UserID:       req.UserID,
		Role:         req.Role,
	}

	if err := s.DB.WithContext(ctx).Create(&newMember).Error; err != nil {
		return errors.New("添加协作成员失败: " + err.Error())
	}

	return nil
}

// ListMembers 📋 核心业务：拉取仓库的协同矩阵人员列表
func (s *MemberService) ListMembers(ctx context.Context, repoID uint) ([]MemberResp, error) {
	var members []model.RepositoryMember

	// 1. 先捞出所有的成员映射关系
	if err := s.DB.WithContext(ctx).
		Where("repository_id = ?", repoID).
		Find(&members).Error; err != nil {
		return nil, errors.New("获取成员列表失败")
	}

	var resp []MemberResp

	// 2. 遍历成员，安全单表捞取对应的用户昵称
	for _, m := range members {
		nickname := "未知用户"
		var u model.User

		// 动态关联：根据成员的 UserID 抓取用户表中的真实 Nickname
		if s.DB.WithContext(ctx).First(&u, m.UserID).Error == nil {
			nickname = u.Nickname
		}

		// ✨ 修复点：纠正 append 语法错乱，严格按标准压入切片
		resp = append(resp, MemberResp{
			UserID:   m.UserID,
			Nickname: nickname,
			Role:     m.Role,
		})
	}

	return resp, nil
}


type UpdateMemberRoleReq struct {
	Role string `json:"role" binding:"required,oneof=reporter developer maintainer"`
}

// RemoveMember removes a member. Prevents removing the last owner or an owner by a non-owner.
func (s *MemberService) RemoveMember(ctx context.Context, repoID, targetUserID, reqUserID uint, reqUserRole model.Role) error {
	var target model.RepositoryMember
	err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, targetUserID).First(&target).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: member not found in repository", perrors.ErrNotFound)
		}
		return err
	}

	if model.Role(target.Role) == model.RoleOwner {
		if reqUserID == targetUserID {
			var ownerCount int64
			s.DB.WithContext(ctx).Model(&model.RepositoryMember{}).
				Where("repository_id = ? AND role = ?", repoID, "owner").Count(&ownerCount)
			if ownerCount <= 1 {
				return fmt.Errorf("%w: cannot remove the last owner", perrors.ErrForbidden)
			}
		}
		if reqUserRole != model.RoleOwner {
			return fmt.Errorf("%w: only owner can remove an owner member", perrors.ErrForbidden)
		}
	}

	if err := s.DB.WithContext(ctx).Delete(&target).Error; err != nil {
		return fmt.Errorf("remove member failed: %w", err)
	}
	return nil
}

// UpdateMemberRole updates a member's role. Prevents self-demotion from owner and unauthorized owner promotion.
func (s *MemberService) UpdateMemberRole(ctx context.Context, repoID, targetUserID uint, req UpdateMemberRoleReq, reqUserID uint, reqUserRole model.Role) error {
	var target model.RepositoryMember
	err := s.DB.WithContext(ctx).Where("repository_id = ? AND user_id = ?", repoID, targetUserID).First(&target).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("%w: member not found in repository", perrors.ErrNotFound)
		}
		return err
	}

	// Prevent self-demotion from owner
	if reqUserID == targetUserID && model.Role(target.Role) == model.RoleOwner && model.Role(req.Role) != model.RoleOwner {
		return fmt.Errorf("%w: cannot demote yourself from owner role", perrors.ErrForbidden)
	}

	// Only owner can assign owner role
	if model.Role(req.Role) == model.RoleOwner && reqUserRole != model.RoleOwner {
		return fmt.Errorf("%w: only owner can assign the owner role", perrors.ErrForbidden)
	}

	target.Role = req.Role
	if err := s.DB.WithContext(ctx).Save(&target).Error; err != nil {
		return fmt.Errorf("update member role failed: %w", err)
	}
	return nil
}
