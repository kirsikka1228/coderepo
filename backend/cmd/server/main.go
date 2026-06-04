package main

import (
	"fmt"
	"gitua/internal/api"
	"gitua/internal/config"
	"gitua/internal/middleware"
	"gitua/internal/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("正在启动 gitua 后端服务...")

	// 1. 初始化各层配置与基础设施
	config.LoadConfig("configs/config.yaml")
	_ = repository.InitDB()
	_ = repository.InitMinio()

	// 2. 初始化 Gin 引擎
	gin.SetMode(gin.DebugMode)
	r := gin.Default()

	// 3. 初始化各层 Handler 实体
	fileHandler := &api.FileHandler{}
	authHandler := &api.AuthHandler{}
	repoHandler := &api.RepoHandler{}     // Sprint 2: Git 核心解析层
	memberHandler := &api.MemberHandler{} // Sprint 3: 多租户协作管理层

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
			// A. 查看分支、Commit 历史、代码 Diff：属于读操作，最低门槛要求 developer 角色
			repoGroup.GET("/:id/branches", middleware.RequireRepoRole("developer"), repoHandler.GetBranchesHandler)
			repoGroup.GET("/:id/commits", middleware.RequireRepoRole("developer"), repoHandler.GetCommitsHandler)
			repoGroup.GET("/:id/diff", middleware.RequireRepoRole("developer"), repoHandler.GetRepoDiffHandler)

			// B. 协作团队管理
			// 拉取成员列表：只要是团队内部成员（最低 reporter）即可查看
			repoGroup.GET("/:id/members", middleware.RequireRepoRole("reporter"), memberHandler.ListMembersHandler)
			// 邀请/添加成员：属于高阶写操作，必须是管理员及以上（最低 maintainer）才能授权
			repoGroup.POST("/:id/members", middleware.RequireRepoRole("maintainer"), memberHandler.AddMemberHandler)
		}
	}

	// 4. 启动真正的 HTTP 端口监听
	serverPort := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)
	fmt.Printf("🌍 gitua 后端接口服务已成功挂载在 http://localhost%s\n", serverPort)

	if err := r.Run(serverPort); err != nil {
		fmt.Printf("❌ 服务器非正常终止: %v\n", err)
	}
}
