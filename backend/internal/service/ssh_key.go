package service

import (
	"context"
	"crypto/md5"
	"errors"
	"fmt"
	"strings"

	"gitua/internal/model"
	"gitua/internal/repository"

	"golang.org/x/crypto/ssh"
)

type SSHKeyService struct {
	DB repository.DBStore
}

func NewSSHKeyService(db repository.DBStore) *SSHKeyService {
	return &SSHKeyService{DB: db}
}


type AddSSHKeyReq struct {
	Title     string `json:"title" binding:"required,min=1,max=100"`
	PublicKey string `json:"public_key" binding:"required"`
	UserID    uint   `json:"-"`
}

// AddUserSSHKey 🚀 物理验证公钥、提取指纹并落库
func (s *SSHKeyService) AddUserSSHKey(ctx context.Context, req AddSSHKeyReq) (*model.UserSSHKey, error) {
	cleanKey := strings.TrimSpace(req.PublicKey)

	// 1. 🛠️ 物理硬核校验：调用加密库尝试将长文本解析为标准物理公钥
	outKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(cleanKey))
	if err != nil {
		return nil, errors.New("400 Bad Request: 无法识别的公钥格式，请确保提供了合法的 OpenSSH 标准公钥")
	}

	// 2. 🧮 特征指纹逆向运算：利用 MD5 摘要算法为公钥生成平台唯一的指纹 ID
	hasher := md5.New()
	hasher.Write(outKey.Marshal())
	fingerprint := fmt.Sprintf("%x", hasher.Sum(nil))

	// 分隔字符串格式化出冒号隔开的指纹：e.g., "aa:bb:cc..."
	var fpParts []string
	for i := 0; i < len(fingerprint); i += 2 {
		fpParts = append(fpParts, fingerprint[i:i+2])
	}
	formattedFingerprint := strings.Join(fpParts, ":")

	// 3. 校验该公钥指纹是否在全平台已被其他多租户用户捷足先登
	var count int64
	s.DB.WithContext(ctx).Model(&model.UserSSHKey{}).
		Where("fingerprint = ?", formattedFingerprint).Count(&count)
	if count > 0 {
		return nil, errors.New("409 Conflict: 该公钥在系统中已存在，请勿重复关联")
	}

	// 4. 持久化数据
	sshKey := model.UserSSHKey{
		UserID:      req.UserID,
		Title:       req.Title,
		KeyType:     outKey.Type(),
		PublicKey:   cleanKey,
		Fingerprint: formattedFingerprint,
	}

	if err := s.DB.WithContext(ctx).Create(&sshKey).Error; err != nil {
		return nil, fmt.Errorf("SSH 公钥关联持久化失败: %v", err)
	}

	return &sshKey, nil
}

// ListUserSSHKeys 获取当前用户绑定的全部 SSH 凭证
func (s *SSHKeyService) ListUserSSHKeys(ctx context.Context, userID uint) ([]model.UserSSHKey, error) {
	var keys []model.UserSSHKey
	err := s.DB.WithContext(ctx).Where("user_id = ?", userID).Find(&keys).Error
	return keys, err
}

// VerifySSHPhysicalAccess 🛡️ 核心物理握手网关：通过公钥反查用户，并深度校验多租户 RBAC 物理读写权
func (s *SSHKeyService) VerifySSHPhysicalAccess(ctx context.Context, rawPublicKey string, ownerName, repoName, opType string) (bool, error) {
	cleanKey := strings.TrimSpace(rawPublicKey)
	outKey, _, _, _, err := ssh.ParseAuthorizedKey([]byte(cleanKey))
	if err != nil {
		return false, errors.New("物理钥匙校验失败：非 OpenSSH 公钥标准")
	}

	// 1. 提取指纹
	hasher := md5.New()
	hasher.Write(outKey.Marshal())
	fingerprint := fmt.Sprintf("%x", hasher.Sum(nil))
	var fpParts []string
	for i := 0; i < len(fingerprint); i += 2 {
		fpParts = append(fpParts, fingerprint[i:i+2])
	}
	targetFingerprint := strings.Join(fpParts, ":")

	// 2. 🔍 逆向反查：通过物理钥匙指纹找到操作者身份
	var sshKey model.UserSSHKey
	if err := s.DB.WithContext(ctx).Where("fingerprint = ?", targetFingerprint).First(&sshKey).Error; err != nil {
		return false, errors.New("认证失败：系统无法识别该公钥的主人")
	}

	// 3. 捞取目标仓库元数据以核查租户空间约束
	var repo model.Repository
	err = s.DB.WithContext(ctx).
		Joins("JOIN users ON users.id = repositories.owner_id").
		Where("users.nickname = ? AND repositories.name = ?", ownerName, repoName).
		First(&repo).Error
	if err != nil {
		return false, errors.New("目标代码仓库不存在或路径发生了拼写错误")
	}

	// 4. ⚖️ 交叉匹配多租户下该仓库的内部团队 RBAC 权限矩阵
	var member model.RepositoryMember
	err = s.DB.WithContext(ctx).
		Where("repository_id = ? AND user_id = ?", repo.ID, sshKey.UserID).
		First(&member).Error
	if err != nil {
		// 如果该仓库是私有的，且此人不在成员名单内，则无情拒绝任何物理拉取
		if repo.IsPrivate {
			return false, errors.New("越权阻断：您不是该私有仓库的协同成员，拒绝任何物理传输")
		}
		// 如果是公开仓库，但此人试图做写操作（push），无权，拦截
		if opType == "write" {
			return false, errors.New("越权阻断：公开仓库允许匿名拉取，但写入（Push）必须受邀成为团队开发成员")
		}
		return true, nil // 允许公开仓库的匿名读（pull/clone）
	}

	// 5. 细粒度操作权限判定
	roleWeightsMap := map[string]int{
		"reporter":   5,
		"developer":  10,
		"maintainer": 20,
		"owner":      30,
	}
	userWeight := roleWeightsMap[member.Role]

	if opType == "write" {
		// 物理写入（git push）最低要求必须是 developer 级别
		if userWeight < 10 {
			return false, errors.New("越权阻断：您的角色无权对当前物理代码仓执行 Push 动作")
		}
	} else {
		// 物理读取（git clone / git pull）最低要求 reporter
		if userWeight < 5 {
			return false, errors.New("越权阻断：您的角色无权读取（Clone）此代码仓")
		}
	}

	return true, nil
}
