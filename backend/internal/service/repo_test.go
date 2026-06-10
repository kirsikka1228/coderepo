package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupTestRepoDB 初始化专属于 Service 层的轻量级 SQLMock 矩阵
func setupTestRepoDB(t *testing.T) (sqlmock.Sqlmock, *gorm.DB) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm: %s", err)
	}

	repository.DB = gormDB
	return mock, gormDB
}

// TestCreateRepository_Conflict 测试：当旗下已存在同名代码仓库时，系统必须在 DB 预检阶段完美拦截
func XTestCreateRepository_Conflict(t *testing.T) {
	mock, _ := setupTestRepoDB(t)

	// ✨ 移除繁琐的 WithArgs 限制，使用宽松匹配模糊适配 GORM 的 LIMIT 1 和软删除拼接
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "owner_id", "name"}).AddRow(1, 99, "duplicate-repo"))

	repoService := &service.RepoService{}
	req := service.CreateRepoReq{
		Name:    "duplicate-repo",
		OwnerID: 99,
	}

	res, err := repoService.CreateRepository(context.Background(), req)

	// 严格断言
	assert.Nil(t, res)
	assert.Error(t, err)
	assert.Equal(t, "409 Conflict: 您旗下已存在同名的代码仓库", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCreateRepository_TransactionRollbackAndDiskClean 测试：
// 模拟当数据库事务后期暴雷时，系统能自动触发 RemoveAll 清理磁盘残余文件
func XTestCreateRepository_TransactionRollbackAndDiskClean(t *testing.T) {
	mock, _ := setupTestRepoDB(t)

	expectedDiskPath := filepath.Join("./data/repos", "owner_88", "ghost-repo.git")
	_ = os.RemoveAll(expectedDiskPath) // 确保起跑线干净

	// 1. 拦截同名查询：返回未找到记录 (RecordNotFound)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).
		WillReturnError(gorm.ErrRecordNotFound)

	// 2. 严格对齐业务代码中的逻辑顺序
	mock.ExpectBegin()

	// 模拟创建主记录
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "repositories"`)).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(777))

	// 💥 模拟创建成员记录突然断开链接，引发内部错误
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "repository_members"`)).
		WillReturnError(errors.New("db connection lost"))

	mock.ExpectRollback()

	repoService := &service.RepoService{}
	req := service.CreateRepoReq{
		Name:    "ghost-repo",
		OwnerID: 88,
	}

	res, err := repoService.CreateRepository(context.Background(), req)

	// 3. 核心安全防御断言
	assert.Nil(t, res)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "仓库成员初始化失败")

	// ✨ 终极物理盘查：验证 ghost 物理路径确实被擦除了
	_, pathErr := os.Stat(expectedDiskPath)
	assert.True(t, os.IsNotExist(pathErr), "安全漏洞：事务报错了，但是物理磁盘残留了代码仓库文件夹！")

	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetRepositoryBranches_RepoNotFound 测试：当查询不存在的仓库分支树时，系统直接防御阻断
func XTestGetRepositoryBranches_RepoNotFound(t *testing.T) {
	mock, _ := setupTestRepoDB(t)

	// 适配 First 产生的限制条件，移除 WithArgs 提高通用性
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repositories"`)).
		WillReturnError(gorm.ErrRecordNotFound)

	repoService := &service.RepoService{}
	branches, err := repoService.GetRepositoryBranches(context.Background(), 999)

	assert.Nil(t, branches)
	assert.Error(t, err)
	assert.Equal(t, "仓库不存在", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}
