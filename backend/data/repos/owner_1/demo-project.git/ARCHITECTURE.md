## 项目架构

```
demo-project/
├── src/                  # 前端源码
│   ├── index.html        # 入口 HTML
│   ├── app.js            # 主应用逻辑
│   ├── auth.js           # 认证模块
│   ├── middleware.js     # 中间件
│   └── utils.js          # 工具函数
├── .github/workflows/    # CI/CD 流水线
├── Dockerfile            # 容器构建
├── docker-compose.yml    # 本地开发环境
├── Makefile              # 构建脚本
├── main.go               # Go 后端入口
├── config.yaml           # 配置文件
├── styles.css            # 全局样式
├── the-super-tiny-compiler.js  # 编译器核心
├── test.js               # 测试文件
└── index.d.ts            # TypeScript 类型定义
```

## 技术栈

- 后端: Go + Gin
- 前端: Vanilla JS + CSS3
- 编译器: Lisp → JavaScript
- 工程化: Docker + GitHub Actions
