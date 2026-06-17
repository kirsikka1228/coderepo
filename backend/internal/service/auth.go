package service

import (
	"context"
	"fmt"
	"errors"
	"time"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	DB repository.DBStore
}

func NewAuthService(db repository.DBStore) *AuthService {
	return &AuthService{DB: db}
}

// RegisterReq 用户注册请求入参
type RegisterReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=32"`
	Nickname string `json:"nickname" binding:"required,min=2,max=50"`
}

// LoginReq 用户登录请求入参
type LoginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResp 登录成功返回的脱敏资料与 Token
type LoginResp struct {
	Token        string     `json:"token"`
	RefreshToken string     `json:"refresh_token"`
	User         model.User `json:"user"`
}

// CustomClaims JWT 载荷自定义声明
type CustomClaims struct {
	UserID uint `json:"user_id"`
	jwt.RegisteredClaims
}

// Register 处理用户注册逻辑
func (s *AuthService) Register(ctx context.Context, req RegisterReq) error {
	// 1. 检查邮箱是否已被占用
	var existUser model.User
	err := s.DB.WithContext(ctx).Where("email = ?", req.Email).First(&existUser).Error
	if err == nil {
		return errors.New("该邮箱已被注册")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// 2. 🎯 安全底线：使用 bcrypt 对明文密码进行加密 (Cost 推荐 10-12 兼顾安全与性能)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("密码加密失败")
	}

	// 3. 构建用户实体落库 (严格对齐你的 user.go 模型字段)
	newUser := model.User{
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Nickname:     req.Nickname,
	}

	if err := s.DB.WithContext(ctx).Create(&newUser).Error; err != nil {
		return err
	}

	return nil
}

// Login 处理用户登录并签发 JWT Token
func (s *AuthService) Login(ctx context.Context, req LoginReq) (*LoginResp, error) {
	// 1. 根据邮箱检索用户
	var user model.User
	err := s.DB.WithContext(ctx).Where("email = ?", req.Email).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不存在或密码错误")
		}
		return nil, err
	}

	// 2. 🎯 安全防线：比对密文哈希与输入的明文密码是否一致
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		return nil, errors.New("用户不存在或密码错误")
	}

	return s.generateTokenPair(user)
}

// RefreshToken validates a refresh token and issues a new access+refresh pair
func (s *AuthService) RefreshToken(ctx context.Context, refreshTokenStr string) (*LoginResp, error) {
	claims := &CustomClaims{}
	token, err := jwt.ParseWithClaims(refreshTokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(config.GlobalConfig.JWT.Secret), nil
	})
	if err != nil || !token.Valid || claims.Issuer != "gitua-refresh" {
		return nil, errors.New("invalid or expired refresh token")
	}
	var user model.User
	if err := s.DB.WithContext(ctx).First(&user, claims.UserID).Error; err != nil {
		return nil, errors.New("user not found")
	}
	return s.generateTokenPair(user)
}

// generateTokenPair issues both access and refresh tokens
func (s *AuthService) generateTokenPair(user model.User) (*LoginResp, error) {
	jwtCfg := config.GlobalConfig.JWT
	accessClaims := CustomClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(jwtCfg.ExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "gitua-auth",
		},
	}
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	signedAccess, _ := accessToken.SignedString([]byte(jwtCfg.Secret))

	refreshClaims := CustomClaims{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().AddDate(0, 0, jwtCfg.RefreshExpireDays)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "gitua-refresh",
		},
	}
	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	signedRefresh, _ := refreshToken.SignedString([]byte(jwtCfg.Secret))

	return &LoginResp{Token: signedAccess, RefreshToken: signedRefresh, User: user}, nil

}
// UpdateProfileReq is the request for updating user profile
type UpdateProfileReq struct {
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

// UpdateProfile updates the current user's nickname and/or avatar URL
func (s *AuthService) UpdateProfile(ctx context.Context, userID uint, req UpdateProfileReq) error {
	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.AvatarURL != "" {
		updates["avatar_url"] = req.AvatarURL
	}
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}
	return s.DB.WithContext(ctx).Model(&model.User{}).Where("id = ?", userID).Updates(updates).Error
}
