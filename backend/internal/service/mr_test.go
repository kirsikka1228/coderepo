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

// setupMRMockDB 初始化内部测试桩，直接代理全局 repository.DB
func setupMRMockDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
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
// 🎯 核心业务一：CreateMergeRequest 边界测试
// ============================================================================

func TestMRService_CreateMergeRequest_SameBranchConflict(t *testing.T) {
	_, sqlDB := setupMRMockDB(t)
	defer sqlDB.Close()

	svc := &MRService{}
	badReq := CreateMRReq{
		Title:        "试图自我合并",
		SourceBranch: "main",
		TargetBranch: "main", // 触发同分支拦截
		CreatorID:    1,
	}

	_, err := svc.CreateMergeRequest(context.Background(), 100, badReq)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "源分支与目标分支不能相同") // 对齐最新源码文案
}

// ============================================================================
// 🎯 核心业务二：HandleMergeExecution (新版业务核心引擎) 矩阵测试
// ============================================================================

// 1. 测试：安全预检不匹配 (mr.RepositoryID != repoID)
func TestMRService_HandleMergeExecution_RepoMismatch(t *testing.T) {
	mock, sqlDB := setupMRMockDB(t)
	defer sqlDB.Close()

	svc := &MRService{}

	// 模拟数据库返回一条属于 repository_id = 999 的 MR 单据
	mrRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "status"}).
		AddRow(uint(5), time.Now(), time.Now(), nil, uint(999), "open")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "merge_requests"`)).WillReturnRows(mrRows)

	// 故意传入 repoID = 100 制造冲突
	err := svc.HandleMergeExecution(context.Background(), 100, 5, 42)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "安全预检失败：请求上下文与单据所属仓库不匹配") // 完美对齐源码
}

// 2. 测试：状态机冲突 (Status != "open")
func TestMRService_HandleMergeExecution_StatusConflict(t *testing.T) {
	mock, sqlDB := setupMRMockDB(t)
	defer sqlDB.Close()

	svc := &MRService{}

	// 模拟已合并状态 "merged" 的单据
	mrRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "status"}).
		AddRow(uint(5), time.Now(), time.Now(), nil, uint(100), "merged")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "merge_requests"`)).WillReturnRows(mrRows)

	err := svc.HandleMergeExecution(context.Background(), 100, 5, 42)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "状态机冲突：当前合并请求状态为 'merged'") // 完美对齐源码
}

// 3. 测试：分支保护越权拦截判定 (权重低于规则要求)
func TestMRService_HandleMergeExecution_BranchProtection_Denied(t *testing.T) {
	mock, sqlDB := setupMRMockDB(t)
	defer sqlDB.Close()

	svc := &MRService{}

	// 1. 捞出合法的 open 单据，目标分支为 master
	mrRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "status", "target_branch"}).
		AddRow(uint(5), time.Now(), time.Now(), nil, uint(100), "open", "master")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "merge_requests"`)).WillReturnRows(mrRows)

	// 2. 触发分支保护规则：master 分支合入至少需要 maintainer 权限
	protectionRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "branch_name", "merge_required_role"}).
		AddRow(uint(1), time.Now(), time.Now(), nil, uint(100), "master", "maintainer")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "branch_protections"`)).WillReturnRows(protectionRows)

	// 3. 查询操作者角色：返回普通 "developer" (权重 10 无法跨越 maintainer 20 门槛)
	memberRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "user_id", "role"}).
		AddRow(uint(1), time.Now(), time.Now(), nil, uint(100), uint(42), "developer")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).WillReturnRows(memberRows)

	err := svc.HandleMergeExecution(context.Background(), 100, 5, 42)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "分支保护拦截：目标分支 'master' 已启动安全保护") // 完美对齐源码
}

// ============================================================================
// 🎯 核心业务三：GetMergeRequestDetail 追溯测试
// ============================================================================

func TestMRService_GetMergeRequestDetail_Fallback(t *testing.T) {
	mock, sqlDB := setupMRMockDB(t)
	defer sqlDB.Close()

	svc := &MRService{}

	mrRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "repository_id", "creator_id", "source_branch", "target_branch"}).
		AddRow(uint(5), time.Now(), time.Now(), nil, uint(100), uint(9), "feature", "main")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "merge_requests"`)).WillReturnRows(mrRows)

	userRows := sqlmock.NewRows([]string{"id", "created_at", "updated_at", "deleted_at", "nickname"}).
		AddRow(uint(9), time.Now(), time.Now(), nil, "代码筑路工")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).WillReturnRows(userRows)

	// 模拟 Repository 获取
	repoRows := sqlmock.NewRows([]string{"id", "owner_id", "name"}).AddRow(uint(100), uint(1), "demo-repo")
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).WillReturnRows(repoRows)

	resp, err := svc.GetMergeRequestDetail(context.Background(), 100, 5)

	assert.NoError(t, err)
	assert.Equal(t, "代码筑路工", resp.CreatorNickname)
	assert.Equal(t, "暂无改动差异或无法提取物理变更", resp.DiffPatch) // 物理磁盘路径无真实裸仓库时，完美落入安全降级分支
}
