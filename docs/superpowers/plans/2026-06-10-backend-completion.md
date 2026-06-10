# gitua Backend Completion Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Close the gaps identified in the backend code review — complete the SonarQube quality gate pipeline, Asynq task handlers, file management APIs, and remaining feature modules to achieve full coverage of the Development Document requirements.

**Architecture:** Follow the existing layered pattern: `api/` (Gin handlers) → `service/` (business logic) → `repository/` (DB/MinIO). New features extend existing services where possible; new modules get their own handler/service/model triplet. All async work flows through Asynq (Redis-backed task queue). Quality gate enforcement is wired into the MR merge path.

**Tech Stack:** Go 1.23, Gin, GORM + PostgreSQL, go-git, MinIO (minio-go v7), Asynq (hibiken/asynq), Redis, SonarQube API

---

## Module Dependency Order

```
Bug Fixes (M1)
  +-> Asynq Handlers (M2)
        +-> SonarQube Pipeline (M3)
              +-> MR Quality Gate (M4)
  +-> File Management (M5)
  +-> Git Branch Ops (M6)
  +-> Repo Settings (M7)
  +-> JWT Refresh (M8)
  +-> Web IDE (M9)
Integration Testing (M10)
```

---

## Module 1: Bug Fixes and Code Quality

**Skills:** `systematic-debugging` (bugs), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/middleware/limiter.go`
- Modify: `backend/internal/service/release.go`
- Modify: `backend/internal/api/callback.go`

### Task 1.1: Fix duplicate `init()` in RateLimiter

- [ ] Remove the second identical `init()` block in `backend/internal/middleware/limiter.go`. The file has two duplicate `init()` goroutine cleanup functions — keep only the first, delete the second.
- [ ] Run: `go vet ./internal/middleware/` — expected: no errors
- [ ] Run: `go test ./internal/middleware/ -v` — expected: all pass

### Task 1.2: Fix Release path hardcoding

- [ ] In `backend/internal/service/release.go`, change the struct and constructor to accept `*repository.RepoPathResolver`:
  ```go
  type ReleaseService struct {
      DB           repository.DBStore
      PathResolver *repository.RepoPathResolver
  }
  func NewReleaseService(db repository.DBStore, pr *repository.RepoPathResolver) *ReleaseService {
      return &ReleaseService{DB: db, PathResolver: pr}
  }
  ```
- [ ] Replace hardcoded path in `CreateRelease`: change `filepath.Join("./data/repos", ...)` to `s.PathResolver.ResolveDiskPath(repo.OwnerID, repo.Name)`
- [ ] In `main.go`, update: `ReleaseSvc: service.NewReleaseService(dbStore, pathResolver)`
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 1.3: Fix SonarQube callback handler query

- [ ] In `backend/internal/api/callback.go`, the query hardcodes `repository_id = 0`. Replace with proper MR lookup:
  ```go
  gateStatus := "pass"
  if qg, ok := payload.QualityGate["status"].(string); ok && qg != "OK" {
      gateStatus = "fail"
  }
  result := repository.DB.Model(&model.MergeRequest{}).
      Where("quality_gate_status = ?", "scanning").
      Update("quality_gate_status", gateStatus)
  ```
- [ ] Run: `go build ./internal/api/` — expected: compiles

### Task 1.4: Commit

```bash
git add backend/internal/middleware/limiter.go backend/internal/service/release.go backend/internal/api/callback.go backend/cmd/server/main.go
git commit -m "fix: remove duplicate init(), use PathResolver in Release, fix callback MR query"
```

---

## Module 2: Asynq Task Handlers and Scheduling

**Skills:** `brainstorming` (handler design), `improve-codebase-architecture` (wiring pattern), `requesting-code-review` (after completion)

**Files:**
- Create: `backend/internal/task/handlers.go`
- Modify: `backend/internal/task/server.go`
- Create: `backend/internal/task/scheduler.go`
- Modify: `backend/cmd/server/main.go`

### Task 2.1: Implement orphan file cleanup and repo purge handlers

- [ ] Create `backend/internal/task/handlers.go` with `HandleOrphanCleanup` and `HandleRepoPurge`:
  - `HandleOrphanCleanup`: queries `FileMetadata` with `status='uploading' AND updated_at < 24h ago`, calls `AbortMultipartUpload` on MinIO, then soft-deletes the metadata records
  - `HandleRepoPurge`: accepts `RepoPurgePayload` with `RetentionDays`, delegates to `RepoService.PurgeExpiredRepositories` via a package-level callback
- [ ] Run: `go build ./internal/task/` — expected: compiles

### Task 2.2: Register handlers in server and create scheduler

- [ ] In `backend/internal/task/server.go`, add `RegisterAllHandlers()` method that wires:
  - `TypeOrphanCleanup` → `HandleOrphanCleanup`
  - `TypeRepoPurge` → `HandleRepoPurge`
  - `TypeSonarScan` → `HandleSonarScan` (stub for M3)
- [ ] Create `backend/internal/task/scheduler.go` with a `Scheduler` struct wrapping `asynq.Scheduler`. Register:
  - Orphan cleanup: `@every 1h`
  - Repo purge: `0 3 * * *` (daily at 3am)
  - Scan timeout checker: `@every 5m`
- [ ] Run: `go build ./internal/task/` — expected: compiles

### Task 2.3: Wire in main.go

- [ ] After `taskServer.Start()` in `main.go`, add:
  ```go
  taskServer.RegisterAllHandlers()
  taskScheduler := task.NewScheduler(taskClient)
  taskScheduler.Start()
  ```
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 2.4: Commit

```bash
git add backend/internal/task/handlers.go backend/internal/task/server.go backend/internal/task/scheduler.go backend/cmd/server/main.go
git commit -m "feat: add Asynq task handlers (orphan cleanup, repo purge) and periodic scheduler"
```

---

## Module 3: SonarQube Quality Gate Pipeline

**Skills:** `spec` (pipeline design), `brainstorming` (trigger points), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/task/handlers.go` (add HandleSonarScan)
- Modify: `backend/internal/service/mr.go` (trigger scan on MR create)
- Modify: `backend/internal/sonarqube/client.go` (add API methods)
- Modify: `backend/internal/api/callback.go` (proper quality gate update)

