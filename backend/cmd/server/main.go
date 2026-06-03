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
	config.LoadConfig("configs/config.yaml") //
	_ = repository.InitDB()                  //
	_ = repository.InitMinio()               //

	// 2. 初始化 Gin 引擎
	gin.SetMode(gin.DebugMode) //
	r := gin.Default()         //

	// 3. 路由注册
	fileHandler := &api.FileHandler{} //
	authHandler := &api.AuthHandler{} //
	repoHandler := &api.RepoHandler{} // ✨ 挂载新研发的仓库解析控制器

	v1 := r.Group("/api/v1") //
	{
		// 1. 开放接口：登录与注册
		authGroup := v1.Group("/auth") //
		{
			authGroup.POST("/register", authHandler.RegisterHandler) //
			authGroup.POST("/login", authHandler.LoginHandler)       //
		}

		// 2. 受保护接口组：云盘大文件流转链路
		fileGroup := v1.Group("/files")               //
		fileGroup.Use(middleware.JWTAuthMiddleware()) //
		{
			fileGroup.POST("/upload/init", fileHandler.InitUploadHandler)         //
			fileGroup.PUT("/upload/part", fileHandler.UploadPartHandler)          //
			fileGroup.POST("/upload/complete", fileHandler.CompleteUploadHandler) //
		}

		// 3. 🎯 受保护接口组：Sprint 2 Git 核心引擎版本控制
		repoGroup := v1.Group("/repositories")
		repoGroup.Use(middleware.JWTAuthMiddleware())
		{
			repoGroup.POST("", repoHandler.CreateRepoHandler)              // W3: 创建裸仓库
			repoGroup.GET("/:id/branches", repoHandler.GetBranchesHandler) // W4: 获取分支树
			repoGroup.GET("/:id/commits", repoHandler.GetCommitsHandler)   // W4: 获取提交历史（支持分页及分支切换）
			repoGroup.GET("/:id/diff", repoHandler.GetRepoDiffHandler)     // W4：核心行级代码 Diff 差异比对接口
		}
	}

	// 4. 启动真正的 HTTP 端口监听
	serverPort := fmt.Sprintf(":%d", config.GlobalConfig.Server.Port)   //
	fmt.Printf("🌍 gitua 后端接口服务已成功挂载在 http://localhost%s\n", serverPort) //

	if err := r.Run(serverPort); err != nil { //
		fmt.Printf("❌ 服务器非正常终止: %v\n", err) //
	}
}
