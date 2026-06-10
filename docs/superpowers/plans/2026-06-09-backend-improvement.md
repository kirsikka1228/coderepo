# gitua 后端全面改进计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 对 gitua 后端进行系统化改进：清偿架构债、补全缺失功能、完成 Sprint 4 交付物、提升运维能力。

**Architecture:** 分四个 Phase 推进 — 先消解对后续改动有阻碍的基础架构问题（Phase 1），再补全业务缺失功能（Phase 2），然后落地 Sprint 4 的 SonarQube/Asynq 集成（Phase 3），最后加固运维基线（Phase 4）。每个 Phase 内部按依赖排序。

**Tech Stack:** Go 1.23, Gin, GORM, go-git, MinIO, Redis, Docker

**当前进度基线:** Sprint 1~90%, Sprint 2~85%, Sprint 3~65%, Sprint 4~15%。总业务代码 ~2,200 行，测试 ~2,000 行。

---

## Phase 1: 架构债清偿

### Task 1: 提取 RepoPathResolver 模块

**原有不足:** `"./data/repos"` 路径硬编码在 `internal/service/repo.go`、`internal/service/mr.go` 等 7+ 处方法中，每次调用都手写 `filepath.Join("./data/repos", fmt.Sprintf("owner_%d", ...), ...)`。路径结构与配置系统脱节，改路径需遍历 7 个方法。

**改进方向:** 抽取一个 `RepoPathResolver` 模块，从 `config.GlobalConfig.Storage` 读取基础路径，提供单一入口 `ResolveDiskPath(ownerID uint, repoName string) string`。所有 Service 方法通过该模块获取路径。

**推荐 Skills:** `improve-codebase-architecture`

**文件:**
- Create: `backend/internal/repository/path_resolver.go`
- Create: `backend/internal/repository/path_resolver_test.go`
- Modify: `backend/internal/service/repo.go`
- Modify: `backend/internal/service/mr.go`
- Modify: `backend/internal/config/config.go`

- [ ] **Step 1: 在 config 中添加 Storage 配置**

```go
// internal/config/config.go — 在 Config struct 中追加字段
type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    Redis    RedisConfig
    Minio    MinioConfig
    JWT      JWTConfig
    Storage  StorageConfig  // 新增
}

type StorageConfig struct {
    BasePath string ` + "\"`mapstructure:\"base_path\"`" + @'
}
```

- [ ] **Step 2: 更新 config.yaml 添加默认值**

```yaml
# backend/configs/config.yaml — 追加
storage:
  base_path: "./data/repos"
```

- [ ] **Step 3: 编写 RepoPathResolver**

```go
// internal/repository/path_resolver.go
package repository

import (
    "fmt"
    "path/filepath"
    "gitua/internal/config"
)

type RepoPathResolver struct {
    BasePath string
}

func NewRepoPathResolver(cfg config.StorageConfig) *RepoPathResolver {
    return &RepoPathResolver{BasePath: cfg.BasePath}
}

func (r *RepoPathResolver) ResolveDiskPath(ownerID uint, repoName string) string {
    return filepath.Join(r.BasePath, fmt.Sprintf("owner_%d", ownerID), fmt.Sprintf("%s.git", repoName))
}
```

- [ ] **Step 4: 为 RepoPathResolver 编写测试**

```go
// internal/repository/path_resolver_test.go
package repository

import (
    "testing"
    "gitua/internal/config"
    "github.com/stretchr/testify/assert"
)

func TestResolveDiskPath(t *testing.T) {
    r := NewRepoPathResolver(config.StorageConfig{BasePath: "/repos"})
    got := r.ResolveDiskPath(42, "myapp")
    assert.Equal(t, "/repos/owner_42/myapp.git", got)
}