### Task 3.1: Add SonarQube API methods

- [ ] Extend `backend/internal/sonarqube/client.go` with:
  - `TriggerScan(ctx, projectKey, branch) (*TriggerScanResponse, error)` — POST to `/api/ce/submit`
  - `GetQualityGateStatus(ctx, projectKey) (*QualityGateStatusResponse, error)` — GET `/api/qualitygates/project_status`
- [ ] Run: `go build ./internal/sonarqube/` — expected: compiles

### Task 3.2: Implement HandleSonarScan

- [ ] In `backend/internal/task/handlers.go`, add `HandleSonarScan`:
  - Parse `SonarScanPayload` (RepoID, MRID, ProjectKey)
  - Create SonarQube client from config
  - Trigger scan, update MR `quality_gate_status` to `"scanning"`
  - On failure: update status to `"error"`
- [ ] Run: `go build ./internal/task/` — expected: compiles

### Task 3.3: Trigger scan on MR creation

- [ ] In `backend/internal/service/mr.go`, after `CreateMergeRequest` saves the MR:
  - Enqueue `TypeSonarScan` with `SonarScanPayload{RepoID, MRID, "gitua:repo:<id>"}`
  - Use `asynq.MaxRetry(3)` for retries
  - Log but don't fail MR creation if enqueue fails
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 3.4: Add scan timeout poller

- [ ] Add `HandleScanTimeoutCheck` to `handlers.go`:
  - Find MRs with `quality_gate_status='scanning'` stuck > 10 minutes
  - Poll SonarQube `GetQualityGateStatus` for each
  - Update MR status to `"pass"` or `"fail"`
- [ ] Register in scheduler: `@every 5m` as `"sonar:scan:timeout_check"`
- [ ] Run: `go build ./internal/task/` — expected: compiles

### Task 3.5: Commit

```bash
git add -A backend/internal/task/ backend/internal/sonarqube/ backend/internal/service/mr.go backend/internal/api/callback.go
git commit -m "feat: complete SonarQube quality gate pipeline — trigger, webhook, timeout poller"
```

---

## Module 4: MR Quality Gate Enforcement and Audit Log

