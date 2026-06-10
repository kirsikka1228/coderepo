# gitua 前端 MVP 设计规格

> **Status:** Approved | **Date:** 2026-06-10 | **Stack:** Vue 3 + Vite + Pinia + Tailwind CSS

## 1. 设计哲学

GitHub 极简风：大量留白、冷灰底色、蓝色单一强调色、系统字体、6px 圆角、细边框、极淡阴影。

## 2. 技术栈

| 层 | 选择 |
|---|---|
| 框架 | Vue 3 (Composition API + `<script setup>`) |
| 构建 | Vite 5 |
| 路由 | Vue Router 4 |
| 状态管理 | Pinia |
| HTTP | Axios (拦截器注入 JWT) |
| 样式 | Tailwind CSS 3 |
| 代码高亮 | Shiki |
| 图标 | Lucide Vue |

## 3. 设计令牌

```css
:root {
  --color-bg:          #f6f8fa;
  --color-surface:     #ffffff;
  --color-border:      #d0d7de;
  --color-text:        #1a1f36;
  --color-text-muted:  #656d76;
  --color-accent:      #0969da;
  --color-accent-hover:#0550ae;
  --color-success:     #1a7f37;
  --color-danger:      #cf222e;
  --color-warning:     #9a6700;
  --radius:            6px;
  --sidebar-width:     240px;
}
```

## 4. 路由结构

```
/login              → LoginView
/register           → RegisterView
/dashboard          → DashboardView
/:owner/:repo               → RepoView (文件列表)
/:owner/:repo/blob/*        → FileView (文件预览)
/:owner/:repo/mrs           → MRListView
/:owner/:repo/mr/:id        → MRDetailView
```

## 5. 页面设计

### 5.1 登录/注册 (`LoginView` / `RegisterView`)
- 居中卡片 (420px), 圆角 12px, 白色背景, 细边框
- gitua logo + 标题
- 邮箱/密码/昵称输入框, 圆角 6px, border #d0d7de
- 蓝色提交按钮 (#0969da)
- 底部切换链接

### 5.2 仪表盘 (`DashboardView`)
- 左侧 240px 导航侧栏: Logo, 仓库列表(搜索筛选), 新建按钮
- 右侧: 仓库卡片网格 (2列)
- 卡片 hover: 轻微上移 + 边框变蓝

### 5.3 仓库浏览 (`RepoView`)
- 顶部: 仓库名 + 分支选择器
- Tab: Files / Commits / MRs
- 主体: 左文件树 + 右文件表格
- 底部: README.md 渲染

### 5.4 文件预览 (`FileView`)
- 代码: Shiki 高亮 + 行号
- Markdown: 渲染为 HTML
- 图片: 内嵌显示(可缩放)
- 顶部: 面包屑 + 下载按钮

### 5.5 MR 列表/详情 (`MRListView` / `MRDetailView`)
- 列表: 标题、分支、状态标签、作者、时间
- 详情: Diff Side-by-Side 对比
- 新增行 #dafbe1, 删除行 #ffebe9

## 6. 组件树

```
App.vue
├── AppLayout.vue
│   ├── Sidebar.vue
│   ├── DashboardView.vue
│   ├── RepoView.vue
│   │   ├── RepoHeader.vue
│   │   ├── FileTree.vue
│   │   ├── FileTable.vue
│   │   └── ReadmePreview.vue
│   ├── FileView.vue
│   │   ├── CodeViewer.vue
│   │   └── ImageViewer.vue
│   ├── MRListView.vue
│   └── MRDetailView.vue
│       └── DiffViewer.vue
├── LoginView.vue
└── RegisterView.vue
```

## 7. API 集成

- Axios baseURL: `http://localhost:8080/api/v1`
- 请求拦截: 自动附加 `Authorization: Bearer <token>`
- 响应拦截: 401 -> 清除 token -> 跳转 /login
- Pinia stores: useAuthStore, useRepoStore, useMRStore

## 8. 边界条件

- 空状态: "暂无仓库"、"此目录为空"、"暂无合并请求"
- 加载: Skeleton loader
- 错误: Toast 通知 (右上角, 3s 消失)

## 9. 不包含 (MVP 外)

- 设置页面、成员管理、Web IDE、SonarQube 面板、SSH Key UI、文件上传 UI
