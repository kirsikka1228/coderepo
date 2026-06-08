package integration_test

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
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

// setupUploadE2EEnvironment 动态加载物理配置文件，连接真实的 PostgreSQL 与 MinIO 沙箱
func setupUploadE2EEnvironment(t *testing.T) *gorm.DB {
	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")

	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 跳过文件上传 E2E 集成测试，未检测到 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	// 确保 DDL 结构完备
	_ = db.AutoMigrate(&model.User{}, &model.FileMetadata{}, &model.RepositoryMember{}, &model.Repository{})

	minioConf := config.GlobalConfig.Minio
	minioEndpoint := "127.0.0.1:9000"
	minioAK := "minio_admin"
	minioSK := "minio_password123"

	if minioConf.Endpoint != "" {
		minioEndpoint = minioConf.Endpoint
		minioAK = minioConf.AccessKey
		minioSK = minioConf.SecretKey
	}

	minioClient, err := minio.New(minioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAK, minioSK, ""),
		Secure: false,
	})
	if err != nil {
		t.Fatalf("🚨 无法连接真实的 MinIO 实例: %v", err)
	}
	repository.MinioClient = minioClient

	if config.GlobalConfig.Minio.BucketName == "" {
		config.GlobalConfig.Minio.BucketName = "gitua-test-bucket"
	}
	ctx := context.Background()
	exists, _ := minioClient.BucketExists(ctx, config.GlobalConfig.Minio.BucketName)
	if !exists {
		_ = minioClient.MakeBucket(ctx, config.GlobalConfig.Minio.BucketName, minio.MakeBucketOptions{})
	}

	return db
}

// TestE2E_FileUploadAndMergeWorkflow 真实组件级全链路分片推片与物理秒传测试
func TestE2E_FileUploadAndMergeWorkflow(t *testing.T) {
	db := setupUploadE2EEnvironment(t)
	fileService := service.FileService{}
	ctx := context.Background()

	const (
		testRepoID = uint(10)
		testUserID = uint(88)
	)

	// 🅰️ 洗净干净数据，解除物理外键链条依赖
	db.Exec("DELETE FROM file_metadata WHERE repository_id = ?", testRepoID)
	db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
	db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
	db.Exec("DELETE FROM users WHERE id = ?", testUserID)

	// 🛡️ 注入用户记录，以严格咬合 PostgreSQL 的 fk_repositories_user 强外键约束
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		testUserID, "uploader@gitua.com", "mock_hash_88", "GituaUploader")

	// 注入基础仓库记录
	db.Exec("INSERT INTO repositories (id, name, is_private, owner_id, created_at, updated_at) VALUES (?, ?, true, ?, NOW(), NOW())",
		testRepoID, "upload-fortress", testUserID)

	// 赋予开发者角色 (满足项目的写权限校验)
	db.Exec("INSERT INTO repository_members (repository_id, user_id, role, created_at, updated_at) VALUES (?, ?, ?, NOW(), NOW())",
		testRepoID, testUserID, "developer")

	// 1. 发起全新的分片初始化申请 (期望触发 Fresh 策略)
	initReq := service.UploadInitReq{
		RepositoryID:  testRepoID,
		BranchName:    "main",
		FilePath:      "/docs/",
		FileName:      "video.mp4",
		FileSize:      20 * 1024 * 1024,
		FileMD5:       "99999999999999999999999999999999",
		CurrentUserID: testUserID,
	}

	initResp, err := fileService.InitializeUpload(ctx, initReq)
	assert.NoError(t, err)
	assert.Equal(t, "fresh", initResp.Strategy, "新文件初始化策略必须是 fresh")
	assert.NotEmpty(t, initResp.UploadID)

	// 2. 模拟真实分片数据块流交互 (MinIO 最小分片 5MB)
	partData := make([]byte, 5*1024*1024)
	part1 := bytes.NewReader(partData)

	err = fileService.UploadChunk(ctx, testUserID, initResp.UploadID, 1, part1, int64(len(partData)))
	assert.NoError(t, err)

	// 3. 将单据状态推进为 uploading，以契合你 CompleteUpload 里的验证逻辑
	db.Model(&model.FileMetadata{}).Where("upload_id = ?", initResp.UploadID).Update("status", "uploading")

	// 4. 触发后端引擎进行分片合并履约
	completeReq := service.UploadCompleteReq{
		UploadID: initResp.UploadID,
	}
	err = fileService.CompleteUpload(ctx, testUserID, completeReq)
	assert.NoError(t, err)

	// 5. 校验数据库持久化状态
	var finalMeta model.FileMetadata
	err = db.Where("upload_id = ?", initResp.UploadID).First(&finalMeta).Error
	assert.NoError(t, err)
	assert.Equal(t, "completed", finalMeta.Status)

	log.Printf("[E2E 诊断] 物理分片合并落库成功，真实引用的 MD5 为: '%s'", finalMeta.FileMD5)

	// 6. 🚀 核心演练：同 MD5 秒传去重判定
	instantReq := initReq
	instantReq.FileName = "video_bak.mp4"
	instantReq.FileMD5 = finalMeta.FileMD5

	instantResp, err := fileService.InitializeUpload(ctx, instantReq)
	assert.NoError(t, err)

	// 🔍 黄金断言：策略必须成功触发为秒传 instant
	assert.Equal(t, "instant", instantResp.Strategy)

	// 🧹 清理沙箱残留
	t.Cleanup(func() {
		if finalMeta.MinioObjectName != "" {
			_ = repository.MinioClient.RemoveObject(ctx, config.GlobalConfig.Minio.BucketName, finalMeta.MinioObjectName, minio.RemoveObjectOptions{})
		}
		db.Exec("DELETE FROM file_metadata WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
		db.Exec("DELETE FROM users WHERE id = ?", testUserID)
	})
}