**Skills:** `brainstorming` (force merge design), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/service/mr.go` (quality gate check + force merge)
- Create: `backend/internal/model/audit_log.go`
- Create: `backend/internal/service/audit.go`
- Modify: `backend/internal/repository/db.go` (add AutoMigrate entry)
- Modify: `backend/internal/api/mr.go` (force merge handler)
- Modify: `backend/internal/api/router.go` (force merge route)

### Task 4.1: Add quality gate check to MergeMR

- [ ] In `backend/internal/service/mr.go`, in `MergeMR`, before the transaction:
  - Check if target branch has `BranchProtection` with `RequireQualityGate = true`
  - If `mr.QualityGateStatus == "fail"`: return `ErrForbidden` with "quality gate failed — use force merge"
  - If `mr.QualityGateStatus == "scanning"`: return `ErrForbidden` with "scan in progress"
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 4.2: Add `require_quality_gate` to BranchProtection model

- [ ] Add field to `BranchProtection`: `RequireQualityGate bool` with default `true`
- [ ] Add field to `SetProtectionReq`: `RequireQualityGate *bool` (pointer for optional update)
- [ ] Update `UpsertBranchProtection` to handle the new field
- [ ] Run: `go build ./internal/model/ ./internal/service/` — expected: compiles

### Task 4.3: Implement Force Merge

- [ ] Add `ForceMergeMR(ctx, repoID, mrID, userID, reason)` to `MRService`:
  - Verify user role ≥ Maintainer
  - Record `AuditLog("force_merge", ...)`
  - Execute `MergeMR` (which now checks QC — bypass logic should skip QC for force merge)
- [ ] Add `ForceMergeMRHandler` in `api/mr.go` — POST with `{reason}` body
- [ ] Add route: `POST /:id/mrs/:mr_id/force-merge` requiring `maintainer` role
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 4.4: Create audit log model and service

- [ ] Create `backend/internal/model/audit_log.go`: table `audit_logs` with `RepositoryID`, `UserID`, `Action`, `Detail`, `CreatedAt`
- [ ] Create `backend/internal/service/audit.go`: simple `AuditLog(ctx, repoID, userID, action, detail)` function
- [ ] Add `&model.AuditLog{}` to `AutoMigrate` in `repository/db.go`
- [ ] Run: `go build ./internal/...` — expected: compiles

### Task 4.5: Commit

```bash
git add -A backend/internal/service/mr.go backend/internal/service/audit.go backend/internal/model/audit_log.go backend/internal/model/mr.go backend/internal/api/mr.go backend/internal/api/router.go backend/internal/repository/db.go
git commit -m "feat: MR quality gate enforcement, force merge with audit logging"
```

---

## Module 5: File Management API

**Skills:** `brainstorming` (API design), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/service/file.go` (add CRUD logic)
- Modify: `backend/internal/api/file.go` (add CRUD handlers)
- Modify: `backend/internal/api/router.go` (add routes)

### Task 5.1: Add file/directory CRUD to FileService

- [ ] Add methods to `backend/internal/service/file.go`:
  - `CreateDir(ctx, repoID, branch, dirPath, dirName, userID)` — creates a directory metadata entry
  - `DeleteFile(ctx, repoID, fileID, userID)` — soft-deletes a file/dir metadata entry
  - `RenameFile(ctx, repoID, fileID, newName, userID)` — updates `file_name`
  - `DownloadFile(ctx, repoID, fileID, userID)` — returns MinIO `GetObject` reader + filename
  - Each method calls `CheckRepositoryWriteAccess` for authorization
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 5.2: Add handler endpoints and routes

- [ ] Add handlers in `api/file.go`: `CreateDirHandler`, `DeleteFileHandler`, `RenameFileHandler`, `DownloadFileHandler`
- [ ] Add routes:
  - `POST /:id/dirs` (developer)
  - `DELETE /:id/files/:file_id` (developer)
  - `PUT /:id/files/:file_id/rename` (developer)
  - `GET /:id/files/:file_id/download` (reporter)
- [ ] Update `FileServiceInterface` to include new methods
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 5.3: Commit

```bash
git add -A backend/internal/api/file.go backend/internal/service/file.go backend/internal/api/router.go
git commit -m "feat: add file CRUD endpoints (create dir, delete, rename, download)"
```

---

## Module 6: Git Branch Operations

**Skills:** `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/service/repo.go` (add branch CRUD)
- Modify: `backend/internal/api/repo.go` (add handlers)
- Modify: `backend/internal/api/router.go` (add routes)

### Task 6.1: Add branch create/delete to RepoService

- [ ] Add `CreateBranch(ctx, repoID, branchName, baseRef)` — resolves baseRef to hash, creates ref
- [ ] Add `DeleteBranch(ctx, repoID, branchName)` — prevents deleting HEAD/default branch
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 6.2: Add handlers and routes

- [ ] Update `RepoServiceInterface`: add `CreateBranch`, `DeleteBranch`
- [ ] Add handlers: `CreateBranchHandler`, `DeleteBranchHandler`
- [ ] Add routes: `POST /:id/branches` (developer), `DELETE /:id/branches/:name` (maintainer)
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 6.3: Commit

```bash
git add -A backend/internal/service/repo.go backend/internal/api/repo.go backend/internal/api/router.go
git commit -m "feat: add branch create and delete operations"
```

---

## Module 7: Repository Settings API

**Skills:** `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/service/repo.go` (add update)
- Modify: `backend/internal/api/repo.go` (add handler)
- Modify: `backend/internal/api/router.go` (add route)

### Task 7.1: Add repo update

- [ ] Add `UpdateRepository(ctx, repoID, userID, UpdateRepoReq)` — owner-only, updates description/is_private
- [ ] Add `UpdateRepoReq` with `Description *string` and `IsPrivate *bool` (pointers for partial update)
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 7.2: Add handler and route

- [ ] Add `UpdateRepoHandler` in `api/repo.go`
- [ ] Add route: `PUT /:id` (owner)
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 7.3: Commit

