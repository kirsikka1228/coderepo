package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitua/internal/api"
	"gitua/internal/config"
	"gitua/internal/repository"
	"gitua/pkg/logger"

	"gitua/internal/task"

	"gitua/internal/service"
)

func main() {
	fmt.Println("🚀 [gitua] 正在启动生产级代码与文件托管平台...")

	// 1. 初始化全局配置层
	config.LoadConfig("configs/config.yaml")
	logger.Init()

	// 2. 基础设施连接与检测
	db := repository.InitDB()
	if db == nil {
		log.Fatalf("❌ 关键性异常：PostgreSQL 连接性预检失败，阻断程序启动！")
	}

	minioClient := repository.InitMinio()
	repository.InitRedis()
	if minioClient == nil {
		log.Fatalf("❌ 关键性异常：MinIO 对象存储桶验证失败，阻断程序启动！")
	}

	// 3. 激活异步 Webhook 分发事件总线
	service.InitEventBus()

	pathResolver := repository.NewRepoPathResolver()
	dbStore := repository.NewDBStore(db)
	quotaSvc := service.NewQuotaService(dbStore)

	// Initialize Asynq task queue client and server
	taskServer := task.NewServer()
	taskServer.Start()
	taskServer.RegisterAllHandlers()

	taskScheduler := task.NewScheduler()
	taskScheduler.Start()

	// 4. 装配具体的业务 Service 实例给 api.RouterConfig
	routerConfig := api.RouterConfig{
		AuthSvc:    *service.NewAuthService(dbStore),     // 实体结构体
		FileSvc:    *service.NewFileService(dbStore, quotaSvc),     // 实体结构体
		RepoSvc:    service.NewRepoService(dbStore, pathResolver),    // 指针类型实现接口
		MemberSvc:  service.NewMemberService(dbStore),  // 指针类型实现接口
		MRSvc:      service.NewMRService(dbStore, pathResolver),      // 指针类型实现接口
		ReleaseSvc: service.NewReleaseService(dbStore, pathResolver), // 指针类型实现接口
		WebhookSvc: service.NewWebhookService(dbStore), // 指针类型实现接口
		SSHKeySvc:  service.NewSSHKeyService(dbStore),
	IssueSvc:   service.NewIssueService(dbStore),
	GitHandler: api.NewGitHTTPHandler(db, pathResolver),
}

	// 5. 注入路由引擎
	router := api.SetupRouter(routerConfig)

	// 6. 配置 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.GlobalConfig.Server.Port),
		Handler: router,
	}

	go func() {
		log.Printf("📡 gitua 核心网关已在端口 [%d] 成功挂载，等待前端请求...\n", config.GlobalConfig.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ 运行时网络崩溃异常: %v\n", err)
		}
	}()

	// 7. 🔒 捕捉 OS 终止信号以实现优雅启停
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("⚠️ 捕捉到系统终止信号，正在优雅关闭 (Graceful Shutdown)...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ 强制关闭网关失败: %v", err)
	}

	if repository.DB != nil {
		sqlDB, err := repository.DB.DB()
		if err == nil {
			_ = sqlDB.Close()
			log.Println("🔒 PostgreSQL 数据库连接池已安全释放")
		}
	}

	log.Println("🏁 [gitua] 后端核心服务已安全退出。")
}