func TestResolveDiskPath_DefaultBasePath(t *testing.T) {
    r := NewRepoPathResolver(config.StorageConfig{BasePath: "./data/repos"})
    got := r.ResolveDiskPath(1, "test")
    assert.Equal(t, "./data/repos/owner_1/test.git", got)
}
```

- [ ] **Step 5: 运行测试确认通过**

Run: `cd D:\gitua\backend && go test ./internal/repository/ -run TestResolveDiskPath -v`
Expected: PASS

- [ ] **Step 6: 在 service.RepoService 中替换硬编码路径**

Modify `backend/internal/service/repo.go` — 在 struct 中添加 `pathResolver *repository.RepoPathResolver` 字段，替换所有 `filepath.Join("./data/repos", ...)` 为 `s.pathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)`。

- [ ] **Step 7: 在 service.MRService 中替换硬编码路径**

Modify `backend/internal/service/mr.go` — 同理。

- [ ] **Step 8: 更新 main.go 初始化 PathResolver**

```go
// cmd/server/main.go — 在初始化段追加
pathResolver := repository.NewRepoPathResolver(config.GlobalConfig.Storage)
```

将 `pathResolver` 注入到各 Service struct 中。

- [ ] **Step 9: 运行全部测试确认无回归**

Run: `cd D:\gitua\backend && go test ./...`

- [ ] **Step 10: Commit**

```bash
git add backend/internal/repository/path_resolver.go backend/internal/repository/path_resolver_test.go backend/internal/config/config.go backend/configs/config.yaml backend/internal/service/repo.go backend/internal/service/mr.go backend/cmd/server/main.go
git commit -m "refactor: extract RepoPathResolver to centralize repo disk path construction"
```

---

### Task 2: Service 层 DB 依赖注入

**原有不足:** 每个 Service 方法都直接 import `repository.DB`（全局变量），例如 `internal/service/auth.go` 的 `repository.DB.WithContext(ctx)...`。测试只能通过修改全局变量或 sqlmock 来绕过，没有测试 seam。Service 无法脱离真实 PostgreSQL 独立测试。

**改进方向:** 定义 `DBStore` 接口，只暴露 `WithContext` 返回 `*gorm.DB`。每个 Service struct 改为接受 `DBStore` 接口。main.go 构造时注入真实 `repository.DB`，测试时注入 sqlmock 或 in-memory fake。

**推荐 Skills:** `improve-codebase-architecture`

**文件:**
- Create: `backend/internal/repository/store.go`
- Modify: `backend/internal/service/auth.go`
- Modify: `backend/internal/service/repo.go`
- Modify: `backend/internal/service/mr.go`
- Modify: `backend/internal/service/file.go`
- Modify: `backend/internal/service/member.go`
- Modify: `backend/internal/service/ssh_key.go`
- Modify: `backend/cmd/server/main.go`

- [ ] **Step 1: 定义 DBStore 接口**

```go
// internal/repository/store.go
package repository

import (
    "context"
    "gorm.io/gorm"
)

type DBStore interface {
    WithContext(ctx context.Context) *gorm.DB
}

type gormStore struct {
    db *gorm.DB
}

func (s *gormStore) WithContext(ctx context.Context) *gorm.DB {
    return s.db.WithContext(ctx)
}

