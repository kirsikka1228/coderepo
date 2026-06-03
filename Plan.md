## **gitua 平台后端开发计划书 (8周迭代)**

### 🗓️ 整体里程碑时间线

* **Sprint 1 (W1-W2)**：基础设施稳固与云盘文件元数据体系（秒传/断点续传核心）
* **Sprint 2 (W3-W4)**：Git 核心引擎（go-git）与版本控制模块
* **Sprint 3 (W5-W6)**：协同工作流、分支保护与合并请求（MR）状态机
* **Sprint 4 (W7-W8)**：Asynq 异步队列、SonarQube 质量门禁集成与全量测试交付

---

### **Sprint 1：基础设施与云盘元数据引擎 (第 1 - 2 周)**

* **目标**：确立数据库和存储基底，将已有的 MinIO 分块上传与 PostgreSQL `files_metadata` 表及 Redis 状态深度整合，实现秒传和断点续传 API。

#### **详细任务拆分：**

1. **环境与基础框架搭建 (W1)**
* 使用 Docker Compose 调起 PostgreSQL、Redis、MinIO 容器化集群。
* 基于 GORM 建立 `users`, `repositories`, `repository_members` 和 `files_metadata` 实体映射。
* 编写 JWT 鉴权中间件（Access/Refresh Token 双令牌机制）及统一错误处理拦截器。


2. **云盘文件管理与秒传 API 开发 (W2)**
* **秒传接口**：前端上报文件 MD5，后端检索 `idx_files_md5` 索引，若命中则实现秒传逻辑。
* **断点续传升级**：整合已有的分块上传，支持根据 `upload_id` 查询 Redis/DB 记录的已上传切片列表，实现断点续传。
* **目录树检索优化**：开发虚拟目录树查询接口，利用复合索引 `idx_files_lookup` 实现秒级响应 `O(log N)`。


3. **单元测试准备**
* 编写 `users` 业务的单元测试，引入 `testify` 库。



* **本阶段交付物**：用户认证、仓库创建、支持秒传/断点续传的大文件虚拟文件系统 API。

---

### **Sprint 2：Git 核心引擎与版本控制 (第 3 - 4 周)**

* **目标**：引入 `go-git` 库，实现服务器端底层裸仓库（Bare Repo）的高效生命周期管理与版本追溯。

#### **详细任务拆分：**

1. **裸仓库生命周期管理 (W3)**
* 实现创建仓库时，在服务器指定盘符自动初始化底层不带工作区的 `.git` 裸仓库。
* **配额监控服务**：编写定时或钩子触发的容量计算组件，实时监控 `.git` 目录和虚拟文件总大小，对接 `max_quota` 进行超限拦截。
* 实现仓库的“软删除”与定时任务（15天后硬删除清理裸仓库和 MinIO 对象）。


2. **Git 树解析与 Diff 引擎 (W4)**
* 利用 `go-git` 内存或流式解析能力，开发分支列表查询、创建和切换接口。
* 开发 Commit 提交历史树解析接口，支持按时间分页检索。
* **Diff 差异接口**：对比两个 Commit Hash 或分支之间的文件差异，生成标准的补丁数据（为前端 `diff2html` 或 Monaco Diff 提供支持）。



* **本阶段交付物**：完整的 Git 底层操作封装、分支、Commit 历史及代码行级 Diff 接口。

---

### **Sprint 3：协同流与合并请求 (MR) 状态机 (第 5 - 6 周)**

* **目标**：构建仓库团队协同矩阵，开发复杂的合并请求（MR）冲突检测与分支准入拦截器。

#### **详细任务拆分：**

1. **轻量级 RBAC 权限矩阵 (W5)**
* 在 Gin 中间件中封装高频 RBAC 拦截器，基于 `(user_id, repository_id)` 联合索引瞬间判定用户权限角色（Owner/Maintainer/Developer/Reporter）。
* 开发成员邀请、角色修改及权限回收接口。


2. **合并请求 (MR) 与分支保护 (W6)**
* **分支保护接口**：实现 `branch_protection_rules` 的增删改查，支持锁定默认分支（禁止 Force Push）。
* **MR 创建与冲突检测**：开发者提交 MR 时，后端通过 `go-git` 模拟三方合并（Three-way merge），自动计算是否存在代码冲突，并初始化 `merge_requests` 状态为 `open`。
* 开发 Web IDE 在线编辑文件的实时 Commit 提交接口（包含乐观锁防冲突校验）。



* **本阶段交付物**：成员管理、分支保护配置、合并请求创建及自动冲突检测引擎。

---

### **Sprint 4：SonarQube 集成与全量测试交付 (第 7 - 8 周)**

* **目标**：引入 `Asynq` 任务队列处理耗时扫描，打通 SonarQube Webhook 回调，实施代码质量门禁阻断，完成全量自动化测试落地。

#### **详细任务拆分：**

1. **Asynq 异步队列与 SonarQube 对接 (W7)**
* 初始化 `Asynq` 队列（基于 Redis），封装 SonarQube Scanner 扫描调度任务。
* 当 MR 创建或手动触发时，投递任务至队列，异步调用 SonarQube API 开启项目静态分析，并将 MR 状态更新为 `scanning`。
* **Webhook 接收器**：编写公开的路由 Handler，接收 SonarQube 扫描完毕的 JSON 回调，解析其质量门禁结果（Pass/Fail），更新 `quality_gate_status`。


2. **质量门禁强拦截与强制合并 (W8)**
* **合并拦截逻辑**：在物理 Merge 接口处加入强制校验：若对应分支开启保护且 MR 的 `quality_gate_status` 为 `fail`，则严格锁定并返回 `403`。
* 实现高级别用户（Maintainer+）的“强制合并（Force Merge）”降级策略，并在 `audit_logs` 审计表记录留痕。


3. **测试架构全面落地与打桩 (W8 后半周)**
* 利用 `sqlmock` 覆盖 DAO 层复杂事务逻辑测试。
* 利用 `httptest` 和 `GoMock` 对路由中间件、MinIO 对象操作进行全量接口级和单元级打桩测试（对应 `test/` 目录规范）。



* **本阶段交付物**：异步扫描流水线、质量门禁拦截系统、系统级 Mock/集成测试脚本、全套后端代码交付。

---

### ⚠️ 后端开发核心风险与应对策略

1. **风险：`go-git` 内存溢出风险**
* *原因*：在解析超大 Commit 差异或大文件时，纯 Go 的内存解析可能导致 OOM。
* *应对*：限制 Web 端允许 Diff 的单文件大小（如最大 5MB），对于超大文件在 API 层直接返回“文件过大，请在本地使用 git client 查看差异”。


2. **风险：SonarQube Webhook 回调丢失/超时**
* *原因*：因网络波动或 SonarQube 服务器高负载，导致系统无法接收到扫描成功的 JSON 通知，导致 MR 永远卡在 `scanning`。
* *应对*：在 Asynq 中建立一个延迟队列任务（或兜底定时任务），若发送扫描请求 10 分钟后仍未收到 Webhook 回调，自动主动轮询 SonarQube 状态 API 进行状态同步。