// TestE2E_FileUpload_HorizontalPrivilegeEscalation 验证横向越权安全隔离边界 (异常拦截流)
func TestE2E_FileUpload_HorizontalPrivilegeEscalation(t *testing.T) {
	db := setupUploadE2EEnvironment(t)
	fileService := &service.FileService{}
	ctx := context.Background()

	const (
		hackerUserID  = uint(88)
		forbiddenRepo = uint(99)
		repoOwnerID   = uint(999)
	)

	// 确保恶意攻击者(88)没有目标隔离仓库(99)的任何成员记录
	db.Exec("DELETE FROM file_metadata WHERE repository_id = ?", forbiddenRepo)
	db.Exec("DELETE FROM repository_members WHERE repository_id = ?", forbiddenRepo)
	db.Exec("DELETE FROM repositories WHERE id = ?", forbiddenRepo)
	db.Exec("DELETE FROM users WHERE id IN (?, ?)", hackerUserID, repoOwnerID)

	// 🛡️ 注入真实用户记录，彻底避免底层物理外键受阻
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		hackerUserID, "hacker@gitua.com", "hacker_pass_88", "GituaHacker")
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		repoOwnerID, "owner999@gitua.com", "owner_pass_999", "ClassifiedOwner")

	// 注入隔离代码仓
	db.Exec("INSERT INTO repositories (id, name, is_private, owner_id, created_at, updated_at) VALUES (?, ?, true, ?, NOW(), NOW())",
		forbiddenRepo, "classified-fortress", repoOwnerID)

	// 构造越权上传请求
	hackerReq := service.UploadInitReq{
		RepositoryID:  forbiddenRepo,
		BranchName:    "main",
		FilePath:      "/secret/",
		FileName:      "hacked.txt",
		FileSize:      1024,
		FileMD5:       "88888888888888888888888888888888",
		CurrentUserID: hackerUserID,
	}

	// 执行调用
	initResp, err := fileService.InitializeUpload(ctx, hackerReq)

	// 🛡️ 严格审查防线：断言越权请求必须抛出无权访问的相关拦截错误
	assert.Error(t, err, "安全红线防御：系统必须无情弹回越权初始化上传请求")
	assert.Nil(t, initResp, "越权状态下响应体必须为 Nil 拒绝泄露恶意 UploadID")

	// 🎯 完美咬合你项目中真实的 CheckRepositoryWriteAccess 拦截错误提示文案
	assert.Contains(t, err.Error(), "没有对该仓库的写入权限", "应准确返回项目既定的越权拦截提示文案")

	t.Cleanup(func() {
		db.Exec("DELETE FROM repositories WHERE id = ?", forbiddenRepo)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", hackerUserID, repoOwnerID)
	})
}