func NewDBStore(db *gorm.DB) DBStore {
    return &gormStore{db: db}
}
```

- [ ] **Step 2: 改造 AuthService 接受 DBStore**

```go
// internal/service/auth.go
type AuthService struct {
    db repository.DBStore
}
```

所有 `repository.DB.WithContext(ctx)` 调用改为 `s.db.WithContext(ctx)`。

- [ ] **Step 3: 依次改造 RepoService, MRService, FileService, MemberService, SSHKeyService**

每个 Service struct 添加 `db repository.DBStore` 字段，替换所有 `repository.DB` 引用。

- [ ] **Step 4: 更新 main.go 注入 DBStore**

```go
// cmd/server/main.go
dbStore := repository.NewDBStore(db)
routerConfig := api.RouterConfig{
    AuthSvc:    service.AuthService{DB: dbStore},
    FileSvc:    service.FileService{DB: dbStore, PathResolver: pathResolver},
    // ... 其他 service 同理
}
```

- [ ] **Step 5: 更新已有测试，使用 sqlmock 注入**

Modify `backend/internal/service/auth_test.go` — 用 `sqlmock` 创建 mock DB 并注入 AuthService。

- [ ] **Step 6: 运行全部测试确认无回归**

Run: `cd D:\gitua\backend && go test ./...`

- [ ] **Step 7: Commit**

```bash
git add backend/internal/repository/store.go backend/internal/service/*.go backend/cmd/server/main.go
git commit -m "refactor: inject DBStore interface into services for testable seams"
```

---

### Task 3: 统一角色权重定义

**原有不足:** `roleWeights` map 在 `internal/middleware/rbac.go` 和 `internal/service/mr.go` 中各定义一份，值相同但独立维护。将来新增角色或调整权重时容易遗漏其中一份。

**改进方向:** 将角色定义提升到 `model` 包，作为类型常量 + 方法。middleware 和 service 包同样引用。

**推荐 Skills:** `improve-codebase-architecture`

**文件:**
- Create: `backend/internal/model/role.go`
- Modify: `backend/internal/middleware/rbac.go`
- Modify: `backend/internal/service/mr.go`

- [ ] **Step 1: 定义 Role 类型和权重常量**

```go
// internal/model/role.go
package model

type Role string

const (
    RoleReporter   Role = "reporter"
    RoleDeveloper  Role = "developer"
    RoleMaintainer Role = "maintainer"
    RoleOwner      Role = "owner"
)

var roleWeights = map[Role]int{
    RoleReporter:   5,
    RoleDeveloper:  10,
    RoleMaintainer: 20,
    RoleOwner:      30,
}

func (r Role) Weight() int {
    if w, ok := roleWeights[r]; ok {
        return w
    }
    return 0
}

func (r Role) HasMinRole(minRole Role) bool {
    return r.Weight() >= minRole.Weight()
}

func ValidRoles() []Role {
    return []Role{RoleReporter, RoleDeveloper, RoleMaintainer, RoleOwner}
}
```

- [ ] **Step 2: 更新 middleware/rbac.go**

将 `var roleWeights = map[string]int{...}` 替换为 `model.Role` 类型使用：
```go
requiredRole := model.Role(minRole)
userRole := model.Role(member.Role)
if !userRole.HasMinRole(requiredRole) {
    response.Fail(...)
}
```

- [ ] **Step 3: 更新 service/mr.go**

将 `var roleWeightsMap = map[string]int{...}` 替换为 `model.Role` 类型使用。

- [ ] **Step 4: 运行全部测试确认无回归**

Run: `cd D:\gitua\backend && go test ./...`

- [ ] **Step 5: Commit**

```bash
git add backend/internal/model/role.go backend/internal/middleware/rbac.go backend/internal/service/mr.go
git commit -m "refactor: unify role weights into model.Role type with single source of truth"
```

---

### Task 4: 定义哨兵错误类型

**原有不足:** 所有错误处理使用裸字符串：`errors.New("409 Conflict: ...")`、`errors.New("瓒婃潈鎷︽埅: ...")`。调用方无法通过 `errors.Is` 做类型化判断。HTTP 响应码散落在各 handler 中，没有统一的错误→HTTP 码映射。

**改进方向:** 在 `pkg` 中定义语义化错误变量（`ErrConflict`, `ErrForbidden`, `ErrNotFound` 等），Service 层包装返回，API 层统一映射为 HTTP 状态码。

**推荐 Skills:** `improve-codebase-architecture`

**文件:**
- Create: `backend/pkg/errors/errors.go`
- Modify: `backend/internal/service/auth.go`
- Modify: `backend/internal/service/repo.go`
- Modify: `backend/internal/service/mr.go`
- Modify: `backend/internal/service/file.go`
- Modify: `backend/internal/middleware/rbac.go`

- [ ] **Step 1: 定义语义化错误**

```go
// pkg/errors/errors.go
package errors

import "errors"

var (
    ErrConflict     = errors.New("resource conflict")
    ErrForbidden    = errors.New("access forbidden")
    ErrNotFound     = errors.New("resource not found")
    ErrUnauthorized = errors.New("authentication required")
    ErrBadRequest   = errors.New("invalid request")
    ErrInternal     = errors.New("internal server error")
)

func HTTPStatus(err error) int {
    switch {
    case errors.Is(err, ErrConflict):
        return 409
    case errors.Is(err, ErrForbidden):
        return 403
    case errors.Is(err, ErrNotFound):
        return 404
    case errors.Is(err, ErrUnauthorized):
        return 401
    case errors.Is(err, ErrBadRequest):
        return 400
    default:
        return 500
    }
}
```

- [ ] **Step 2: 改造 Service 层返回包装错误**

```go
// 示例: service/auth.go — Register 方法
func (s *AuthService) Register(ctx context.Context, req RegisterReq) error {
    var existUser model.User
    err := s.db.WithContext(ctx).Where("email = ?", req.Email).First(&existUser).Error
    if err == nil {
        return fmt.Errorf("%w: email already registered", perrors.ErrConflict)
    }
    // ...
}
```

- [ ] **Step 3: 添加统一错误处理中间件**

```go
// internal/middleware/error.go
package middleware

import (
    perrors "gitua/pkg/errors"
    "gitua/pkg/response"
    "github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err
            status := perrors.HTTPStatus(err)
            response.Fail(c, status, err.Error())
        }
    }
}
```

- [ ] **Step 4: 运行全部测试确认无回归**

Run: `cd D:\gitua\backend && go test ./...`

- [ ] **Step 5: Commit**

```bash
git add backend/pkg/errors/errors.go backend/internal/service/*.go backend/internal/middleware/error.go backend/internal/middleware/rbac.go
git commit -m "feat: add sentinel error types and unified error-to-HTTP-status mapping"
```

---

## Phase 2: 缺失功能补全

### Task 5: 成员管理完整 CRUD（移除 + 角色修改）

**原有不足:** 当前只支持 `POST /members`（添加）和 `GET /members`（列表）。Plan 中明确要求的成员移除和角色修改接口缺失。RBAC 中间件已有完整角色判断能力。

**改进方向:** 新增 `DELETE /:id/members/:user_id` 和 `PUT /:id/members/:user_id`。不允许移除 Owner，不允许把自己从 Owner 降级。

**推荐 Skills:** `brainstorming` + `requesting-code-review`

**涉及文件:** `backend/internal/api/member.go`, `backend/internal/service/member.go`, `backend/internal/api/router.go`

---

### Task 6: 仓库软删除 + 定时硬删除

**原有不足:** Repository model 已有 `DeletedAt` 但未启用软删除 API。Plan 要求 15 天后定时硬删除（数据库 + 磁盘 + MinIO）。

**改进方向:**
1. 新增 `DELETE /:id` API 执行 GORM 软删除
2. 后台 goroutine 每 6h 扫描 expired 仓库，物理清理
3. 恢复接口 `POST /:id/restore`

**推荐 Skills:** `brainstorming` + `systematic-debugging`

**涉及文件:** `backend/internal/api/repo.go`, `backend/internal/service/repo.go`, `backend/internal/repository/purge.go`（新建）

---

### Task 7: 配额监控与超限拦截

**原有不足:** MaxQuota 字段存在但从未 enforce。上传接口不检查已用空间。

**改进方向:** 提取 `QuotaService`: Check(repoID) → (used, max, ok), RecordUsage(repoID, delta), CleanOrphanChunks()。

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/service/quota.go`（新建）, `backend/internal/service/file.go`

---

### Task 8: MR 冲突检测升级（Three-Way Merge）

**原有不足:** 当前 MR 合并是简单 Fast-Forward，不检查实际冲突。

**改进方向:** 使用 go-git tree.Merge() 做三方合并预检测，创建 MR 时写入冲突状态。

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/service/mr.go`, `backend/internal/model/mr.go`

---

## Phase 3: Sprint 4 功能落地

### Task 9: Asynq 异步任务队列集成

**原有不足:** 无异步任务队列。Plan 要求基于 Redis 的 Asynq 处理代码扫描和文件压缩。

**改进方向:**
1. 添加 `github.com/hibiken/asynq` 依赖
2. 初始化 Client + Server
3. 定义 Task 类型：TypeSonarScan, TypeOrphanCleanup
4. 替换现有 goroutine EventBus

**推荐 Skills:** `brainstorming` + `systematic-debugging`

**涉及文件:** `backend/internal/asynq/`（新建目录）, `backend/go.mod`, `backend/cmd/server/main.go`

---

### Task 10: SonarQube 集成

**原有不足:** SonarQube 整块功能缺失。

**改进方向:**
1. 添加 HTTP client（resty）
2. 封装 SonarQube API（触发扫描、查询状态）
3. 新增 quality_gate 状态管理
4. MR 创建时自动投递 Asynq 扫描任务

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/sonarqube/`（新建目录）, `backend/internal/model/quality_gate.go`（新建）

---

### Task 11: Quality Gate 强拦截

**原有不足:** 无质量门禁概念。

**改进方向:**
1. MergeMR 中增加门禁检查
2. Force Merge 写入 audit_logs
3. 新建 audit_logs model

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/service/mr.go`, `backend/internal/model/audit_log.go`（新建）

---

### Task 12: Webhook 接收器

**原有不足:** EventBus 只能发不能收。

**改进方向:**
1. 新增 `POST /api/v1/callbacks/sonarqube` 路由
2. 解析 SonarQube payload 更新 quality_gates
3. HMAC 签名校验

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/api/callback.go`（新建）, `backend/internal/service/quality_gate.go`（新建）

---

## Phase 4: 运维能力加固

### Task 13: 结构化日志

**原有不足:** fmt.Println / log.Printf 混用，无日志级别，无结构化字段。

**改进方向:** 统一使用 Go 标准库 `log/slog`，JSON 格式输出。

**推荐 Skills:** `improve-codebase-architecture`

**涉及文件:** `backend/pkg/logger/logger.go`（新建）, 全部 `backend/internal/**/*.go`

---

### Task 14: Rate Limiting

**原有不足:** 无限流机制。Plan 要求登录接口每分钟最多 5 次尝试。

**改进方向:** 使用 gin-contrib/limiter + Redis 令牌桶。

**推荐 Skills:** `brainstorming`

**涉及文件:** `backend/internal/middleware/limiter.go`（新建）, `backend/internal/api/router.go`

---

### Task 15: Redis 缓存落位

**原有不足:** Redis 在 Docker Compose 中运行但代码从未使用。

**改进方向:**
1. 初始化 go-redis 客户端
2. 目录树缓存（TTL 5min）
3. JWT 登出黑名单

**推荐 Skills:** `brainstorming` + `improve-codebase-architecture`

**涉及文件:** `backend/internal/repository/redis.go`（新建）, `backend/internal/service/auth.go`

---

## Skills 配置总览

| Phase | Task | 原有不足 | 主 Skills |
|---|---|---|---|
| P1 | 1. PathResolver | 8处硬编码路径 | `improve-codebase-architecture` |
| P1 | 2. DB注入 | 全局变量，无测试seam | `improve-codebase-architecture` |
| P1 | 3. 角色权重 | 两份定义，隐性耦合 | `improve-codebase-architecture` |
| P1 | 4. 哨兵错误 | 裸字符串，无类型化 | `improve-codebase-architecture` |
| P2 | 5. 成员CRUD | 删改接口缺失 | `brainstorming` + `requesting-code-review` |
| P2 | 6. 软删除 | 15天清理未实现 | `brainstorming` + `systematic-debugging` |
| P2 | 7. 配额监控 | Quota从未enforce | `brainstorming` + `improve-codebase-architecture` |
| P2 | 8. MR冲突检测 | 仅Fast-Forward | `brainstorming` + `improve-codebase-architecture` |
| P3 | 9. Asynq | 异步队列整块缺失 | `brainstorming` + `systematic-debugging` |
| P3 | 10. SonarQube | 集成整块缺失 | `brainstorming` + `improve-codebase-architecture` |
| P3 | 11. Quality Gate | 门禁阻断未实现 | `brainstorming` + `improve-codebase-architecture` |
| P3 | 12. Webhook接收 | 回调接收未实现 | `brainstorming` + `improve-codebase-architecture` |
| P4 | 13. 结构化日志 | fmt/log混用 | `improve-codebase-architecture` |
| P4 | 14. Rate Limit | 无限流 | `brainstorming` |
| P4 | 15. Redis缓存 | Redis闲置 | `brainstorming` + `improve-codebase-architecture` |

---

## 建议执行顺序

```
Phase 1 (必须先做 — 后续改动依赖这些基础设施)
  1 -> 2 -> 3 -> 4
        |
Phase 2 (业务缺失 — 相对独立，可并行)
  5, 6, 7, 8
        |
Phase 3 (Sprint 4 核心 — 依赖 Asynq)
  9 -> 10 -> 11 -> 12
        |
Phase 4 (运维加固 — 可与 P3 并行)
  13, 14, 15
```

**预计总人天:** Phase 1 (3-5天), Phase 2 (4-6天), Phase 3 (5-7天), Phase 4 (2-3天)。总计 14-21 人天。
