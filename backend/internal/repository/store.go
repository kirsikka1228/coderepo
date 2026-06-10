package repository

import (
	"context"

	"gorm.io/gorm"
)

// DBStore 是数据访问 seam — Service 层依赖此接口而非全局 *gorm.DB
type DBStore interface {
	WithContext(ctx context.Context) *gorm.DB
}

// gormAdapter 是 GORM 的真实适配器
type gormAdapter struct {
	db *gorm.DB
}

func (a *gormAdapter) WithContext(ctx context.Context) *gorm.DB {
	return a.db.WithContext(ctx)
}

// NewDBStore 用已有的 *gorm.DB 构造 DBStore
func NewDBStore(db *gorm.DB) DBStore {
	return &gormAdapter{db: db}
}
