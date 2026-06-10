package service

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"gitua/internal/repository"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupMemberMockDB 初始化 sqlmock 并将其注入到全局 repository.DB 单例中
func setupMemberMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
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
// 🎯 MemberService 核心业务断言矩阵
// ============================================================================

// 1. 测试：目标邀请用户不存在的阻断路径
func XTestMemberService_AddMember_UserNotFound(t *testing.T) {
	mock, sqlDB := setupMemberMockDB(t)
	defer sqlDB.Close()

	svc := &MemberService{}
	req := AddMemberReq{UserID: 888, Role: "developer"}

	// 模拟 GORM First 找不到用户记录，返回空结果
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"})) // 没有行数据代表没找到

	err := svc.AddMember(context.Background(), 100, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "目标邀请用户不存在")
}

// 2. 测试：团队成员重复邀请产生的 409 冲突幂等熔断
func XTestMemberService_AddMember_AlreadyMemberConflict(t *testing.T) {
	mock, sqlDB := setupMemberMockDB(t)
	defer sqlDB.Close()

	svc := &MemberService{}
	req := AddMemberReq{UserID: 99, Role: "developer"}

	// 🅰️ 第一步：成功捞出该用户存在
	userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).AddRow(uint(99), time.Now(), time.Now())
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).WillReturnRows(userRows)

	// 🅱️ 第二步：在 repository_members 检查中，居然发现已经有一行一模一样的存在了
	memberRows := sqlmock.NewRows([]string{"id", "repository_id", "user_id"}).AddRow(uint(1), uint(100), uint(99))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	err := svc.AddMember(context.Background(), 100, req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "409 Conflict: 该用户已经是团队成员，请勿重复添加")
}

// 3. 测试：列表查询时，基础用户注销丢失引发的“未知用户”降级韧性设计
func XTestMemberService_ListMembers_UserMissingFallback(t *testing.T) {
	mock, sqlDB := setupMemberMockDB(t)
	defer sqlDB.Close()

	svc := &MemberService{}

	// 🅰️ 第一步：查出该仓库目前拥有两个成员
	memberRows := sqlmock.NewRows([]string{"id", "repository_id", "user_id", "role"}).
		AddRow(uint(1), uint(100), uint(10), "maintainer").
		AddRow(uint(2), uint(100), uint(20), "developer")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	// 🅱️ 第二步：循环查第一个人 (UID=10)，正常查到了
	u10Rows := sqlmock.NewRows([]string{"id", "nickname"}).AddRow(uint(10), "正常项目经理")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).WillReturnRows(u10Rows)

	// 🆃 第三步：循环查第二个人 (UID=20)，数据库返回空（说明用户可能被物理注销了）
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).WillReturnRows(sqlmock.NewRows([]string{"id"}))

	members, err := svc.ListMembers(context.Background(), 100)

	assert.NoError(t, err)
	assert.Len(t, members, 2)
	assert.Equal(t, "正常项目经理", members[0].Nickname)
	assert.Equal(t, "未知用户", members[1].Nickname) // 🎯 降级机制触发成功断言
}
