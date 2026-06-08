# Gitua

Gitua 是一个基于 Go 语言开发的生产级代码与文件托管平台。项目采用 Gin 作为 HTTP 框架，使用 PostgreSQL 存储业务数据，MinIO 负责大文件对象存储，支持分块断点续传、仓库分支与提交历史查询、MR、发布与 Webhook 管理。

## 关键特性

- 用户注册、登录与 JWT 认证
- 仓库创建与租户隔离权限控制
- Git 裸仓库初始化与分支、提交、差异比对查询
- MinIO 分块上传、续传与文件合并
- 仓库成员管理与角色权限（owner/maintainer/developer/reporter）
- Release 发布与 Webhook 管理
- SSH key 管理接口
- 生产级优雅关闭、配置管理与自动数据库迁移

## 目录结构

- `backend/`：后端服务代码
  - `cmd/server/main.go`：程序入口
  - `internal/api/`：Gin 路由和 HTTP Handler
  - `internal/service/`：业务逻辑层
  - `internal/repository/`：数据库与 MinIO 基础设施初始化
  - `internal/model/`：GORM 实体模型
  - `internal/config/`：配置加载模块
  - `configs/config.yaml`：默认配置示例
- `frontend/`：前端项目目录（当前仓库有前端目录占位）

## 技术栈

- Go 1.23
- Gin
- GORM + PostgreSQL
- MinIO
- go-git
- JWT
- Viper

## 环境依赖

- Go >= 1.23
- PostgreSQL
- MinIO
- Redis（当前配置有 Redis，但后端实现中可按需扩展）

## 本地运行

1. 准备依赖服务
   - 启动 PostgreSQL
   - 启动 MinIO
   - （可选）启动 Redis

2. 修改配置
   - 编辑 `backend/configs/config.yaml`，根据本地环境更新 `database`、`minio` 和 `jwt` 配置。

3. 运行后端服务

```powershell
cd d:\gitua\backend
go run ./cmd/server
```

服务默认监听 `8080` 端口。

## 核心配置说明

`backend/configs/config.yaml` 示例：

```yaml
server:
  port: 8080
  env: "development"

database:
  host: "localhost"
  port: 5433
  user: "gitua_user"
  password: "gitua_password123"
  dbname: "gitua_db"
  sslmode: "disable"
  timezone: "Asia/Shanghai"

redis:
  host: "localhost"
  port: 6379
  password: ""
  db: 0

minio:
  endpoint: "localhost:9000"
  access_key: "minio_admin"
  secret_key: "minio_password123"
  secure: false
  bucket_name: "gitua-cloud"

jwt:
  secret: "gitua_super_secret_key_2026_!@#"
  expire_hours: 24
```

## 主要 API 路由

### 认证

- `POST /api/v1/auth/register`
  - 注册用户
  - 请求体：`email`, `password`, `nickname`
- `POST /api/v1/auth/login`
  - 登录并获取 JWT
  - 请求体：`email`, `password`

### 仓库管理

认证后访问，需在请求头加 `Authorization: Bearer <token>`。

- `POST /api/v1/repositories`
  - 创建仓库
  - 请求体：`name`, `description`, `is_private`
- `GET /api/v1/repositories/:id/branches`
  - 获取仓库分支列表
- `GET /api/v1/repositories/:id/commits`
  - 获取指定分支的提交历史
  - Query：`branch`, `page`, `page_size`
- `GET /api/v1/repositories/:id/diff`
  - 查询两个 commit 的差异
  - Query：`from`, `to`

### 大文件上传

- `POST /api/v1/repositories/:id/files/init`
  - 初始化上传或续传检查
  - 请求体：`repository_id`, `branch_name`, `file_name`, `file_size`, `file_md5`
- `POST /api/v1/repositories/:id/files/chunk`
  - 上传文件切片
  - Query：`upload_id`, `chunk_number`
  - 二进制请求体为切片内容
- `POST /api/v1/repositories/:id/files/complete`
  - 合并切片完成上传
  - 请求体：`upload_id`

### 成员与权限

- `GET /api/v1/repositories/:id/members`
  - 列出仓库成员
- `POST /api/v1/repositories/:id/members`
  - 添加仓库成员

### 合并请求与保护

- `POST /api/v1/repositories/:id/mrs`
  - 创建 MR
- `GET /api/v1/repositories/:id/mrs`
  - 列出 MR
- `GET /api/v1/repositories/:id/mrs/:mr_id`
  - MR 详情
- `POST /api/v1/repositories/:id/protections`
  - 设置分支保护

### 发布与 Webhook

- `POST /api/v1/repositories/:id/releases`
  - 创建 Release
- `GET /api/v1/repositories/:id/releases`
  - 列出 Release
- `POST /api/v1/repositories/:id/webhooks`
  - 新建 Webhook
- `GET /api/v1/repositories/:id/webhooks`
  - 列出 Webhook

### SSH Key 管理

- `POST /api/v1/users/ssh_keys`
  - 添加 SSH Key
- `GET /api/v1/users/ssh_keys`
  - 列出当前用户 SSH Key

## 项目亮点

- 通过 `go-git` 直接管理本地裸仓库，支持 Git 分支与提交查询
- 使用 MinIO 多段上传，支持断点续传与秒传策略
- 采用 JWT 对用户请求做无状态认证
- GORM 自动迁移数据模型，简化数据库初始化
- 以接口驱动的 `RouterConfig`/`Handler` 设计，利于测试与未来扩展

## 备注

当前仓库中 `frontend/` 目录存在前端项目占位，README 主要覆盖后端服务启动与 API 使用。如需补充前端说明，可继续分析 `frontend/` 目录内容。
