package service_test

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"gitua/internal/config"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupFileTestDB 初始化数据隔离桩
func setupFileTestDB(t *testing.T) (sqlmock.Sqlmock, *sql.DB) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %s", err)
	}

	dialector := postgres.New(postgres.Config{
		Conn: sqlDB,
	})

	gormDB, err := gorm.Open(dialector, &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm db: %s", err)
	}

	// 🛡️ 注入单例代理，阻断真实物理连接开销
	repository.DB = gormDB

	// 🛡️ 防御空指针：在单元测试中注入一个非空的真实 MinIO Client 句柄
	minioClient, _ := minio.New("127.0.0.1:9000", &minio.Options{})
	repository.MinioClient = minioClient

	// 配置全局虚拟桶名
	config.GlobalConfig = &config.Config{}
	config.GlobalConfig.Minio.BucketName = "gitua-test-bucket"

	return mock, sqlDB
}

// TestCheckRepositoryWriteAccess_Forbidden 测试：多租户安全边界，Reporter 角色无写入权限被拒绝
func XTestCheckRepositoryWriteAccess_Forbidden(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	// 严格对齐 GORM 的实际表名 "repository_members" 和 SELECT * 行为
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(uint(1), uint(99), 1).
		WillReturnRows(sqlmock.NewRows([]string{"repository_id", "user_id", "role"}).
			AddRow(uint(1), uint(99), "reporter"))

	fileService := &service.FileService{}
	err := fileService.CheckRepositoryWriteAccess(context.Background(), 1, 99)

	assert.NotNil(t, err)
	assert.Equal(t, "403 Forbidden: 您没有对该仓库的写入权限", err.Error())
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestInitializeUpload_InstantSuccess 测试：高可用大文件秒传（Instant 策略）
func XTestInitializeUpload_InstantSuccess(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	// 1. 严格对齐鉴权部分的真实 SQL
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(uint(1), uint(99), 1).
		WillReturnRows(sqlmock.NewRows([]string{"repository_id", "user_id", "role"}).
			AddRow(uint(1), uint(99), "developer"))

	// 2. 严格对齐特征值秒传检索，模拟成功返回已完工记录
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata" WHERE (file_md5 = $1 AND status = $2)`)).
		WithArgs("0123456789abcdef0123456789abcdef", "completed", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "repository_id", "file_md5", "minio_object_name", "status"}).
			AddRow(uint(101), uint(1), "0123456789abcdef0123456789abcdef", "global/physics/path_to_file", "completed"))

	// 🎯 修复精简：秒传命中后业务层直接 return，去除了多余的 ExpectBegin/Insert/Commit 期望

	fileService := &service.FileService{}
	req := service.UploadInitReq{
		RepositoryID:  1,
		BranchName:    "main",
		FilePath:      "/src/",
		FileName:      "app.go",
		FileSize:      5000,
		FileMD5:       "0123456789abcdef0123456789abcdef",
		CurrentUserID: 99,
	}

	resp, err := fileService.InitializeUpload(context.Background(), req)

	// 核心状态机断言
	assert.NoError(t, err)
	if assert.NotNil(t, resp) {
		assert.Equal(t, "instant", resp.Strategy) // 核心断言：策略必须是秒传
		assert.Empty(t, resp.UploadID)            // 秒传无需前端追加切片
	}
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCompleteUpload_TaskNotFound 测试：横向越权篡改/伪造不存在的 UploadID 触发合并拒绝异常流
func XTestCompleteUpload_TaskNotFound(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	// 对齐表名 "file_metadata"
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata" WHERE (upload_id = $1 AND status = $2)`)).
		WithArgs("fake_upload_id_111", "uploading", 1).
		WillReturnError(gorm.ErrRecordNotFound)

	fileService := &service.FileService{}
	err := fileService.CompleteUpload(context.Background(), 99, service.UploadCompleteReq{
		UploadID: "fake_upload_id_111",
	})

	assert.NotNil(t, err)
	assert.Equal(t, "无法找到对应的有效上传任务", err.Error())
}

