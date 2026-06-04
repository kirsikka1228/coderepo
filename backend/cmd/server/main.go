package main

import (
	"fmt"
	"gitua/internal/api"
	"gitua/internal/config"
	"gitua/internal/middleware"
	"gitua/internal/repository"
	"gitua/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("正在启动 gitua 后端服务...")

	// 1. 初始化各层配置与基础设施
	config.LoadConfig("configs/config.yaml")
	_ = repository.InitDB()
	_ = repository.InitMinio()

	service.InitEventBus()

	// 2. 初始化 Gin 引擎
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// 3. 初始化各层 Handler 实体
	fileHandler := &api.FileHandler{}
	authHandler := &api.AuthHandler{}
	repoHandler := &api.RepoHandler{}
	memberHandler := &api.MemberHandler{}
	mrHandler := &api.MRHandler{}
	autoHandler := api.NewAutomationHandler()
	sshKeyHandler := &api.SSHKeyHandler{}

	v1 := r.Group("/api/v1")
	{
		// 开放接口：登录与注册
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", authHandler.RegisterHandler)
			authGroup.POST("/login", authHandler.LoginHandler)
		}

		// 受保护接口组一：大文件分片流转链路
		fileGroup := v1.Group("/files")
		fileGroup.Use(middleware.JWTAuthMiddleware())
		{
			fileGroup.POST("/upload/init", fileHandler.InitUploadHandler)
			fileGroup.PUT("/upload/part", fileHandler.UploadPartHandler)
			fileGroup.POST("/upload/complete", fileHandler.CompleteUploadHandler)
		}

		// 🎯 受保护接口组二：Git 核心版本控制与 RBAC 多租户安全协同隔离网关
		repoGroup := v1.Group("/repositories")
		repoGroup.Use(middleware.JWTAuthMiddleware())
		{
			// 创建仓库属于全局行为，有合法 Token 即可
			repoGroup.POST("", repoHandler.CreateRepoHandler)

			// 🔒 以下接口加入 RequireRepoRole 动态拦截大闸
			// A. 查看分支、Commit 历史、代码 Diff：最低门槛要求 developer 角色
			repoGroup.GET("/:id/branches", middleware.RequireRepoRole("developer"), repoHandler.GetBranchesHandler)
			repoGroup.GET("/:id/commits", middleware.RequireRepoRole("developer"), repoHandler.GetCommitsHandler)
			repoGroup.GET("/:id/diff", middleware.RequireRepoRole("developer"), repoHandler.GetRepoDiffHandler)

			// B. 协作团队管理
			repoGroup.GET("/:id/members", middleware.RequireRepoRole("reporter"), memberHandler.ListMembersHandler)
			repoGroup.POST("/:id/members", middleware.RequireRepoRole("maintainer"), memberHandler.AddMemberHandler)

			// 🌿 C. 合并请求（MR）状态机看板流转
			// 发起合并请求：最低要求成员为开发人员级别 (developer)
			repoGroup.POST("/:id/merge_requests", middleware.RequireRepoRole("developer"), mrHandler.CreateMRHandler)
			// 拉取 MR 看板列表：内部协同人员即可读取 (developer)
			repoGroup.GET("/:id/merge_requests", middleware.RequireRepoRole("developer"), mrHandler.ListMRsHandler)
			// 追溯特定 MR 详情与原子 Diff 树：代码审查的核心支撑 (developer)
			repoGroup.GET("/:id/merge_requests/:mr_id", middleware.RequireRepoRole("developer"), mrHandler.GetMRDetailHandler)
			// 触发物理状态机合并：最低门槛同样交给业务层判定分支保护，此处中间件拦截 developer 以上
			repoGroup.POST("/:id/merge_requests/:mr_id/merge", middleware.RequireRepoRole("developer"), mrHandler.MergeExecutionHandler)

			// 🔒 D. 敏感分支保护高级配置入口
			// 加锁/设置分支保护规则：严控管理，唯有管理员 (maintainer) 及以上才能越权配置
			repoGroup.POST("/:id/protections", middleware.RequireRepoRole("maintainer"), mrHandler.SetProtectionHandler)

			// 🌟 1. Release 版本里程碑控制链路
			// 创建版本发布：属于破坏性出厂定义，最低要求管理员 (maintainer) 级别
			repoGroup.POST("/:id/releases", middleware.RequireRepoRole("maintainer"), autoHandler.CreateReleaseHandler)
			// 列表查看：对团队全员开放 (reporter 以上权限)
			repoGroup.GET("/:id/releases", middleware.RequireRepoRole("reporter"), autoHandler.ListReleasesHandler)

			// 🌟 2. Webhook 外呼与持续集成联动控制链路
			// 注册 Webhook 钩子：涉及敏感地址外呼，仅限管理员 (maintainer) 及以上进行越权操作
			repoGroup.POST("/:id/webhooks", middleware.RequireRepoRole("maintainer"), autoHandler.AddWebhookHandler)
			// 审计列表查看：管理员级别审计 (maintainer)
			repoGroup.GET("/:id/webhooks", middleware.RequireRepoRole("maintainer"), autoHandler.ListWebhooksHandler)
		}

		userProtectedGroup := v1.Group("/users")
		userProtectedGroup.Use(middleware.JWTAuthMiddleware())
		{
			// 多租户下的 SSH 凭证全自动自服务管理网关
			userProtectedGroup.POST("/ssh_keys", sshKeyHandler.AddSSHKeyHandler)
			userProtectedGroup.GET("/ssh_keys", sshKeyHandler.ListSSHKeysHandler)
		}
	}

	// 4. 启动真正的 HTTP 端口监听
	serverPort := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	fmt.Printf("🌍 gitua 后端接口服务已成功挂载在 http://localhost%s\n", serverPort)

	if err := r.Run(serverPort); err != nil {
		fmt.Printf("❌ 服务器非正常终止: %v\n", err)
	}
}
