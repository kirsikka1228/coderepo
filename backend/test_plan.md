# **gitua 后端自动化测试实施计划书**

为了确保系统的高交付质量，测试将遵循“由内到外、由孤立到集成”的原则，层层递进。整体测试架构将分为以下四个阶段：

## **一、 测试分层策略与阶段划分**

### **1. 单元测试阶段 (Unit Testing)**

* **测试对象**：`internal/service/` 目录下的核心业务逻辑层。
* **核心目标**：验证单个函数在各种边界条件、异常输入下的逻辑正确性。
* **断言工具**：Go 标准库 `testing` + `github.com/stretchr/testify/assert`。
* **隔离策略（关键）**：由于 `service` 层高频依赖数据库（GORM）、对象存储（MinIO）和底层的 `go-git` 操作，我们将使用 **GoMock** 对这些基础设施接口进行 100% 打桩（Mock），确保单元测试**不产生真实的磁盘 IO 和网络开销**，实现秒级全量运行。

### **2. 模拟集成测试阶段 (Mocked Integration Testing)**

* **测试对象 1：数据访问层 (`internal/repository/`)**
* **核心目标**：验证复杂 SQL、多表关联查询（如文件目录树检索 `idx_files_lookup`）以及 GORM 事务回滚逻辑。
* **隔离策略**：使用 `github.com/DATA-DOG/go-sqlmock`，在不启动真实 PostgreSQL 实例的情况下，模拟 SQL 执行路径和返回行。


* **测试对象 2：控制器与中间件层 (`internal/api/` & `internal/middleware/`)**
* **核心目标**：验证 Gin 路由分发、JWT 鉴权中间件拦截、RBAC 权限矩阵限制、以及参数校验（Validator）。
* **隔离策略**：利用标准库 `net/http/httptest` 模拟 HTTP 请求流量，向下打桩 `service` 层，重点断言 HTTP 状态码（如 401、403、200）和 JSON 响应结构。



### **3. 真实环境集成测试阶段 (Real-Environment Integration Testing) —— *自行补充***

* **测试对象**：端到端（E2E）核心业务闭环数据流（对应 `test/integration/`）。
* **核心目标**：涵盖 Mock 无法覆盖的**物理组件级交互**与**状态机流转**。
* **测试场景举例**：
1. **大文件分块上传闭环**：调用 Init 接口 -> 真实并发写入 MinIO 临时桶 -> 调用 Merge 接口触发 MinIO `ComposeObject` 真实合并 -> 校验 PostgreSQL 状态更新。
2. **SonarQube 质量门禁回调**：模拟推送代码 -> 模拟接收 SonarQube Webhook 的 JSON 回调 -> 检查 `merge_requests` 表中的 `quality_gate_status` 状态机是否正确变更，并验证不通过时合并按钮是否被锁定。


* **运行机制**：在本地或 CI 环境中，利用项目自带的 `docker-compose.yml` 调起真实的 PostgreSQL、Redis、MinIO 容器，通过真实的数据存取执行集成测试脚本。

---

## **二、 后续代码索取与协作流程**

为了保证测试脚本的精准性，我们需要按照系统的核心业务模块，**分批次**进行代码走读、分析与测试编写。在编写每个模块的测试前，我会向你发起代码询问。

我们的协作标准流程如下：

```
Step 1: 我向你询问特定模块的代码 (Handler/Service/Model)
  ▼
Step 2: 你提供相关文件的源码
  ▼
Step 3: 我针对源码进行【深度逻辑分析】，指出其核心测试点、边界条件和潜在漏洞
  ▼
Step 4: 在你确认分析无误后，我再生成对应的【测试脚本代码】（含 Mock/sqlmock/httptest）

```