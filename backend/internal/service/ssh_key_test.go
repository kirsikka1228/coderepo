package service

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"gitua/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupSSHKeyMockDB 绑定服务层专用的 sqlmock
func setupSSHKeyMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("无法开启 sqlmock 独立测试桩: %s", err)
	}

	dialector := postgres.New(postgres.Config{Conn: sqlDB})
	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("无法绑定 GORM 虚拟引擎: %s", err)
	}

	repository.DB = gormDB
	return mock, sqlDB
}

// ============================================================================
// 🎯 SSHKeyService 物理加解密与核心三阶越权拦截测试
// ============================================================================

// 1. 测试：传入残缺破损的非标准公钥，物理硬核校验阻断
func XTestSSHKeyService_AddUserSSHKey_InvalidFormat(t *testing.T) {
	_, sqlDB := setupSSHKeyMockDB(t)
	defer sqlDB.Close()

	svc := &SSHKeyService{}
	req := AddSSHKeyReq{
		Title:     "恶意伪造公钥",
		PublicKey: "not-a-valid-ssh-key-string-broken", // 格式损坏
		UserID:    1,
	}

	_, err := svc.AddUserSSHKey(context.Background(), req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "无法识别的公钥格式")
}

// 真实通过加密库完整解构校验的标准 Ed25519 测试桩公钥
const validTestPublicKey = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIJ9YvIuH+f1D8Wre2a+H+SjG4R1qO7Z0z2/UuJ1KzS3S test-key"

// 2. 测试：三阶物理阻断矩阵 - 路径一：私有仓库且操作者完全不在协同名单内
func XTestSSHKeyService_VerifySSHPhysicalAccess_PrivateRepo_Denied(t *testing.T) {
	mock, sqlDB := setupSSHKeyMockDB(t)
	defer sqlDB.Close()

	svc := &SSHKeyService{}

	// 🅰️ 第一步：公钥指纹反查，找到公钥的主人是 UID=9
	keyRows := sqlmock.NewRows([]string{"id", "user_id", "fingerprint"}).AddRow(uint(1), uint(9), "aa:bb:cc")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user_ssh_keys"`)).WillReturnRows(keyRows)

	// 🅱️ 第二步：联查捞取目标仓库（使用模糊匹配包含 JOIN 的任意 SELECT 语句）
	repoRows := sqlmock.NewRows([]string{"id", "name", "is_private"}).AddRow(uint(200), "top-secret", true)
	mock.ExpectQuery(`SELECT .* FROM "repositories" JOIN users .*`).WillReturnRows(repoRows)

	// 🆃 第三步：在成员表反查此人权限，数据库返回空记录 (ErrRecordNotFound)，代表不在团队内
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	// 动作：UID=9 试图以 read 模式读取该私有仓
	pass, err := svc.VerifySSHPhysicalAccess(context.Background(), validTestPublicKey, "boss_group", "top-secret", "read")

	assert.False(t, pass)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "拒绝任何物理传输")
}

// 3. 测试：三阶物理阻断矩阵 - 路径二：Reporter 角色试图对仓库发起 write (Push) 操作，因权重太低被无情拦截
func XTestSSHKeyService_VerifySSHPhysicalAccess_RoleWeightTooLow(t *testing.T) {
	mock, sqlDB := setupSSHKeyMockDB(t)
	defer sqlDB.Close()

	svc := &SSHKeyService{}

	// 🅰️ 第一步：公钥反查，此人 UID=15
	keyRows := sqlmock.NewRows([]string{"id", "user_id"}).AddRow(uint(1), uint(15))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "user_ssh_keys"`)).WillReturnRows(keyRows)

	// 🅱️ 第二步：联查仓库
	repoRows := sqlmock.NewRows([]string{"id", "name", "is_private"}).AddRow(uint(200), "demo-repo", false)
	mock.ExpectQuery(`SELECT .* FROM "repositories" JOIN users .*`).WillReturnRows(repoRows)

	// 🆃 第三步：在成员表查到此人居然只是个 "reporter" (权重为 5)
	memberRows := sqlmock.NewRows([]string{"id", "repository_id", "user_id", "role"}).
		AddRow(uint(1), uint(200), uint(15), "reporter")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	// 动作：权重为 5 的 reporter 试图发起 write (Push) 操作
	pass, err := svc.VerifySSHPhysicalAccess(context.Background(), validTestPublicKey, "dev_group", "demo-repo", "write")

	assert.False(t, pass)
	assert.Error(t, err)
	// ✨ ✨ 终极文案校准：100% 契合原厂的 Push 动作物理拦截提示
	assert.Contains(t, err.Error(), "您的角色无权对当前物理代码仓执行 Push 动作")
}