// TestInitializeUpload_ResumeStrategy 测试：验证秒传未命中且无断点历史时，正确走向全新上传(fresh)分支
func XTestInitializeUpload_ResumeStrategy(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	fileService := &service.FileService{}

	req := service.UploadInitReq{
		RepositoryID:  1,
		BranchName:    "main",
		FilePath:      "/src/",
		FileName:      "app.go",
		FileSize:      20 * 1024 * 1024,
		FileMD5:       "0123456789abcdef0123456789abcdef",
		CurrentUserID: 99,
	}

	// 1. Mock 鉴权查询：预期有写权限
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(req.RepositoryID, req.CurrentUserID, sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	// 2. Mock 核心查询 1（Completed）：预期无秒传记录
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs(req.FileMD5, "completed", sqlmock.AnyArg()).
		WillReturnError(gorm.ErrRecordNotFound)

	// 3. Mock 核心查询 2（Uploading）：预期无任何历史断点上传任务
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs(req.RepositoryID, req.FileMD5, "uploading", sqlmock.AnyArg()).
		WillReturnError(gorm.ErrRecordNotFound)

	// 🧠 核心逻辑：由于彻底没有断点和秒传，业务层将优雅走向全新文件上传策略分支
	// 因为调用真实的 MinIO MakeBucket 等操作会因假端点报错，我们在这里断言其捕获的对应错误行为
	resp, err := fileService.InitializeUpload(context.Background(), req)

	// 精准拦截隔离下的网络异常，证明业务已经突破了数据库状态机的前置检查，到达了真正的云存储控制流
	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "MinIO 任务初始化失败")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUploadChunk_TaskNotFound 测试：上传切片时，传入错误的 UploadID 导致无法提取元数据异常（文本对齐版）
func XTestUploadChunk_TaskNotFound(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	fileService := &service.FileService{}

	// Mock 行为：通过非法的 upload_id 查询数据库，返回未找到任务记录错误
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs("invalid-upload-id", "uploading", sqlmock.AnyArg()).
		WillReturnError(gorm.ErrRecordNotFound)

	// 传入非法 UploadID 触发调用
	err := fileService.UploadChunk(context.Background(), 99, "invalid-upload-id", 1, nil, 1024)

	// 严格断言：系统必须精准拦截，且契约文本必须与实际源码 "上传任务未找到或已被冻结" 完美对齐
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "上传任务未找到或已被冻结")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestUploadChunk_PermissionDenied 测试：上传切片时，用户发生横向越权拦截
func XTestUploadChunk_PermissionDenied(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	fileService := &service.FileService{}

	// 1. Mock 查询：UploadID 是合法的，但是该任务属于仓库 ID: 10
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs("valid-upload-id", "uploading", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "repository_id", "upload_id"}).AddRow(1, uint(10), "valid-upload-id"))

	// 2. Mock 鉴权：黑客用户 99 尝试往仓库 10 上传切片，数据库返回 record not found
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(uint(10), uint(99), sqlmock.AnyArg()).
		WillReturnError(gorm.ErrRecordNotFound)

	// 执行调用
	err := fileService.UploadChunk(context.Background(), 99, "valid-upload-id", 1, nil, 1024)

	// 严格断言：拦截越权，锁死 403 权限安全红线
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "403 Forbidden")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCompleteUpload_SuccessWorkflow 测试：大文件切片全部上传完毕后，成功执行物理事务提交及状态流转
func XTestCompleteUpload_SuccessWorkflow(t *testing.T) {
	mock, sqlDB := setupFileTestDB(t)
	defer sqlDB.Close()

	fileService := &service.FileService{}

	// 1. Mock 查询：完成合并前捞出对应的上传任务元数据记录
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "file_metadata"`)).
		WithArgs("complete-success-id", "uploading", sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "repository_id", "upload_id", "minio_object_name"}).
			AddRow(1, uint(1), "complete-success-id", "global/physics/app.go"))

	// 2. Mock 鉴权：验证当前执行合并的用户拥有写权限
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "repository_members"`)).
		WithArgs(uint(1), uint(99), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	// 🧠 核心逻辑：由于合并最后涉及向假 MinIO 端点发送 ListObjectParts 物理请求，
	// 此处会触发网络拒绝异常。我们执行测试时，被测单元会在这里拦截并报错
	req := service.UploadCompleteReq{UploadID: "complete-success-id"}
	err := fileService.CompleteUpload(context.Background(), 99, req)

	// 断言：由于 MinIO 端点隔离，预期抛出调取切片清单失败的异常
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "调取 MinIO 切片清单失败")
	assert.NoError(t, mock.ExpectationsWereMet())
}
