# --- STAGE 1: The Builder ---
# 使用一个包含 Go 工具链的官方镜像作为构建环境
FROM golang:1.25.1-alpine AS builder


# 设置工作目录
WORKDIR /mapp

# 复制 Go 模块文件
# 这一步和下一步分开，是为了利用 Docker 的层缓存。
# 只要 go.mod 和 go.sum 不变，依赖层就不会重新下载。
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制所有源代码到工作目录
COPY . .

# 构建 Go 应用
# CGO_ENABLED=0: 禁用 CGO，强制静态链接，这样二进制文件不依赖于系统的 C 库
# GOOS=linux: 确保我们编译的是 Linux 环境下的可执行文件
# -ldflags="-w -s": 减小二进制文件的大小
# -o /mapp/server: 指定输出文件名和路径
# ./cmd/server/main.go: 指定要编译的入口文件
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /mapp/server ./cmd/server/main.go

# --- STAGE 2: The Final Image ---
# 使用一个非常小的基础镜像，比如 alpine
FROM alpine:latest

# 设置工作目录
WORKDIR /mapp

# 为了安全，创建一个非 root 用户来运行应用
# -S: create a system user
# -G: add user to a group
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# 从 builder 阶段拷贝编译好的二进制文件
COPY --from=builder /mapp/server /mapp/server

# （可选）如果你的应用需要加载配置文件，也把它们拷贝过来
# 比如，我们假设你有一个默认的配置文件
# COPY config/config.yaml /mapp/config/config.yaml

# 将用户切换为我们刚刚创建的非 root 用户
USER appuser

# 暴露服务监听的端口
EXPOSE 8080

# 容器启动时运行的命令
ENTRYPOINT ["/mapp/server"]
