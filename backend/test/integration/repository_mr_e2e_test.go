package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/gin-gonic/gin"
	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupMRE2EEnvironment 链接真实的 PostgreSQL 沙箱，加载物理配置
func setupMRE2EEnvironment(t *testing.T) *gorm.DB {
	gin.SetMode(gin.TestMode)
	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")

	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 跳过 MR E2E 集成测试，未检测到真实的 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	// 物理 DDL 同步
	_ = db.AutoMigrate(&model.User{}, &model.Repository{}, &model.RepositoryMember{}, &model.MergeRequest{}, &model.BranchProtection{})

	return db
}

// createPhysicalGitRepoWithBranches 物理沙箱辅助函数：构建包含 main 和 feature 分支差异的真实裸仓
func createPhysicalGitRepoWithBranches(t *testing.T, diskPath string) {
	tempWorkDir := t.TempDir()
	r, err := gogit.PlainInit(tempWorkDir, false)
	assert.NoError(t, err)

	w, err := r.Worktree()
	assert.NoError(t, err)

	file1 := filepath.Join(tempWorkDir, "README.md")
	err = os.WriteFile(file1, []byte("# Gitua Kernel\nInitial Core content."), 0644)
	assert.NoError(t, err)

	_, err = w.Add("README.md")
	assert.NoError(t, err)

	_, err = w.Commit("docs: init readme", &gogit.CommitOptions{
		Author: &object.Signature{Name: "E2E", Email: "e2e@gitua.com", When: time.Now()},
	})
	assert.NoError(t, err)

	headRef, err := r.Head()
	assert.NoError(t, err)

	featureBranchRef := plumbing.NewBranchReferenceName("feature-x")
	err = r.Storer.SetReference(plumbing.NewHashReference(featureBranchRef, headRef.Hash()))
	assert.NoError(t, err)

	err = w.Checkout(&gogit.CheckoutOptions{Branch: featureBranchRef})
	assert.NoError(t, err)

	err = os.WriteFile(file1, []byte("# Gitua Kernel\nInitial Core content.\n✨ New feature patch line added!"), 0644)
	assert.NoError(t, err)

	_, err = w.Add("README.md")
	assert.NoError(t, err)

	_, err = w.Commit("feat: support dynamic diff extension", &gogit.CommitOptions{
		Author: &object.Signature{Name: "E2E", Email: "e2e@gitua.com", When: time.Now()},
	})
	assert.NoError(t, err)

	_, err = gogit.PlainClone(diskPath, true, &gogit.CloneOptions{
		URL: tempWorkDir,
	})
	assert.NoError(t, err)
}

// TestE2E_MR_BranchProtection_And_Diff_Status 敏感分支保护盾牌与 403 协作角色校验自动化安全演练
func TestE2E_MR_BranchProtection_And_Diff_Status(t *testing.T) {
	db := setupMRE2EEnvironment(t)
	mrService := &service.MRService{}
	ctx := context.Background()

	const (
		testUserID  = uint(601)
		testRepoID  = uint(501)
		repoOwnerID = uint(999)
		targetMRID  = uint(801)
	)

	// 🅰️ 彻底清洗相关脏数据
	db.Exec("DELETE FROM branch_protections WHERE repository_id = ?", testRepoID)
	db.Exec("DELETE FROM merge_requests WHERE repository_id = ?", testRepoID)
	db.Exec("DELETE FROM repository_members WHERE repository_id = ? OR user_id = ?", testRepoID, testUserID)
	db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
	db.Exec("DELETE FROM users WHERE id IN (?, ?)", testUserID, repoOwnerID)

	// 🛡️ 注入满足物理 NOT NULL 约束的测试用户
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		testUserID, "developer@gitua.com", "mock_pass_hash_601", "GituaHacker")
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		repoOwnerID, "boss_owner@gitua.com", "mock_pass_hash_999", "GituaBigBoss")

	// 2. 建立代码仓记录
	repoEntity := model.Repository{
		ID:        testRepoID,
		Name:      "mr-shield-fortress",
		IsPrivate: true,
		OwnerID:   repoOwnerID,
	}
	err := db.Create(&repoEntity).Error
	assert.NoError(t, err)

	// 🛡️ 核心劫持：改变工作目录到隔离沙箱，确保业务层读取相对于执行环境的 "./data/repos"
	oldWd, err := os.Getwd()
	assert.NoError(t, err)

	tempDir := t.TempDir()
	err = os.Chdir(tempDir)
	assert.NoError(t, err)

	defer func() { _ = os.Chdir(oldWd) }()

	// 根据 mr.go 里的真实相对路径拼接：./data/repos/owner_999/mr-shield-fortress.git
	repoDiskPath := filepath.Join(tempDir, "data", "repos", "owner_999", "mr-shield-fortress.git")
	createPhysicalGitRepoWithBranches(t, repoDiskPath)

	// 1. 先赋予该测试用户在仓库内的低级别角色：developer
	memberEntity := model.RepositoryMember{
		RepositoryID: testRepoID,
		UserID:       testUserID,
		Role:         "developer",
	}
	db.Create(&memberEntity)

	// 2. 配置分支保护规则：将目标主干分支 main 设为必须由 maintainer 才能合并
	protectionReq := service.SetProtectionReq{
		BranchName:        "main",
		MergeRequiredRole: "maintainer",
	}
	err = mrService.UpsertBranchProtection(ctx, testRepoID, protectionReq)
	assert.NoError(t, err)

	// 3. 挂起一条由该用户发起的代码合并请求 (main <- feature-x)
	mrEntity := model.MergeRequest{
		ID:           targetMRID,
		RepositoryID: testRepoID,
		Title:        "feat: 紧急推入未经审计的后门特性",
		Description:  "试图利用低权限级别合并漏洞穿透主干",
		SourceBranch: "feature-x",
		TargetBranch: "main",
		Status:       "open",
		CreatorID:    testUserID,
	}
	db.Create(&mrEntity)

	t.Run("物理 Git 树元数据健康预检", func(t *testing.T) {
		repoObj, err := gogit.PlainOpen(filepath.Join(".", "data", "repos", "owner_999", "mr-shield-fortress.git"))
		assert.NoError(t, err)

		srcRef, err := repoObj.Reference(plumbing.NewBranchReferenceName("feature-x"), true)
		assert.NoError(t, err)
		assert.NotNil(t, srcRef)
	})

	t.Run("低权限开发者直接合并触发高压拦截", func(t *testing.T) {
		// 调用真实业务层的核心处理引擎 HandleMergeExecution
		err := mrService.HandleMergeExecution(ctx, testRepoID, targetMRID, testUserID)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "分支保护拦截")
	})

	t.Run("正向角色提权并通过敏感分支合并盾牌", func(t *testing.T) {
		// 动态提权为 maintainer
		db.Model(&model.RepositoryMember{}).
			Where("repository_id = ? AND user_id = ?", testRepoID, testUserID).
			Update("role", "maintainer")

		// 再次触发真实业务层核心处理引擎
		err := mrService.HandleMergeExecution(ctx, testRepoID, targetMRID, testUserID)
		assert.NoError(t, err)

		// 断言状态机变迁：合并请求状态成功变更为 merged
		var updatedMR model.MergeRequest
		db.First(&updatedMR, targetMRID)
		assert.Equal(t, "merged", updatedMR.Status)
	})

	// 🧹 清洗残留数据
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		db.Exec("DELETE FROM branch_protections WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM merge_requests WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", testUserID, repoOwnerID)
	})
}
