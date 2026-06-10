package service

import (
	"context"
	"errors"

	"gitua/internal/model"
	"gitua/internal/repository"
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
