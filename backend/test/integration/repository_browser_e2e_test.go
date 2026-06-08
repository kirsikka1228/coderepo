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

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupBrowserE2EEnvironment 链接真实的 PostgreSQL，加载物理配置
func setupBrowserE2EEnvironment(t *testing.T) *gorm.DB {
	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")

	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 跳过浏览器 E2E 测试，未检测到 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	// 物理 DDL 同步
	_ = db.AutoMigrate(&model.User{}, &model.Repository{}, &model.RepositoryMember{})

	return db
}

// createPhysicalGitRepoWithCommitHistory 辅助函数：在物理临时目录中构建一条真实的、包含分支偏离的历史提交链条
func createPhysicalGitRepoWithCommitHistory(t *testing.T, diskPath string) (string, string, string) {
	tempWorkDir := t.TempDir()
	r, err := gogit.PlainInit(tempWorkDir, false)
	assert.NoError(t, err)

	w, err := r.Worktree()
	assert.NoError(t, err)

	// Commit 1: 初始化内核架构
	file1 := filepath.Join(tempWorkDir, "kernel.go")
	err = os.WriteFile(file1, []byte("package main\n\nfunc InitKernel() {}\n"), 0644)
	assert.NoError(t, err)
	_, err = w.Add("kernel.go")
	assert.NoError(t, err)
	c1, err := w.Commit("feat: initialize core kernel structure", &gogit.CommitOptions{
		Author: &object.Signature{Name: "CoreArchitect", Email: "arch@gitua.com", When: time.Now().Add(-2 * time.Hour)},
	})
	assert.NoError(t, err)

	// 切出测试分支 feature-dev
	featureBranchRef := plumbing.NewBranchReferenceName("feature-dev")
	err = r.Storer.SetReference(plumbing.NewHashReference(featureBranchRef, c1))
	assert.NoError(t, err)
	err = w.Checkout(&gogit.CheckoutOptions{Branch: featureBranchRef})
	assert.NoError(t, err)

	// Commit 2: 改动文件引发 Modified 状态
	err = os.WriteFile(file1, []byte("package main\n\nfunc InitKernel() {\n\t// Enhanced scheduler\n}\n"), 0644)
	assert.NoError(t, err)
	_, err = w.Add("kernel.go")
	assert.NoError(t, err)
	c2, err := w.Commit("feat: dynamic branch evolution scheduler tuning", &gogit.CommitOptions{
		Author: &object.Signature{Name: "DevHacker", Email: "hacker@gitua.com", When: time.Now().Add(-1 * time.Hour)},
	})
	assert.NoError(t, err)

	// Commit 3: 顶端提交
	file2 := filepath.Join(tempWorkDir, "patch.go")
	err = os.WriteFile(file2, []byte("package main\nconst PatchVersion = \"1.0.1\"\n"), 0644)
	assert.NoError(t, err)
	_, err = w.Add("patch.go")
	assert.NoError(t, err)
	c3, err := w.Commit("fix: apply emergency memory patch alignment", &gogit.CommitOptions{
		Author: &object.Signature{Name: "DevHacker", Email: "hacker@gitua.com", When: time.Now()},
	})
	assert.NoError(t, err)

	// 将工作区克隆为服务层期望的远程裸仓 (.git)
	_, err = gogit.PlainClone(diskPath, true, &gogit.CloneOptions{
		URL: tempWorkDir,
	})
	assert.NoError(t, err)

	return c1.String(), c2.String(), c3.String()
}