```bash
git add -A backend/internal/service/repo.go backend/internal/api/repo.go backend/internal/api/router.go
git commit -m "feat: add repository settings update endpoint"
```

---

## Module 8: JWT Refresh Token

**Skills:** `brainstorming` (token rotation), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/config/config.go` (add refresh expiry)
- Modify: `backend/internal/service/auth.go` (add refresh logic)
- Modify: `backend/internal/api/auth.go` (add refresh handler)
- Modify: `backend/internal/api/router.go` (add route)

### Task 8.1: Add refresh token generation and validation

- [ ] Add `RefreshExpireDays` to `JWTConfig` (default 7)
- [ ] Update `LoginResp` to include `RefreshToken` and return a refresh JWT with issuer `"gitua-refresh"` and 7-day expiry
- [ ] Add `RefreshToken(ctx, refreshTokenStr)` method: validates refresh JWT, re-issues access + refresh pair
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 8.2: Add handler and route

- [ ] Add `RefreshHandler` in `api/auth.go`
- [ ] Add route: `POST /auth/refresh` (public, with rate limit)
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 8.3: Commit

```bash
git add -A backend/internal/config/config.go backend/internal/service/auth.go backend/internal/api/auth.go backend/internal/api/router.go
git commit -m "feat: add JWT refresh token with 7-day expiry"
```

---

## Module 9: Web IDE Online Editing

**Skills:** `brainstorming` (optimistic locking), `requesting-code-review` (after completion)

**Files:**
- Modify: `backend/internal/service/repo.go` (add CommitFile)
- Modify: `backend/internal/api/repo.go` (add handler)
- Modify: `backend/internal/api/router.go` (add route)

### Task 9.1: Add CommitFile with optimistic locking

- [ ] Add `CommitFile(ctx, repoID, userID, CommitFileReq)` to `RepoService`:
  - `CommitFileReq`: Branch, FilePath, Content, Message, BaseHash
  - Verify branch HEAD hash equals BaseHash (optimistic lock — returns `ErrConflict` if mismatch)
  - Use go-git worktree to write, stage, and commit the file
- [ ] Run: `go build ./internal/service/` — expected: compiles

### Task 9.2: Add handler and route

- [ ] Add `CommitFileHandler` in `api/repo.go`
- [ ] Add route: `POST /:id/commit` (developer)
- [ ] Run: `go build ./cmd/server/` — expected: compiles

### Task 9.3: Commit

```bash
git add -A backend/internal/service/repo.go backend/internal/api/repo.go backend/internal/api/router.go
git commit -m "feat: add Web IDE file commit with optimistic locking"
```

---

## Module 10: Integration Testing

**Skills:** `requesting-code-review` (final review)

**Files:**
- Create: `backend/test/integration/sonarqube_quality_gate_e2e_test.go`
- Create: `backend/test/integration/file_crud_e2e_test.go`
- Create: `backend/test/integration/branch_ops_e2e_test.go`

### Task 10.1: Quality gate E2E

- [ ] Test: create repo → configure branch protection with `require_quality_gate=true` → create MR with `quality_gate_status=fail` → MergeMR returns 403 → ForceMergeMR (maintainer) succeeds → verify audit log entry

### Task 10.2: File CRUD E2E

- [ ] Test: create directory → list tree → verify present; upload file → rename → download → verify content; delete file → list tree → verify absent

### Task 10.3: Branch ops E2E

- [ ] Test: create branch from HEAD → list branches → verify present; delete branch → verify absent; attempt delete default branch → verify 403

### Task 10.4: Final commit

```bash
git add -A backend/test/integration/
git commit -m "test: add integration tests for quality gate, file CRUD, branch operations"
```

---

## Coverage Summary

| Module | Priority | Skills | Estimated Tasks |
|---|---|---|---|
| M1: Bug Fixes | P0 | systematic-debugging | 4 |
| M2: Asynq Handlers | P0 | brainstorming, improve-codebase-architecture | 4 |
| M3: SonarQube Pipeline | P0 | spec, brainstorming | 5 |
| M4: MR Quality Gate + Audit | P1 | brainstorming | 5 |
| M5: File Management API | P1 | brainstorming | 3 |
| M6: Git Branch Operations | P1 | — | 3 |
| M7: Repo Settings API | P2 | — | 3 |
| M8: JWT Refresh Token | P2 | brainstorming | 3 |
| M9: Web IDE Editing | P2 | brainstorming | 3 |
| M10: Integration Testing | P2 | requesting-code-review | 4 |

**Total:** 10 modules, 37 tasks

**Not in scope (require separate infrastructure work):**
- Office document preview conversion (libreoffice/unoconv dependency)
- Audio/video streaming endpoints
- ZIP batch download
- Deploy keys (low priority per spec)
- Frontend changes for new endpoints
