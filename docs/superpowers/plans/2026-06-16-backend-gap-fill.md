# Backend Gap Fill Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fill 12 identified backend feature gaps, organized in three phases by effort-to-impact ratio.

**Architecture:** Follow existing Go/Gin/GORM patterns. Service methods go in `internal/service/`, handlers in `internal/api/`, routes in `internal/api/router.go`. New models go in `internal/model/`. Interfaces defined in handler files (consumer-side contracts). Sentinel errors from `pkg/errors`.

**Tech Stack:** Go 1.23, Gin, GORM, go-git, MinIO, Asynq

---

## Phase 1: Route Wiring (3 orphaned handlers)

Handlers already exist, just need route registration. Pure wiring, zero new code.

### Task 1.1: Register ListRepositoriesHandler route

**Files:** Modify: `D:\gitua\backend\internal\api\router.go`

- [ ] Add `repoGroup.GET("", repoHandler.ListRepositoriesHandler)` — no RBAC middleware (public-ish list of user's own repos). Place after `POST ""` create route.

### Task 1.2: Register MergeMRHandler route

**Files:** Modify: `D:\gitua\backend\internal\api\router.go`

- [ ] Add `repoGroup.POST("/:id/mrs/:mr_id/merge", middleware.RequireRepoRole("maintainer"), mrHandler.MergeMRHandler)`

### Task 1.3: Register GetRepoByNameHandler route

**Files:** Modify: `D:\gitua\backend\internal\api\router.go`

- [ ] Add `repoGroup.GET("/lookup", repoHandler.GetRepoByNameHandler)` — uses query params `?owner=&name=` so route is `/repositories/lookup`

---

## Phase 2: Core Gaps (existing models, new service+handler methods)

### Task 2.1: File Move

**Files:**
- Modify: `D:\gitua\backend\internal\service\file.go` — add `MoveFile(ctx, repoID, fileID, newPath, userID)`
- Modify: `D:\gitua\backend\internal\api\file.go` — add `MoveFileHandler`, register route
- Modify: `D:\gitua\backend\internal\api\router.go` — `PUT /:id/files/:file_id/move`

- [ ] Add `MoveFile` to `FileService`: validate write access, update `file_path` on the metadata record
- [ ] Add `MoveFileHandler` to `FileHandler`: parse `{new_path}` from JSON body, delegate to service
- [ ] Register route in `router.go` with `RequireRepoRole("developer")`

### Task 2.2: User Profile Update

**Files:**
- Modify: `D:\gitua\backend\internal\service\auth.go` — add `UpdateProfile(ctx, userID, req)`
- Modify: `D:\gitua\backend\internal\api\auth.go` — add `UpdateProfileHandler`
- Modify: `D:\gitua\backend\internal\api\router.go` — `PUT /users/profile`

- [ ] Add `UpdateProfileReq{ Nickname, AvatarURL }` to `service/auth.go`
- [ ] Implement `UpdateProfile`: update `nickname` and `avatar_url` on the user record
- [ ] Add handler in `api/auth.go`, register route under `userProtectedGroup`

### Task 2.3: Branch Rename

**Files:**
- Modify: `D:\gitua\backend\internal\service\repo.go` — add `RenameBranch(ctx, repoID, oldName, newName)`
- Modify: `D:\gitua\backend\internal\api\repo.go` — add `RenameBranchHandler` + update interface
- Modify: `D:\gitua\backend\internal\api\router.go` — `PUT /:id/branches/:branch_name`

- [ ] Implement `RenameBranch`: open repo, get the ref, create new ref with same hash, delete old ref, prevent renaming HEAD
- [ ] Add handler, register route with `RequireRepoRole("maintainer")`

### Task 2.4: Commit Files List

**Files:**
- Modify: `D:\gitua\backend\internal\service\repo.go` — add `GetCommitFiles(ctx, repoID, hash)`
- Modify: `D:\gitua\backend\internal\api\repo.go` — add `GetCommitFilesHandler` + update interface
- Modify: `D:\gitua\backend\internal\api\router.go` — `GET /:id/commits/:hash/files`

- [ ] Implement `GetCommitFiles`: resolve commit by hash, read tree entries, return file list with status (added/modified/deleted) by comparing with parent
- [ ] Add handler with `RequireRepoRole("reporter")`

### Task 2.5: Default Branch Configuration

**Files:**
- Modify: `D:\gitua\backend\internal\service\repo.go` — add `SetDefaultBranch(ctx, repoID, branchName)` + `GetDefaultBranch(ctx, repoID)`
- Modify: `D:\gitua\backend\internal\api\repo.go` — add `SetDefaultBranchHandler`, `GetDefaultBranchHandler` + update interface
- Modify: `D:\gitua\backend\internal\api\router.go` — `PUT /:id/default-branch`, `GET /:id/default-branch`

- [ ] Implement `SetDefaultBranch`: validate branch exists, update the HEAD symbolic reference in the bare repo
- [ ] Implement `GetDefaultBranch`: read HEAD reference, return branch name
- [ ] Add handlers, register routes with `RequireRepoRole("maintainer")` for set, `RequireRepoRole("reporter")` for get

---

## Phase 3: New Features (new models/tables)

### Task 3.1: Repository Star

**Files:**
- Create: `D:\gitua\backend\internal\model\star.go` — `Star{ ID, UserID, RepoID, CreatedAt }`
- Modify: `D:\gitua\backend\internal\repository\db.go` — add `Star` to AutoMigrate
- Modify: `D:\gitua\backend\internal\service\repo.go` — add `StarRepo(ctx, userID, repoID)`, `UnstarRepo`, `IsStarred`, `ListStarredRepos`
- Modify: `D:\gitua\backend\internal\api\repo.go` — add handler methods
- Modify: `D:\gitua\backend\internal\api\router.go` — `POST/DELETE /:id/star`, `GET /users/stars`

- [ ] Create `star.go` model with unique index on `(user_id, repository_id)`
- [ ] AutoMigrate in db.go
- [ ] Implement star/unstar/list service methods
- [ ] Register routes

### Task 3.2: SonarQube Issue Details

**Files:**
- Modify: `D:\gitua\backend\internal\sonarqube\client.go` — add `GetIssues(projectKey)` method + response types
- Create: `D:\gitua\backend\internal\service\sonarqube.go` — thin service wrapping client, filtering by repo's project key
- Modify: `D:\gitua\backend\internal\api\router.go` — `GET /:id/sonarqube/issues` + new handler file
- Create: `D:\gitua\backend\internal\api\sonarqube.go` — handler

- [ ] Add `GetIssues` calling SonarQube `GET /api/issues/search?projectKeys=...`
- [ ] Create repo-level `GET /:id/sonarqube/issues` endpoint returning bug/vulnerability/code_smell counts and list

### Task 3.3: Batch ZIP Download

**Files:**
- Modify: `D:\gitua\backend\internal\service\file.go` — add `DownloadFilesAsZip(ctx, repoID, fileIDs[])`
- Modify: `D:\gitua\backend\internal\api\file.go` — add `DownloadZipHandler`
- Modify: `D:\gitua\backend\internal\api\router.go` — `POST /:id/files/download-zip`

- [ ] Stream ZIP using `archive/zip` + MinIO GetObject pipe, writing to `c.Stream()`
- [ ] POST body accepts `{ file_ids: [...] }`, returns `application/zip`

### Task 3.4: Per-Repo SonarQube Configuration

**Files:**
- Create: `D:\gitua\backend\internal\model\repo_sonarqube.go` — `RepoSonarQube{ ID, RepoID, BaseURL, ProjectKey, AuthToken }`
- Modify: `D:\gitua\backend\internal\repository\db.go` — AutoMigrate
- Modify: `D:\gitua\backend\internal\task\handlers.go` — use per-repo config, fall back to global
- Modify: `D:\gitua\backend\internal\api\router.go` — `PUT/GET /:id/sonarqube-config`

- [ ] New model with per-repo SonarQube override
- [ ] CRUD handler + service
- [ ] Update `HandleSonarScan` to check per-repo config first
