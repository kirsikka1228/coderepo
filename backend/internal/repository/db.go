package repository

import (
	"fmt"
	"log"
	"os"
	"time"

	"gitua/internal/config"
	"gitua/internal/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库句柄
var DB *gorm.DB

func InitDB() *gorm.DB {
	// 🎯 修复与重构核心：从全局配置中动态获取连接参数，拒绝硬编码
	cfg := config.GlobalConfig.Database

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
		cfg.Host,
		cfg.User,
		cfg.Password,
		cfg.Dbname,
		cfg.Port,
		cfg.Sslmode,
		cfg.Timezone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			logger.Config{
				SlowThreshold:             time.Second,
				LogLevel:                  logger.Info,
				IgnoreRecordNotFoundError: true,
			},
		),
	})
	if err != nil {
		log.Fatalf("❌ 数据库连接失败: %v", err)
	}

	fmt.Println("🚀 数据库连接成功！开始自动迁移表结构...")

	err = db.AutoMigrate(
		&model.User{},
		&model.Repository{},
		&model.RepositoryMember{},
		&model.FileMetadata{},
		&model.BranchProtection{},
		&model.MergeRequest{},
		&model.Release{},
		&model.Webhook{},
		&model.QualityGate{},
		&model.UserSSHKey{},
		&model.AuditLog{},
		&model.Star{},
		&model.RepoSonarQube{},
		&model.Issue{},
	)
	if err != nil {
		log.Fatalf("❌ 数据库表结构迁移失败: %v", err)
	}

	DB = db
	fmt.Println("📋 数据库表结构同步完成！")
	return db
}
