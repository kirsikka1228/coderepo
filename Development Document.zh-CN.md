# **开发文档**

### **目录**


- [1. 项目概述](#1-项目概述)
- [2. 需求分析](#2-需求分析)
    - [2_1. 功能需求](#2_1-功能需求)
    - [2_2. 界面需求](#2_2-界面需求)
    - [2_3. 角色与权限模型 (RBAC)](#2_3-角色与权限模型-rbac)
    - [2_4. 非功能性需求](#2_4-非功能性需求)
    - [2_5. 核心业务规则与异常流](#2_5-核心业务规则与异常流)
- [3. 概要设计](#3-概要设计)
    - [3_1. 总体架构设计](#3_1-总体架构设计)
    - [3_2. 核心模块划分](#3_2-核心模块划分)
    - [3_3. 目录架构](#3_3-目录架构)
    - [3_4. 核心时序与数据流转设计](#3_4-核心时序与数据流转设计)
    - [3_5. 测试架构与自动化流水线设计](#3_5-测试架构与自动化流水线设计)
- [4. 数据库设计](#4-数据库设计)

---

## **1. 项目概述**

**gitua** 是一个面向开发者和普通用户的在线代码与文件托管平台，类似于轻量级的 Git 仓库管理系统。平台支持用户通过邮箱注册登录，并基于 JWT 进行安全的身份认证与会话管理。

核心功能围绕仓库、文件、预览和代码质量四大模块展开：

- **仓库管理**：用户可以创建公开或私有仓库，管理分支、查看提交历史，并设置仓库权限与协作者。

- **文件管理**：支持通过拖拽、文件选择器等方式上传文件和文件夹，大文件采用分块上传并支持断点续传。用户可在仓库内进行目录/文件的创建、重命名、移动和删除操作，支持单文件下载或批量打包为 ZIP 下载。

- **在线预览**：提供丰富的预览能力，包括语法高亮的文本/代码预览、图片缩放预览、PDF 分页预览，以及音视频播放和 Office 文档预览（转换为 PDF/HTML）。同时左侧目录树支持折叠/展开，方便浏览仓库结构。

- **代码质量**：平台内置与 SonarQube 的深度集成，用户可以一键触发代码质量分析，查看质量门禁（通过/失败）、Bug 数量、漏洞、代码异味等指标。分析结果会直接展示在仓库界面中，并支持在合并请求时自动检测代码质量，作为合并的前置条件。

平台采用前后端分离架构，后端提供 RESTful API，前端实现响应式界面。通过合理的设计，旨在为个人开发者、团队协作及小型企业提供一套易用、高效、可扩展的代码与文件管理解决方案，并借助 SonarQube 帮助用户持续提升代码质量。

## **2. 需求分析**

### **2_1. 功能需求**

| **功能模块** | **功能** | **描述** | **优先级** |
|:---:|---|---|:---:|
| **用户** | 注册 | 使用邮箱注册 | 高 |
| | 登录 | 使用密码或邮箱验证登录 | 高 |
| | 认证 | 基于JWT的会话管理以保护API | 高 |
| | 个人资料管理 | 更新头像、昵称等 | 中 |
| | 仓库权限 | 设置仓库可见性（公开/私有）并管理协作者 | 高 |
| **仓库** | 创建仓库 | 使用名称、描述、可见性创建仓库 | 高 |
| | 仓库列表 | 列出拥有的、贡献的、标星的仓库，支持分页和搜索 | 高 |
| | 仓库设置 | 修改描述、可见性、删除仓库 | 中 |
| | 分支管理 | 创建/切换/删除分支（Git风格） | 低（可选） |
| | 提交历史 | 显示提交记录，每个提交的更改文件列表 | 中 |
| **文件** | 上传（拖拽&文件夹） | 从本地机器拖拽文件/文件夹上传 | 高 |
| | 上传（文件选择器） | 通过系统文件选择器上传，支持多选 | 高 |
| | 分块上传 | 自动将大文件分割成块，支持断点续传 | 中 |
| | 目录管理 | 在仓库内创建、重命名、删除目录 | 高 |
| | 文件管理 | 重命名、移动、删除文件 | 高 |
| | 文件元数据 | 存储文件大小、MIME类型、上传者、上传时间、最后修改时间 | 高 |
| | 下载 | 下载单个文件；可选下载多个文件或整个目录为ZIP存档 | 高（单个文件）/ 中（批量） |
| **预览** | 文本/代码预览 | 基于扩展名的语法高亮，行号 | 高 |
| | 图像预览 | 内联显示图像，支持缩放 | 高 |
| | PDF预览 | 嵌入PDF.js查看器，支持分页、缩放、下载 | 高 |
| | Office文档预览 | 将Word/Excel/PPT转换为PDF或HTML预览 | 中 |
| | 音频/视频播放 | 内置播放器支持常见格式（MP4, MP3, WebM） | 中 |
| | 目录树 | 在左侧显示仓库文件夹结构，支持折叠/展开 | 高 |
| | 差异比较 | 显示文本文件两个版本之间的差异 | 低（可选） |
| **代码质量** | SonarQube 集成配置	| 为仓库配置 SonarQube 服务地址、项目Key、认证Token | 中 |
| | 手动触发代码分析 | 用户点击按钮，通过 API 或 CI 触发 SonarQube 扫描 | 高 |
| | 自动触发分析 | 推送代码或创建合并请求时自动触发扫描 | 高 |
| | 质量门禁展示 | 在仓库首页显示质量门禁状态（通过/失败）及趋势图 | 高 |
| | 代码问题详情查看 | 展示 Bug、漏洞、代码异味的数量和列表，支持跳转到 SonarQube | 中 |
| | 合并请求质量检查 | 将质量门禁结果作为合并请求的合并条件之一，失败时阻止合并 | 高 |
| | Webhook 事件接收 | 接收 SonarQube 扫描完成的回调，更新本地分析结果 | 中 |

**Git 管理**

| **功能模块** | **功能点** | **详细描述** | **优先级** |
|:---:|---|---|:---:|
| **底层管理** | 裸仓库 (Bare Repo) | 创建仓库时在服务器后端初始化一个不含工作区的裸仓库，统一管理 Git 对象 | 高 |
| | 存储配额监控 | 实时计算 `.git` 目录大小，防止单个仓库无限膨胀导致磁盘耗尽 | 中 |
| **分支管理** | 灵活分支操作 | 支持基于特定 Commit、Tag 或现有分支创建新分支，并支持分支重命名 | 高 |
| | 默认分支策略 | 允许用户自定义默认分支（如 `main`）；在删除分支时禁止删除默认分支 | 中 |
| | **分支保护 (Protected Branches)** | 允许设置保护规则：禁止强制推送 (Force Push) 或限制特定人员才有权推送代码 | 高 |
| **版本追溯** | Commit 详情查看 | 点击提交哈希可查看该次提交的所有文件变更、作者、日期及详细 Message | 高 |
| | **差异对比 (Diff)** | 实现行级别的差异展示（Side-by-side 或 Inline 视图），支持文本高亮 | 高 |
| | 操作审计 (Audit Log) | 记录所有通过 Git 协议或网页端进行的 Push、Delete、Merge 等敏感行为 | 中 |
| **工作流支持** | 合并请求 (MR/PR) | 支持从源分支向目标分支发起合并申请，自动计算是否存在冲突 | 高 |
| | **代码质量准入** | **强制性要求**：Merge 前必须通过 SonarQube 设置的 Quality Gate，否则锁定合并按钮 | 高 |
| | Web IDE 在线编辑 | 支持在浏览器直接修改文件代码并创建一个新的 Commit 提交到指定分支 | 中 |
| **外部集成** | Webhooks | 当仓库发生 `push`、`merge` 或 `tag_push` 时，向配置的外部服务器发送 JSON 格式的通知 | 中 |
| | 部署密钥 (Deploy Keys) | 允许用户配置只读或读写权限的 SSH/HTTP Key，用于自动化脚本拉取代码 | 低 |

### **2_2. 界面需求**

前端界面需遵循“现代化、响应式、高可用”的设计原则，确保在不同分辨率的屏幕下均有良好的交互体验。以下是核心页面的界面需求：

|        **页面/视图**         | **关键界面元素**                                             | **交互描述**                                                 | **优先级** |
| :--------------------------: | ------------------------------------------------------------ | ------------------------------------------------------------ | :--------: |
|       **登录/注册页**        | 表单、验证提示、切换按钮                                     | 简洁的居中卡片式设计；支持回车快速提交；表单级与字段级实时错误校验。 |     高     |
|  **控制台大厅 (Dashboard)**  | 仓库列表卡片、搜索/过滤栏、新建按钮、动态时间线              | 展示用户拥有的仓库概览；支持按名称快速过滤；侧边栏展示最近的协作者动态或系统通知。 |     高     |
|    **新建仓库模态框/页**     | 仓库名称输入框、可见性单选框、描述文本域                     | 实时校验仓库名是否重复；明确标识“公开”和“私有”的图标和说明。 |     高     |
|   **仓库主页 (代码浏览)**    | 侧边栏目录树、文件列表、Breadcrumb导航、Readme 渲染区、最新 Commit 栏 | 左侧目录树支持折叠/展开；右侧主体显示当前目录内容；底部自动渲染 README.md 文件内容。 |     高     |
|     **文件上传交互组件**     | 拖拽释放区、进度条列表、状态图标（排队/上传中/完成/失败）    | 全局或局部拖拽遮罩；大文件上传时展示实时进度条、百分比、已上传大小和预计剩余时间；支持取消上传。 |     高     |
|       **文件预览视图**       | 顶部操作栏（下载/删除/全屏）、主体预览区                     | **代码/文本**：带有行号和语法高亮；**图片**：支持拖拽拖动和滚轮缩放；**PDF**：自带分页控件；**音视频**：标准播放器UI。 |     高     |
| **代码质量面板 (SonarQube)** | 环形图/进度条、状态徽章（Pass/Fail）、指标统计卡片           | 仓库首页展示精简版质量门禁徽章；点击后进入详情页，通过图表直观展示 Bug、异味、覆盖率等指标趋势。 |     中     |
|     **分支与提交历史页**     | 分支下拉切换器、时间轴列表、Hash 标签                        | 列表按时间倒序排列 Commit；清晰展示作者头像、提交信息、时间戳及对应的 Hash 值。 |     高     |
|     **合并请求 (MR) 页**     | Diff 视图（Side-by-side / Inline）、评论区、合并控制区       | 差异代码通过红/绿背景色高亮增加/删除的行；底部合并按钮根据 SonarQube 质量门禁状态动态启用/禁用（锁定）。 |     高     |
|        **仓库设置页**        | 选项卡侧边栏、危险操作区（红框标注）                         | 按“基础信息”、“协作者管理”、“分支保护”、“高级（删除仓库）”分页签展示，防止误操作。 |     中     |


### **2_3. 角色与权限模型 (RBAC)**

平台采用轻量级的基于角色的访问控制（RBAC），以满足小型团队的协作需求。默认包含以下四种仓库级角色：

| **角色** | **核心权限描述** | **典型使用场景** |
| --- | --- | --- |
| **所有者 (Owner)** | 拥有仓库的最高控制权。可修改仓库名称/可见性、删除仓库、转移所有权、配置分支保护规则与 Webhooks。 | 仓库创建者或团队负责人。 |
| **维护者 (Maintainer)** | 可管理仓库成员（除 Owner 外）、审批合并请求 (MR)、强制触发代码质量扫描、在受保护分支上进行 Merge。 | 核心开发人员或 Tech Lead。 |
| **开发者 (Developer)** | 可克隆代码、创建新分支、推送代码到非保护分支、发起合并请求、上传/删除文件。 | 普通开发人员。 |
| **访客 (Reporter)** | 仅具有只读权限。可克隆/下载代码、查看文件与提交历史、查看代码质量门禁结果，但无法修改代码或配置。 | 外部协作者、测试人员或代码审查者。 |

### **2_4. 非功能性需求**

| **维度** | **指标与策略** |
| --- | --- |
| **性能 (Performance)** | - **大文件上传**：单文件大小上限建议设为 2GB，默认分块大小为 5MB。<br><br>- **目录渲染**：当单个目录下文件/文件夹数量超过 1000 时，必须启用虚拟列表，保证页面完整渲染时间 `< 1.5s`。<br><br>- **API 响应**：非文件传输类 API 的 95% 请求响应时间应 `< 300ms`。 |
| **安全 (Security)** | - **防暴力破解**：登录接口及敏感操作接口需配置限流（Rate Limiting），例如每分钟最多尝试 5 次。<br><br>- **凭证加密**：用户密码必须使用 Bcrypt 等单向哈希算法加密存储，禁止明文。<br><br>- **鉴权过期**：JWT Access Token 有效期设为 2 小时，Refresh Token 设为 7 天。 |
| **存储与配额 (Quotas)** | - **系统配额**：全局默认限制单个仓库的最大容量（如 1GB），超过阈值后仅允许执行 Delete 操作，拒绝 Push 或上传。<br><br>- **任务管控**：限制全局同时运行的 SonarQube 扫描任务数量（根据服务器 CPU 核心数评估），超出部分进入 Asynq 队列排队。 |

### **2_5. 核心业务规则与异常流**

**1. 资源生命周期与软删除**

* **仓库删除逻辑**：为防止误操作，用户点击“删除仓库”后，系统执行**软删除**（在数据库打上 `deleted_at` 标记，剥夺前端访问权限），并在 15 天后由后台定时任务执行硬删除（清理数据库记录、裸仓库与 MinIO 对象）。
* **残余文件清理**：针对断点续传失败或用户中途退出的场景，后台需配置定时任务（如每天凌晨执行），清理 MinIO 中超过 24 小时未合并的临时分块文件，防止存储空间泄露。

**2. 代码质量门禁与合并异常**

* **分析任务超时/失败**：若 SonarQube 服务异常或扫描超时（如超过 10 分钟），合并请求（MR）状态将标记为 `扫描异常`。
* **降级策略**：当出现上述异常或质量门禁严格阻断时，允许具有 **Maintainer 及以上权限** 的用户点击“忽略门禁，强制合并 (Force Merge)”，但该操作必须在数据库审计日志 (Audit Log) 中记录原因。

**3. 并发操作冲突**

* **Web IDE 提交冲突**：若用户 A 和用户 B 同时在 Web IDE 中修改同一文件，系统采用乐观锁机制（基于当前文件的最新 Commit Hash）。后提交的用户将被拒绝，并提示：“该文件已被其他人修改，请刷新后重试”。
* **推送冲突**：通过 Git 协议或网页端上传覆盖文件时，若目标分支已发生变更，提示用户拉取最新代码解决冲突后再提交。

---

## **3. 概要设计**

### **3_1. 总体架构设计**

gitua 平台采用标准的**前后端分离架构**，旨在保证系统的高内聚与低耦合，提升整体的扩展性与维护性。

* **前端展示层 (Frontend)**：基于现代化的前端框架（React 18 或 Vue 3）构建响应式单页应用 (SPA)。负责界面渲染、文件分片、大目录树的虚拟列表展示以及与后端的 RESTful API 交互。
* **后端服务层 (Backend)**：采用 Go 语言及 Gin 框架编写核心业务逻辑，提供 RESTful 接口。主要负责鉴权拦截、业务流转、Git 底层操作（通过 `go-git` 库）以及异步任务分发。
* **数据持久层 (Data Layer)**：
* **PostgreSQL**：作为核心关系型数据库，存储用户资料、仓库配置、权限角色、文件元数据及提交日志。
* **MinIO**：兼容 S3 协议的对象存储，负责承载实际的文件数据（包括大文件分块）和转换后的预览文档。
* **Redis**：用于高频缓存（如目录树、JWT 黑名单）以及作为 Asynq 异步任务队列的底层存储引擎。


* **外部集成层 (Integrations)**：与 SonarQube 服务进行对接，通过 API 触发扫描并接收 Webhook 回调以更新代码质量状态。

### **3_2. 核心模块划分**

系统在逻辑上划分为以下四大核心模块：

1. **用户与鉴权模块 (User & Auth Module)**：
* 处理用户基于邮箱的注册与登录操作。
* 签发及验证基于无状态的 JWT (JSON Web Token) 会话凭证。


2. **仓库与版本控制模块 (Repo & Git Module)**：
* 处理仓库的创建与权限隔离（公开/私有）。
* 在服务器本地化管理不含工作区的裸仓库 (Bare Repo)。
* 解析分支树、Commit 历史及 Diff 差异对比。


3. **云盘与文件管理模块 (File Management Module)**：
* 协调客户端进行大文件的分块上传与断点续传。
* 接收合并请求后，通过 MinIO ComposeObject 同步完成分片合并。
* 管理虚拟文件目录结构及文件重命名、移动、删除等操作。


4. **持续集成与代码质量模块 (CI & Quality Module)**：
* 管理仓库与特定 SonarQube 项目的绑定配置。
* 拦截合并请求 (MR)，自动触发 Asynq 队列中的扫描任务，实施质量门禁管控。



### **3_3. 目录架构**

为了保持代码的清晰和可维护性，后端遵循 Go 项目标准布局 (Standard Go Project Layout)，前端遵循组件化工程目录。

```bash
gitua/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go                — 应用入口：初始化配置、基础设施连接、装配 Service、启动 HTTP 网关与 Asynq 任务队列，优雅启停
│   ├── configs/
│   │       └── config.yaml            — YAML 配置文件：server、database、redis、minio、jwt、storage、sonarqube 等连接参数
│   ├── data/                          — 裸仓库持久化存储目录（运行时生成）
│   ├── internal/
│   │   ├── api/                       — HTTP 处理层（Gin Handler）：参数校验、调用 Service、统一响应
│   │   │   ├── auth_test.go           — 认证接口的 HTTP 层测试
│   │   │   ├── auth.go                — 用户注册、登录、Token 刷新的 HTTP Handler
│   │   │   ├── automation_test.go     — Release/Webhook 接口的 HTTP 层测试
│   │   │   ├── automation.go          — 版本发布（Release）创建/列表、Webhook 配置增删查的 HTTP Handler
│   │   │   ├── callback.go            — SonarQube Webhook 回调接收器：解析扫描结果，更新 MR 质量门禁状态
│   │   │   ├── file_test.go           — 文件上传/管理接口的 HTTP 层测试
│   │   │   ├── file.go                — 分块上传初始化/切片转发/合并完成、目录/文件增删改查下载的 HTTP Handler
│   │   │   ├── member_test.go         — 成员管理接口的 HTTP 层测试
│   │   │   ├── member.go              — 仓库成员添加/删除/角色更新/列表查询的 HTTP Handler（含 sentinel 错误映射）
│   │   │   ├── mr_test.go             — 合并请求接口的 HTTP 层测试
│   │   │   ├── mr.go                  — MR 创建/合并/强制合并/列表/详情/分支保护规则设置的 HTTP Handler
│   │   │   ├── repo_test.go           — 仓库接口的 HTTP 层测试
│   │   │   ├── repo.go                — 仓库 CRUD、分支/提交/Diff/文件树/blob、Web IDE 提交的 HTTP Handler
│   │   │   ├── router.go              — 路由注册中心：装配 Gin 引擎、中间件链、RBAC 沙箱，定义完整 RESTful API 路由树
│   │   │   ├── ssh_key_test.go        — SSH 密钥接口的 HTTP 层测试
│   │   │   └── ssh_key.go             — 用户 SSH 公钥添加/列表的 HTTP Handler
│   │   ├── config/                    — 全局配置模块
│   │   │   ├── config_test.go         — 配置加载单元测试
│   │   │   └── config.go              — Viper 加载 YAML 配置，暴露 GlobalConfig 单例（Server/DB/Redis/MinIO/JWT/Storage/SonarQube）
│   │   ├── middleware/                — Gin 中间件层（请求拦截与预处理）
│   │   │   ├── auth_test.go           — JWT 中间件测试
│   │   │   ├── auth.go                — JWT 认证中间件：解析 Bearer Token，提取 UserID 注入上下文
│   │   │   ├── limiter.go             — IP 限流中间件：基于内存滑动窗口限制单个 IP+路由的请求频率
│   │   │   ├── rbac_test.go           — RBAC 中间件测试
│   │   │   └── rbac.go                — 仓库级 RBAC 中间件：按 URL 参数解析仓库 ID，校验当前用户角色是否满足最小权限
│   │   ├── model/                     — GORM 数据模型层（DB 表结构映射）
│   │   │   ├── audit_log.go           — 操作审计日志实体（audit_logs 表）：记录敏感操作（force_merge 等）用于追溯
│   │   │   ├── file_metadata.go       — 云盘文件元数据实体（files_metadata 表）：秒传 MD5、断点续传 UploadID、虚拟目录树索引
│   │   │   ├── mr.go                  — 合并请求实体（merge_requests 表）+ 分支保护规则实体（branch_protections 表）
│   │   │   ├── quality_gate.go        — 质量门禁结果实体（quality_gates 表）：记录 SonarQube 每次扫描的通过/失败状态
│   │   │   ├── release.go             — 版本发布里程碑实体（releases 表）：绑定 Git Tag 名称与更新日志
│   │   │   ├── repository.go          — 仓库实体（repositories 表）+ 仓库成员关系实体（repository_members 表）
│   │   │   ├── role.go                — 角色枚举与权限权重系统：定义 reporter/developer/maintainer/owner 四级角色及 HasMinRole 比较方法
│   │   │   ├── ssh_key.go             — 用户 SSH 公钥实体（user_ssh_keys 表）：支持 Git 协议物理认证
│   │   │   ├── user.go                — 用户实体（users 表）：邮箱、Bcrypt 密码哈希、昵称、头像、软删除
│   │   │   └── webhook.go             — Webhook 配置实体（webhooks 表）：外部回调 URL、订阅事件类型、HMAC 签名密钥
│   │   ├── repository/                — 数据访问/基础设施层（DAO + 外部中间件连接）
│   │   │   ├── db.go                  — PostgreSQL 连接初始化 + GORM AutoMigrate 自动建表/迁移所有模型
│   │   │   ├── minio.go               — MinIO 客户端初始化：连接预检、自动创建存储桶、暴露全局 MinioClient
│   │   │   ├── path_resolver_test.go  — 路径解析器单元测试
│   │   │   ├── path_resolver.go       — 裸仓库磁盘路径解析器：根据 ownerID + repoName 统一构造本地物理路径
│   │   │   ├── redis.go               — Redis 客户端连接初始化（供 Asynq 任务队列和缓存使用）
│   │   │   └── store.go               — DBStore 接口抽象：Service 层依赖此接口而非全局 *gorm.DB，实现测试解耦
│   │   ├── service/                   — 核心业务逻辑层（领域服务）
│   │   │   ├── auth_test.go           — 认证服务单元测试
│   │   │   ├── auth.go                — 用户注册（Bcrypt 哈希）、登录签发双令牌（Access + Refresh JWT）、Token 刷新
│   │   │   ├── automation_test.go     — Release/Webhook 服务单元测试
│   │   │   ├── event_bus.go           — 异步事件分发总线：1024 缓冲通道 + 后台 Worker，HMAC-SHA256 签名投递外部 Webhook
│   │   │   ├── file_test.go           — 文件服务单元测试
│   │   │   ├── file.go                — 分块上传全生命周期（秒传判定/断点续传/ComposeObject 合并）、目录/文件 CRUD、文件下载
│   │   │   ├── member_test.go         — 成员服务单元测试
│   │   │   ├── member.go              — 仓库成员管理：添加/删除/角色更新，含防最后 Owner 移除等安全约束
│   │   │   ├── mr_test.go             — 合并请求服务单元测试
│   │   │   ├── mr.go                  — MR 创建（含冲突检测+自动入队 SonarQube 扫描）、合并执行（分支保护+质量门禁）、强制合并（审计日志）、物理 Diff 生成
│   │   │   ├── quota.go               — 存储配额服务：事务性原子预留空间（SELECT FOR UPDATE）、非原子检查、用量查询
│   │   │   ├── release.go             — 版本发布服务：创建里程碑（落库+物理 Git Lightweight Tag）+ 推送事件到 EventBus
│   │   │   ├── repo_test.go           — 仓库服务单元测试
│   │   │   ├── repo.go                — 仓库核心引擎：创建（裸仓库 init 事务）、分支/提交/Diff 解析、文件树/blob 读取、Web IDE 提交（乐观锁）、软删除/恢复/15天清理
│   │   │   ├── ssh_key.go             — SSH 密钥管理：公钥格式校验（crypto/ssh）、指纹提取、物理访问鉴权（公钥→用户→仓库 RBAC）
│   │   │   └── webhook.go             — Webhook 配置管理：注册外部回调 URL、按仓库查询订阅列表
│   │   ├── sonarqube/                 — 外部集成：SonarQube 客户端
│   │   │   ├── client_test.go         — SonarQube 客户端单元测试
│   │   │   └── client.go              — SonarQube REST API 封装：触发代码扫描（POST /api/ce/submit）、查询质量门禁状态（GET /api/qualitygates/project_status）
│   │   └── task/                      — 异步任务队列层（Asynq / Redis）
│   │       ├── client.go              — 任务客户端：入队任意类型任务（SonarQube 扫描、孤儿清理、仓库物理删除）
│   │       ├── handlers_test.go       — 任务处理器单元测试
│   │       ├── handlers.go            — 任务处理器实现：孤儿分块清理（24h 超时）、过期仓库硬删除、SonarQube 扫描触发及扫描超时状态轮询
│   │       ├── scheduler.go           — 定时调度器：@every 1h 清理孤儿分块、每日 3:00 清理过期仓库、@every 5m 检测卡住的扫描
│   │       ├── server.go              — Asynq 任务服务端：注册所有 Handler、启动后台 Worker（并发度 4）
│   │       └── tasks.go               — 任务类型常量（sonar:scan / orphan:cleanup / repo:purge）及对应 Payload 结构体定义
│   ├── pkg/                           — 可复用公共库（不依赖 internal）
│   │   ├── errors/
│   │   │   └── errors.go              — 语义化 Sentinel 错误定义（ErrConflict/Forbidden/NotFound/Unauthorized/BadRequest）及 HTTP 状态码映射
│   │   ├── logger/
│   │   │   └── logger.go              — 全局结构化 JSON 日志初始化（Go 标准库 log/slog）
│   │   └── response/
│   │       └── response.go            — 统一 JSON 响应格式封装：Success(code=200) / Fail(code, msg)
│   ├── go.mod                         — Go 模块定义与依赖版本声明
│   ├── go.sum                         — Go 模块依赖校验和
│   ├── Dockerfile                     — 后端容器化构建文件
│   ├── test_plan.md                   — 测试计划文档
│   ├── coverage                       — 代码覆盖率报告输出
│   └── test/                          — 端到端集成测试套件
│       ├── integration/
│       │   ├── auth_rbac_e2e_test.go          — 认证与 RBAC 全流程端到端测试
│       │   ├── file_upload_e2e_test.go        — 文件分块上传→合并→下载完整闭环测试
│       │   ├── middleware_router_e2e_test.go  — 中间件链与路由注册集成测试
│       │   ├── repository_browser_e2e_test.go — 仓库浏览（目录树、文件内容读取）端到端测试
│       │   ├── repository_git_e2e_test.go     — Git 操作（分支、提交历史、Diff）端到端测试
│       │   └── repository_mr_e2e_test.go      — 合并请求创建→合并→质量门禁全流程端到端测试
├── frontend/                  
│   ├── public/               
│   ├── src/
│   │   ├── assets/           
│   │   ├── components/       
│   │   ├── hooks/            
│   │   ├── layout/           
│   │   ├── pages/            
│   │   ├── router/           
│   │   ├── store/            
│   │   └── utils/            
│   └── package.json          
├── docker-compose.yml        
└── .gitignore                
```

### **3_4. 核心时序与数据流转设计**

以**大文件分块上传**为例，说明系统各组件的交互流程：

1. **初始化 (Init Upload)**：前端通过 API 向后端申请上传任务，后端在 PostgreSQL 记录一条初始状态的文件元数据，并返回一个唯一的 `UploadID`。
2. **并发传输 (Chunk Upload)**：前端使用 HTML5 `File.slice()` 对文件进行切片。利用 `Promise.all` 控制并发量，将切片直接传输至后端，后端将二进制块流式写入 MinIO 对应的临时存储桶中。
3. **合并请求 (Merge Request)**：所有分片上传成功后，前端发起合并 API 请求。
4. **对象合并 (Compose Object)**：后端通过调用 MinIO 内部的 `ComposeObject` 方法，将分散的切片在对象存储层面直接合并成完整文件，避免占用应用服务器的内存和磁盘 IO。
5. **状态更新 (Finalize)**：合并成功后，后端更新 PostgreSQL 中的文件状态为“已完成”，并向前端返回成功的响应。


### **3_5. 测试架构与自动化流水线设计**

为了保障平台代码的高质量交付，系统建立了多层次的测试防护网，并与代码质量门禁（SonarQube）深度融合。整个测试体系在概要设计上分为**测试分层拓扑**与自动化流水线（CI）两部分。

#### **1. 测试分层拓扑设计**

针对后端（Go/Gin）与前端（React/Vue），实施不同的测试策略：

* **单元测试层 (Unit Testing)**：
* **后端**：基于 Go 原生 `testing` 与 `testify` 库。针对 `service` 层的核心业务逻辑（如权限校验、配额计算）进行 100% 逻辑覆盖；利用 `GoMock` 对 MinIO 和底层 Git 文件系统操作进行打桩（Mock），隔离外部物理依赖。
* **前端**：使用 `Vitest` 或 `Jest`，针对 `utils` 工具函数、全局状态管理逻辑（Zustand/Pinia）以及核心公共组件（如自定义上传进度条）进行单元测试。


* **模拟集成层 (Mocked Integration Testing)**：
* **数据库 Mock 测试**：利用 `sqlmock` 模拟 PostgreSQL 的执行结果，重点测试 `repository` (DAO) 层的复杂 SQL 查询和事务回滚逻辑，不依赖真实的数据库实例。
* **API 接口测试**：使用标准库 `httptest` 模拟 HTTP 请求，在不启动真实 Web 服务的情况下，对 Gin 的路由配置、全局中间件（JWT 鉴权、限流、跨域）以及 Handler 的响应状态码进行全量覆盖。


* **端到端与真实环境测试 (E2E & Integration Testing)**：
* 在本地开发或独立测试环境中，利用 `Docker Compose` 调起真实的 PostgreSQL、Redis、MinIO 和 SonarQube，运行关键业务流（如：大文件从“分块上传”到“调用 MinIO Compose 成功合并”的完整闭环）。



#### **2. 自动化流水线 (CI) 数据流**

系统通过自动化流水线，将代码测试与 SonarQube 质量门禁强绑定，作为合并请求（MR）的硬性准入条件。

核心自动化检查流程如下：

1. **代码提交**：开发者在本地修改代码后，向远端仓库推送代码或创建合并请求（MR）。
2. **触发流水线**：平台检测到 `push` 或 `merge_request` 事件，自动触发内部任务队列（Asynq）或绑定的 CI 脚本。
3. **自动化测试 (Run Tests)**：
* 执行后端单元测试与 API 测试（运行 `go test ./... -cover`），并生成 `.out` 格式的代码覆盖率报告。
* 执行前端静态检查（Linter）与单元测试。


4. **触发 SonarQube 扫描**：测试通过后，流水线携带测试覆盖率报告，通过 API 自动触发 SonarQube Scanner 针对该项目分支进行静态代码分析。
5. **质量门禁回调 (Quality Gate Webhook)**：
* SonarQube 分析完成后，通过配置好的 Webhook 向 gitua 后端发送 JSON 格式的回调通知。
* gitua 后端接收到通知后，解析并更新本地数据库中该 MR 的质量门禁状态（Pass / Fail）。


6. **结果拦截**：若质量门禁为 `Fail`，系统自动锁定 MR 的合并按钮，阻止不达标的代码进入主干分支。

---

## **4. 数据库设计**

### **4_1. 数据库 E-R 关系图**

以下是系统核心实体的实体关系图（E-R Diagram），清晰展示了用户、仓库、权限、合并请求以及文件元数据之间的级联与归属关系：

```mermaid
erDiagram
    users {
        bigserial id PK
        varchar email UK "唯一索引，登录凭证"
        varchar password_hash "Bcrypt加密"
        varchar nickname
        varchar avatar_url
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    repositories {
        bigserial id PK
        bigint owner_id FK "指向 users.id"
        varchar name "与owner_id组成联合唯一"
        text description
        boolean is_private
        bigint size "当前占用容量(Bytes)"
        bigint max_quota "存储配额限制"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    repository_members {
        bigserial id PK
        bigint repository_id FK
        bigint user_id FK
        varchar role "owner/maintainer/developer/reporter"
        timestamptz created_at
        timestamptz updated_at
    }
    branch_protection_rules {
        bigserial id PK
        bigint repository_id FK
        varchar branch_name "与repo_id组成联合唯一"
        boolean require_quality_gate
        timestamptz created_at
        timestamptz updated_at
    }
    merge_requests {
        bigserial id PK
        bigint repository_id FK
        varchar title
        text description
        varchar source_branch
        varchar target_branch
        varchar status "open/merged/closed"
        varchar quality_gate_status "pending/scanning/pass/fail/error"
        bigint creator_id FK "指向 users.id"
        bigint reviewer_id FK "指向 users.id，可为空"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }
    files_metadata {
        bigserial id PK
        bigint repository_id FK
        varchar branch_name
        text file_path "父级虚拟路径，如 /src/utils/"
        varchar file_name "文件名，如 math.go"
        bigint file_size
        varchar file_md5 "大文件秒传与断点续传校验"
        varchar minio_object_name "MinIO中实际对象存储Key"
        boolean is_dir
        varchar status "uploading/completed/failed"
        varchar upload_id "MinIO分块上传任务ID"
        timestamptz created_at
        timestamptz updated_at
        timestamptz deleted_at
    }

    users ||--o{ repositories : "拥有 (1:N)"
    users ||--o{ repository_members : "属于 (1:N)"
    users ||--o{ merge_requests : "创建MR (1:N)"
    users ||--o{ merge_requests : "评审MR (1:N)"
    repositories ||--o{ repository_members : "包含成员 (1:N)"
    repositories ||--o{ branch_protection_rules : "配置保护 (1:N)"
    repositories ||--o{ merge_requests : "接收MR (1:N)"
    repositories ||--o{ files_metadata : "追溯虚拟文件 (1:N)"

```

### **4_2. 数据表结构设计 (数据字典)**

#### **1. 用户表 (`users`)**

* **说明**：存储平台用户的核心凭证及基本资料。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_users | 自增主键 |
| `email` | VARCHAR(150) | NOT NULL | UNIQUE | 电子邮箱（登录唯一标识） |
| `password_hash` | VARCHAR(255) | NOT NULL | - | Bcrypt 加密后的密码哈希 |
| `nickname` | VARCHAR(50) | NOT NULL | - | 用户昵称 |
| `avatar_url` | VARCHAR(255) | NULL | - | 头像文件在 MinIO 中的直链地址 |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 注册时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 更新时间 |
| `deleted_at` | TIMESTAMPTZ | NULL | idx_users_deleted_at | GORM 软删除索引 |

#### **2. 仓库表 (`repositories`)**

* **说明**：记录 Git 裸仓库元数据、空间限额及软删除生命周期。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_repos | 自增主键 |
| `owner_id` | BIGINT | NOT NULL | FK -> `users(id)` | 仓库所有者 ID |
| `name` | VARCHAR(100) | NOT NULL | UNIQUE(owner_id, name) | 仓库名称（同一用户下不可重复） |
| `description` | TEXT | NULL | - | 仓库描述信息 |
| `is_private` | BOOLEAN | NOT NULL DEFAULT FALSE | idx_repos_visibility | 是否为私有仓库（默认公开） |
| `size` | BIGINT | NOT NULL DEFAULT 0 | - | 当前仓库及文件占用的总字节数（Bytes） |
| `max_quota` | BIGINT | NOT NULL DEFAULT 1073741824 | - | 存储容量配额上限，默认 1GB |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 更新时间 |
| `deleted_at` | TIMESTAMPTZ | NULL | idx_repos_deleted_at | 软删除标记（15天后定时任务抹除） |

#### **3. 仓库成员权限表 (`repository_members`)**

* **说明**：轻量级 RBAC 模型，维系协同开发的控制矩阵。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_members | 自增主键 |
| `repository_id` | BIGINT | NOT NULL | FK -> `repositories(id)` | 关联的仓库 ID |
| `user_id` | BIGINT | NOT NULL | FK -> `users(id)` | 关联的用户 ID |
| `role` | VARCHAR(20) | NOT NULL | UNIQUE(repository_id, user_id) | 成员角色：owner/maintainer/developer/reporter |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 加入时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 更新时间 |

#### **4. 分支保护规则表 (`branch_protection_rules`)**

* **说明**：控制特定分支（如 `main`/`master`）的代码准入门禁。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_protection | 自增主键 |
| `repository_id` | BIGINT | NOT NULL | FK -> `repositories(id)` | 关联的仓库 ID |
| `branch_name` | VARCHAR(100) | NOT NULL | UNIQUE(repository_id, branch_name) | 受保护的分支名称 |
| `require_quality_gate` | BOOLEAN | NOT NULL DEFAULT TRUE | - | 是否必须强制通过 SonarQube 代码质量扫描 |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 更新时间 |

#### **5. 合并请求表 (`merge_requests`)**

* **说明**：管理分支代码合并、SonarQube 扫描结果状态机。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_mr | 自增主键 |
| `repository_id` | BIGINT | NOT NULL | FK -> `repositories(id)`, idx_mr_repo | 关联的仓库 ID |
| `title` | VARCHAR(255) | NOT NULL | - | 合并请求标题 |
| `description` | TEXT | NULL | - | 变更说明与 PR 详情描述 |
| `source_branch` | VARCHAR(100) | NOT NULL | - | 源分支（开发分支） |
| `target_branch` | VARCHAR(100) | NOT NULL | - | 目标分支（如受保护的 main） |
| `status` | VARCHAR(20) | NOT NULL DEFAULT 'open' | idx_mr_status | MR 状态：open（开放）、merged（已合并）、closed（已关闭） |
| `quality_gate_status` | VARCHAR(20) | NOT NULL DEFAULT 'pending' | - | 扫描状态：pending（排队）、scanning（扫描中）、pass（通过）、fail（不通过）、error（异常） |
| `creator_id` | BIGINT | NOT NULL | FK -> `users(id)` | 创建该 MR 的开发者 ID |
| `reviewer_id` | BIGINT | NULL | FK -> `users(id)` | 指定的审批/代码审查人 ID |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 创建时间 |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 状态流转时间 |
| `deleted_at` | TIMESTAMPTZ | NULL | - | 软删除标记 |

#### **6. 云盘文件元数据表 (`files_metadata`)**

* **说明**：支撑“云盘管理能力”（秒传、断点续传、虚拟目录树无缝渲染、移动与重命名），避免高频读取磁盘 Git 裸仓库导致的 IO 瓶颈。

| 字段名 | 数据类型 | 约束 | 索引 | 说明 |
| --- | --- | --- | --- | --- |
| `id` | BIGSERIAL | PRIMARY KEY | PK_files | 自增主键 |
| `repository_id` | BIGINT | NOT NULL | FK -> `repositories(id)` | 所属的仓库 ID |
| `branch_name` | VARCHAR(100) | NOT NULL DEFAULT 'main' | idx_files_lookup | 隶属的 Git 分支 |
| `file_path` | TEXT | NOT NULL | idx_files_lookup | 虚拟父级目录路径（统一以 `/` 结尾，如 `/src/utils/`） |
| `file_name` | VARCHAR(255) | NOT NULL | idx_files_lookup | 文件或文件夹的名称（如 `math.go`） |
| `file_size` | BIGINT | NOT NULL DEFAULT 0 | - | 文件大小（字节，文件夹则为 0） |
| `file_md5` | VARCHAR(32) | NULL | idx_files_md5 | 全局文件特征值，用于判断**大文件秒传**与断点识别 |
| `minio_object_name` | VARCHAR(512) | NULL | - | 合并后在 MinIO 中实际物理存储的对象完整路径（Key） |
| `is_dir` | BOOLEAN | NOT NULL DEFAULT FALSE | - | 标识当前记录是否为“文件夹” |
| `status` | VARCHAR(20) | NOT NULL DEFAULT 'completed' | - | 上传生命周期状态：uploading（分块传输中）、completed（成功合并）、failed（失败） |
| `upload_id` | VARCHAR(100) | NULL | - | 断点续传任务标识（前端传切片和发起 MinIO Compose 的依据） |
| `created_at` | TIMESTAMPTZ | NOT NULL | - | 创建时间（开始上传时间） |
| `updated_at` | TIMESTAMPTZ | NOT NULL | - | 完成/修改时间 |
| `deleted_at` | TIMESTAMPTZ | NULL | - | 软删除标记 |

### **4_3. 索引与性能优化策略**

由于系统涉及高频的权限检查和大目录虚拟树渲染，为了将 API 响应控制在预期指标内，制定以下索引及优化策略：

1. **网盘目录树极速查找索引 (`idx_files_lookup`)**：
在 `files_metadata` 表上建立复合索引：`(repository_id, branch_name, file_path, deleted_at)`。
* **原理**：当用户在前端点击展开某个目录时，后端执行 `WHERE repository_id = X AND branch_name = Y AND file_path = Z AND deleted_at IS NULL`。此联合索引可以将千级、万级大文件目录树检索降至 `O(log N)`，完美配合前端虚拟列表的按需加载。


2. **大文件秒传级优化 (`idx_files_md5`)**：
在 `files_metadata(file_md5)` 上创建 B-Tree 索引。当前端计算完文件全量 MD5 并在初始化请求中上报时，后端若能命中该索引且状态为 `completed`，则直接克隆该元数据记录并指向同一个 MinIO Object，实现**零带宽损耗的“秒传”响应**。
3. **高频 RBAC 拦截器优化**：
在 `repository_members` 的 `(user_id, repository_id)` 上建立唯一联合索引。Gin 鉴权中间件在拦截高危操作（如合并代码、删除文件）时，能瞬间判断当前用户在当前仓库所扮演的角色（Owner、Maintainer 等），防止全表扫描。
4. **外键依赖策略**：
物理外键虽然保证了强一致性，但在大并发文件元数据写入时会有锁竞争。设计上，`users` 与 `repositories` 维持物理外键；而像高频变更的 `files_metadata` 与 `merge_requests` 表，则通过**逻辑外键**进行约束，在应用程序 `service` 层实现数据的级联事务处理，以提升数据库吞吐。
