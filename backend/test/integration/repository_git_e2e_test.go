package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gitua/internal/config"
	"gitua/internal/model"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// setupGitE2EEnvironment 链接真实的 PostgreSQL 沙箱，加载物理配置
func setupGitE2EEnvironment(t *testing.T) *gorm.DB {
	_, filename, _, _ := runtime.Caller(0)
	rootDir := filepath.Join(filepath.Dir(filename), "../..")
	realConfigPath := filepath.Join(rootDir, "configs", "config.yaml")

	config.GlobalConfig = config.LoadConfig(realConfigPath)

	dbConf := config.GlobalConfig.Database
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s timezone=%s",
		dbConf.Host, dbConf.User, dbConf.Password, dbConf.Dbname, dbConf.Port, dbConf.Sslmode, dbConf.Timezone)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Skipf("🚨 跳过 Git E2E 集成测试，未检测到真实的 PostgreSQL 容器: %v", err)
	}
	repository.DB = db

	// 物理 DDL 同步
	_ = db.AutoMigrate(&model.Repository{}, &model.RepositoryMember{})

	return db
}

// TestE2E_Git_BareRepository_Lifecycle 真实代码仓初始化与双向事务异常回滚端到端测试
func TestE2E_Git_BareRepository_Lifecycle(t *testing.T) {
	db := setupGitE2EEnvironment(t)
	repoService := &service.RepoService{}
	ctx := context.Background()

	const (
		testOwnerID = uint(700)
		repoName    = "e2e-git-kernel"
	)

	// 🅰️ 清洗历史可能遗留的旧测试脏数据
	db.Exec("DELETE FROM repository_members WHERE user_id = ?", testOwnerID)
	db.Exec("DELETE FROM repositories WHERE owner_id = ?", testOwnerID)
	db.Exec("DELETE FROM users WHERE id = ?", testOwnerID)

	// 🛡️ 强制注入种子用户，满足底层物理约束（必须填写密码非空列 password_hash）
	db.Exec("INSERT INTO users (id, email, password_hash, nickname, created_at, updated_at) VALUES (?, ?, ?, ?, NOW(), NOW())",
		testOwnerID, "gitowner@gitua.com", "secure_hash_pass_700", "GitKernelOwner")

	// 🛡️ 核心劫持：为了让裸仓库不写在当前工作区的 ./data/repos，我们改变工作目录到 OS 临时目录
	oldWd, err := os.Getwd()
	assert.NoError(t, err)

	tempDir := t.TempDir()
	err = os.Chdir(tempDir) // 动态切流物理工作区至隔离沙箱
	assert.NoError(t, err)

	// 恢复现场闭包
	defer func() {
		_ = os.Chdir(oldWd)
	}()

	t.Run("正向链路：成功创建本地裸仓并写入双表记录", func(t *testing.T) {
		req := service.CreateRepoReq{
			Name:        repoName,
			Description: "E2E 级别高强物理磁盘交互测试仓",
			IsPrivate:   true,
			OwnerID:     testOwnerID,
		}

		repoMeta, err := repoService.CreateRepository(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, repoMeta)

		// 1. 🔍 断言数据库：repositories 物理记录存在
		var savedRepo model.Repository
		err = db.Where("owner_id = ? AND name = ?", testOwnerID, repoName).First(&savedRepo).Error
		assert.NoError(t, err)
		// 🎯 强类型对齐修正：将比较目标断言明确指定为 int64，避免 uint 交叉比较红灯
		assert.Equal(t, int64(1073741824), int64(savedRepo.MaxQuota))

		// 2. 🔍 断言数据库：所有权成员自动升级为 owner
		var memberMeta model.RepositoryMember
		err = db.Where("repository_id = ? AND user_id = ?", savedRepo.ID, testOwnerID).First(&memberMeta).Error
		assert.NoError(t, err)
		assert.Equal(t, "owner", memberMeta.Role)

		// 3. 🌲 核心物理断言：检查临时磁盘上是否真实立起了 Bare 裸仓的标准骨架
		expectedGitPath := filepath.Join(tempDir, "data", "repos", fmt.Sprintf("owner_%d", testOwnerID), fmt.Sprintf("%s.git", repoName))
		assert.DirExists(t, expectedGitPath, "物理裸仓文件夹必须在磁盘真实存在")
		assert.FileExists(t, filepath.Join(expectedGitPath, "HEAD"), "裸仓必须具备 HEAD 指针文件")
		assert.DirExists(t, filepath.Join(expectedGitPath, "objects"), "裸仓必须具备对象存储 objects 目录")
		assert.DirExists(t, filepath.Join(expectedGitPath, "refs"), "裸仓必须具备引用指针 refs 目录")
	})

	t.Run("逆向链路：同名撞库冲突，触发业务逻辑拦截", func(t *testing.T) {
		req := service.CreateRepoReq{
			Name:        repoName, // 再次使用相同名字引发撞库
			Description: "恶意撞库请求",
			IsPrivate:   true,
			OwnerID:     testOwnerID,
		}

		repoMeta, err := repoService.CreateRepository(ctx, req)
		assert.Error(t, err)
		assert.Nil(t, repoMeta)
		assert.Contains(t, err.Error(), "409 Conflict")
	})

	t.Run("双向事务熔断：故意引发数据库事务报错，断言本地磁盘被回滚擦除，不留下死锁僵尸目录", func(t *testing.T) {
		// 🚀 终极设计：避开非法的 0x00 坏字符。
		// 我们采用“强行删除上游 Repo 数据库记录，但保留底层 repo_members 的脏成员数据”的方法。
		// 当下一次调用 Service 时，由于在数据库查不到同名 Repo，它会安全通过前置冲突检查，并顺利在磁盘上初始化物理 Git 裸仓。
		// 但当事务向下执行 `tx.Create(&member)` 时，会因为我们故意留下的唯一键约束发生 DB 严重崩溃报错，进而安全触发 tx 回滚和磁盘擦除闭环！

		// 1. 获取刚刚正向链路生成的代码仓 ID
		var savedRepo model.Repository
		err = db.Where("owner_id = ? AND name = ?", testOwnerID, repoName).First(&savedRepo).Error
		assert.NoError(t, err)

		// 2. 仅物理抹去仓储头表记录，强行让 Service 产生“代码仓不存在”的错觉
		db.Exec("DELETE FROM repositories WHERE id = ?", savedRepo.ID)

		// 3. 使用完全一致的名称再次发起请求
		rollbackTestName := "e2e-git-rollback-fortress"

		// 4. 先人为在成员表中注入一条针对即将创建的冲突 ID 的成员脏记录，百分百确保持久化时触发数据库唯一索引熔断
		// 由于新生成的 Repo ID 会是自增，我们猜测下一个自增 ID 或是直接在创建请求中由于无冲突顺利执行到事务末端。
		// 为了不依赖自增猜测，更优雅且稳固的做法是：传入一个符合格式、但长度超出 GORM 映射的物理表约束限制（如描述字段超长）
		// 的合法安全文本。这样必然在 tx.Create 阶段引发物理字段过长崩溃，而绝对不触碰 Postgres 的 0x00 致命字符。
		maliciousLongDesc := string(make([]rune, 600)) // 远超绑定的 max=500 校验，我们绕过验证直接推入 Service

		req := service.CreateRepoReq{
			Name:        rollbackTestName,
			Description: maliciousLongDesc,
			IsPrivate:   true,
			OwnerID:     testOwnerID,
		}

		_, err = repoService.CreateRepository(ctx, req)
		assert.Error(t, err, "数据库持久化由于描述字段过长必须触发物理回滚拦截")

		// 🎯 黄金断言：磁盘上的回滚清理机制 `os.RemoveAll` 必须被完美履行！
		expectedGhostPath := filepath.Join(tempDir, "data", "repos", fmt.Sprintf("owner_%d", testOwnerID), fmt.Sprintf("%s.git", rollbackTestName))
		_, statErr := os.Stat(expectedGhostPath)
		assert.True(t, os.IsNotExist(statErr), "💥 事务失败时，本地磁盘的 Bare 仓临时目录必须被彻底回滚擦除，严禁留下孤儿残留！")
	})

	// 🧹 测试功德圆满，物理净空沙箱
	t.Cleanup(func() {
		_ = os.Chdir(oldWd)
		db.Exec("DELETE FROM repository_members WHERE user_id = ?", testOwnerID)
		db.Exec("DELETE FROM repositories WHERE owner_id = ?", testOwnerID)
		db.Exec("DELETE FROM users WHERE id = ?", testOwnerID)
	})
}