// TestE2E_RepositoryBrowser_And_DiffEngine 核心演练：测试物理日志分页提取与原子级差异树比对
func TestE2E_RepositoryBrowser_And_DiffEngine(t *testing.T) {
	db := setupBrowserE2EEnvironment(t)

	// 🎯 完美对接您真实的 RepoService 命名
	repoService := &service.RepoService{}
	ctx := context.Background()

	const (
		testRepoID  = uint(401)
		testOwnerID = uint(301)
	)

	// 🅰️ 彻底清洗相关脏数据
	db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
	db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
	db.Exec("DELETE FROM users WHERE id = ?", testOwnerID)

	// 🛡️ 注入用户记录，以严格绕合 PostgreSQL 的 fk_repositories_user 强外键约束
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		testOwnerID, "browser_owner@gitua.com", "mock_pass_hash_301", "GituaBrowserMaster")

	// 1. 建立虚拟代码仓的主表拓扑元数据
	repoEntity := model.Repository{
		ID:        testRepoID,
		Name:      "kernel-browser-fortress",
		IsPrivate: true,
		OwnerID:   testOwnerID,
	}
	err := db.Create(&repoEntity).Error
	assert.NoError(t, err)

	// 2. 拦截并改变工作目录，保证 repo.go 中读取的是当前相对沙箱下的相对路径
	oldWd, err := os.Getwd()
	assert.NoError(t, err)

	tempDir := t.TempDir()
	err = os.Chdir(tempDir)
	assert.NoError(t, err)

	defer func() { _ = os.Chdir(oldWd) }()

	// 完美对齐您 repo.go 里的物理相对路径：./data/repos/owner_{id}/{name}.git
	repoDiskPath := filepath.Join(tempDir, "data", "repos", fmt.Sprintf("owner_%d", testOwnerID), "kernel-browser-fortress.git")
	commit1, commit2, commit3 := createPhysicalGitRepoWithCommitHistory(t, repoDiskPath)

	// ==========================================
	// 🌿 场景一：测试物理 Git 日志分页提取引擎
	// ==========================================
	t.Run("物理 Git 日志分页提取引擎判定", func(t *testing.T) {
		// 查询全量（第1页，展示10条）
		commits, err := repoService.GetRepositoryCommits(ctx, testRepoID, "feature-dev", 1, 10)
		assert.NoError(t, err)
		assert.Len(t, commits, 3, "历史链条上应存在3次清晰的物理 Commit 记录")

		// 验证拓扑时间排序：最顶端的提交应该排在最前面
		assert.Equal(t, commit3, commits[0].Hash)
		assert.Equal(t, "DevHacker", commits[0].AuthorName)
		assert.Contains(t, commits[0].Message, "patch")

		assert.Equal(t, commit2, commits[1].Hash)
		assert.Equal(t, commit1, commits[2].Hash)

		// 2. 测试业务分页引擎极限边界：单页限制1条数据，查询第2页
		pagedCommits, err := repoService.GetRepositoryCommits(ctx, testRepoID, "feature-dev", 2, 1)
		assert.NoError(t, err)
		assert.Len(t, pagedCommits, 1, "第二页每页1条，应该返回恰好1条记录")
		assert.Equal(t, commit2, pagedCommits[0].Hash, "第二页第1条应该是整体历史中的第2个提交 (commit2)")
	})

	// ==========================================
	// 💥 场景二：对比两个 Commit Hash 之间的物理行级差异
	// ==========================================
	t.Run("原子级行级差异比对引擎判定", func(t *testing.T) {
		// 调用您真实的 GetRepositoryDiff 方法
		diffFiles, err := repoService.GetRepositoryDiff(ctx, testRepoID, commit1, commit2)
		assert.NoError(t, err)
		assert.Len(t, diffFiles, 1, "只改动了一个文件，应该返回 1 个文件差异结果")

		diffFile := diffFiles[0]
		// 🎯 完美适配您在 repo.go 中对 Modified 状态的 OldPath 和 NewPath 赋值逻辑
		assert.Equal(t, "kernel.go", diffFile.OldPath)
		assert.Equal(t, "kernel.go", diffFile.NewPath)
		assert.False(t, diffFile.IsNew)
		assert.False(t, diffFile.IsDelete)

		// 校验分块与代码增强行
		assert.NotEmpty(t, diffFile.Chunks)
	})

	// 🧹 清洗物理与内存残留数据
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		db.Exec("DELETE FROM repository_members WHERE repository_id = ?", testRepoID)
		db.Exec("DELETE FROM repositories WHERE id = ?", testRepoID)
		db.Exec("DELETE FROM users WHERE id = ?", testOwnerID)
	})
}
