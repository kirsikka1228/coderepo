package repository

import (
	"log"
	"os"
	"fmt"
	"path/filepath"

	"gitua/internal/config"
)

// RepoPathResolver 统一构造裸仓库磁盘路径，所有 Service 层通过此模块获取路径
type RepoPathResolver struct {
	BasePath string
}

// NewRepoPathResolver 从全局配置构造 PathResolver
func NewRepoPathResolver() *RepoPathResolver {
	cfg := config.GlobalConfig.Storage
	base := cfg.BasePath
	if base == "" {
		base = "./data/repos"
	}
	// 确保仓库基目录存在（Docker volume 首次挂载时为空）
	if err := os.MkdirAll(base, 0755); err != nil {
		log.Printf("[path-resolver] 创建仓库基目录失败: %v", err)
	}
	return &RepoPathResolver{BasePath: base}
}

// ResolveDiskPath 返回给定 owner 和仓库名对应的裸仓库绝对路径
func (r *RepoPathResolver) ResolveDiskPath(ownerID uint, repoName string) string {
	return filepath.Join(r.BasePath, fmt.Sprintf("owner_%d", ownerID), fmt.Sprintf("%s.git", repoName))
}
