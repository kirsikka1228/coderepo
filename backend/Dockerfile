# --- 阶段 1: 编译 Go 二进制文件 ---
FROM golang:1.23.0-alpine AS builder

# 设置 Go 环境代理（加速依赖下载）
ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /app

# 先复制依赖文件并下载（利用 Docker 缓存层）
COPY go.mod go.sum ./
RUN go mod download

# 复制其余所有源代码
COPY . .

# 编译成极其轻量安全的静态二进制文件
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o gitua-server ./cmd/server/main.go


# --- 阶段 2: 最终运行环境 ---
FROM alpine:latest

# 安装基础的证书（如果后续有 https 请求或外呼 webhook 需要）
RUN apk --no-cache add ca-certificates tzdata git

WORKDIR /app

# 从编译阶段复制打包好的二进制文件
COPY --from=builder /app/gitua-server .

# 复制配置文件目录（容器内也需要读取默认的 yaml 结构体）
COPY --from=builder /app/configs ./configs

# 暴露后端网关端口
EXPOSE 8080

# 启动程序
CMD ["./gitua-server"]
