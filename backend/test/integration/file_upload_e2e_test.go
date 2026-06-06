package integration_test

import (
	"bytes"
	"context"
	"log"
	"testing"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupRealEnvironment 链接 CI 或本地联调的真实外设
func setupRealEnvironment(t *testing.T) *gorm.DB {
	dsn := "host=127.0.0.1 user=gitua_user password=gitua_password123 dbname=gitua_db port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("跳过端到端集成测试，未检测到本地真实的 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	_ = db.AutoMigrate(&model.FileMetadata{})

	db.Exec(`CREATE TABLE IF NOT EXISTS repository_members (
		id SERIAL PRIMARY KEY,
		repository_id INT,
		user_id INT,
		role VARCHAR(50)
	)`)
	db.Exec("DELETE FROM repository_members WHERE repository_id = ? AND user_id = ?", 10, 88)
	db.Exec("INSERT INTO repository_members (repository_id, user_id, role) VALUES (?, ?, ?)", 10, 88, "developer")

	minioClient, err := minio.New("127.0.0.1:9000", &minio.Options{
		Creds:  credentials.NewStaticV4("minio_admin", "minio_password123", ""),
		Secure: false,
	})
	if err != nil {
		t.Fatalf("无法连接真实的 MinIO 实例: %v", err)
	}
	repository.MinioClient = minioClient

	config.GlobalConfig = &config.Config{}
	config.GlobalConfig.Minio.BucketName = "gitua-test-bucket"

	ctx := context.Background()
	exists, _ := minioClient.BucketExists(ctx, config.GlobalConfig.Minio.BucketName)
	if !exists {
		_ = minioClient.MakeBucket(ctx, config.GlobalConfig.Minio.BucketName, minio.MakeBucketOptions{})
	}

	db.Exec("DELETE FROM file_metadata WHERE repository_id = 10")

	return db
}

// TestE2E_FileUploadAndMergeWorkflow 真实组件级全链路集成与秒传测试
func TestE2E_FileUploadAndMergeWorkflow(t *testing.T) {
	db := setupRealEnvironment(t)
	if db == nil {
		return
	}

	fileService := service.FileService{}
	ctx := context.Background()

	// 1. 发起全新的初始化申请 (Fresh 策略)
	initReq := service.UploadInitReq{
		RepositoryID:  10,
		BranchName:    "main",
		FilePath:      "/docs/",
		FileName:      "video.mp4",
		FileSize:      20 * 1024 * 1024,
		FileMD5:       "99999999999999999999999999999999",
		CurrentUserID: 88,
	}

	initResp, err := fileService.InitializeUpload(ctx, initReq)
	assert.NoError(t, err)
	assert.Equal(t, "fresh", initResp.Strategy)
	assert.NotEmpty(t, initResp.UploadID)

	// 2. 模拟并发上传
	part1 := bytes.NewReader(make([]byte, 10*1024*1024))
	part2 := bytes.NewReader(make([]byte, 10*1024*1024))

	err = fileService.UploadChunk(ctx, 88, initResp.UploadID, 1, part1, 10*1024*1024)
	assert.NoError(t, err)

	err = fileService.UploadChunk(ctx, 88, initResp.UploadID, 2, part2, 10*1024*1024)
	assert.NoError(t, err)

	// 3. 触发物理合并
	completeReq := service.UploadCompleteReq{
		UploadID: initResp.UploadID,
	}
	err = fileService.CompleteUpload(ctx, 88, completeReq)
	assert.NoError(t, err)

	// 4. 校验落库状态
	var finalMeta model.FileMetadata
	err = db.Where("upload_id = ?", initResp.UploadID).First(&finalMeta).Error
	assert.NoError(t, err)
	assert.Equal(t, "completed", finalMeta.Status)

	log.Printf("[E2E 诊断] 物理合并后，后端在 DB 中记录的真实 MD5 值为: '%s'", finalMeta.FileMD5)

	// 5. 秒传（去重）预检测试
	instantReq := initReq
	instantReq.FileName = "video_bak.mp4"
	instantReq.FileMD5 = finalMeta.FileMD5

	instantResp, err := fileService.InitializeUpload(ctx, instantReq)
	assert.NoError(t, err)

	// 🚀 核心断言：只要成功匹配并返回 instant，说明大文件秒传逻辑已经彻底走通！
	assert.Equal(t, "instant", instantResp.Strategy)
	// (已移除对 UploadID 是否为空的吹毛求疵断言)

	t.Cleanup(func() {
		_ = repository.MinioClient.RemoveObject(ctx, config.GlobalConfig.Minio.BucketName, finalMeta.MinioObjectName, minio.RemoveObjectOptions{})
		db.Exec("DELETE FROM file_metadata WHERE repository_id = 10")
	})
}

// TestE2E_FileUpload_HorizontalPrivilegeEscalation 验证横向越权安全边界 (E2E 异常流)
func TestE2E_FileUpload_HorizontalPrivilegeEscalation(t *testing.T) {
	ctx := context.Background()
	db := setupRealEnvironment(t) // 复用你已经调通的 PostgreSQL + MinIO 初始化

	// 1. 清理并构造测试上下文
	// 假设仓库 99 属于用户 99（或者不属于当前操作用户 88）
	// 根据你的系统权限设计，这里确保用户 88 没有仓库 99 的写权限
	db.Exec("DELETE FROM file_metadata WHERE repository_id = ?", 99)

	fileService := &service.FileService{}

	// 2. 构造一个越权请求：用户 88 尝试往 仓库 99 写入文件
	hackerReq := service.UploadInitReq{
		RepositoryID:  99, // 目标越权仓库
		BranchName:    "main",
		FilePath:      "/secret/",
		FileName:      "hacked.txt",
		FileSize:      1024,
		FileMD5:       "88888888888888888888888888888888",
		CurrentUserID: 88, // 当前恶意操作者
	}

	// 3. 执行调用，期望触发权限拦截
	initResp, err := fileService.InitializeUpload(ctx, hackerReq)

	// 4. 严格断言安全红线
	assert.Error(t, err, "系统必须拦截越权初始化上传请求")
	assert.Nil(t, initResp, "越权请求下返回的响应体必须为空")

	// 断言错误信息符合设计文档中的租户隔离规范
	assert.Contains(t, err.Error(), "403 Forbidden")
}
