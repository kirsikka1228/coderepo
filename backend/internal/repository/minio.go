package repository

import (
	"context"
	"fmt"
	"log"

	"gitua/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinioClient 全局 MinIO 存储句柄，供上层 Service 层（秒传/断点续传/文件流读取）高频调用
var MinioClient *minio.Client

// InitMinio 初始化 MinIO 客户端并自动完成存储桶的预检与创建
func InitMinio() *minio.Client {
	// 🎯 核心重构：从全局配置中动态获取 MinIO 参数
	cfg := config.GlobalConfig.Minio

	// 初始化客户端对象
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.Secure, // 开发环境通常为 false
	})
	if err != nil {
		log.Fatalf("❌ 初始化 MinIO 客户端失败: %v", err)
	}

	ctx := context.Background()
	bucketName := cfg.BucketName

	// 1. 预检：检查指定的存储桶是否存在（此处会发生实际的网络握手，可用于 Fail-Fast 阻断）
	exists, err := client.BucketExists(ctx, bucketName)
	if err != nil {
		log.Fatalf("❌ MinIO 服务器连接或权限验证失败: %v", err)
	}

	// 2. 自动建桶：如果桶不存在，则由后端自动一键初始化
	if !exists {
		fmt.Printf("🪣  检测到 MinIO Bucket '%s' 不存在，正在自动创建...\n", bucketName)
		err = client.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: "us-east-1"})
		if err != nil {
			log.Fatalf("❌ 创建 MinIO Bucket 失败: %v", err)
		}
		fmt.Printf("✨ MinIO Bucket '%s' 创建成功！\n", bucketName)
	} else {
		fmt.Printf("🪣  MinIO 存储桶 '%s' 预检通过！\n", bucketName)
	}

	// 3. 赋值给全局变量供全量业务复用
	MinioClient = client
	fmt.Println("🚀 MinIO 分布式存储引擎初始化成功！")
	return client
}
