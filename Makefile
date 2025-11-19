GOCMD = go
GOBUILD = $(GOCMD) build
BINARY_NAME = ohayo
BIN_DIR := ./build

# 项目名称
PROJECT_NAME := ohayo

#ldflags="-X main.bulidTime=`date +%Y-%m-%d,%H:%M:%S` -X main.gitCommitID=`git rev-parse HEAD`"
ldflags="-X main.bulidTime=`date +%Y-%m-%d,%H:%M:%S`"

# 默认目标
.DEFAULT_GOAL := help

# 帮助信息
help:
	@echo "📚 Available commands:"
	@echo ""
	@echo "  make build              - 构建项目 (Linux AMD64)"
	@echo "  make clean              - 清理构建文件"
	@echo "  make test               - 运行测试"
	@echo "  make deploy-init        - 初始化部署环境 (安装 pv, rsync 等)"
	@echo "  make deploy-test        - 部署到测试环境"
	@echo "  make deploy-release     - 部署到生产环境 (需要确认)"
	@echo ""
	@echo "  📖 API文档生成 (Swagger):"
	@echo "  make swagger            - 生成所有模块的 Swagger 文档"
	@echo "  make swagger-mapp       - 生成 mapp 模块的 Swagger 文档"
	@echo "  make swagger-app        - 生成 app 模块的 Swagger 文档"
	@echo "  make swagger-web        - 生成 web 模块的 Swagger 文档"
	@echo "  make swagger-manage     - 生成 manage 模块的 Swagger 文档"
	@echo ""
	@echo "  🌍 翻译管理 (Traduora):"
	@echo "  make i18n-to-local         - 从 Traduora 导出翻译到本地"
	@echo "  make i18n-to-remote        - 从本地导入翻译到 Traduora"
	@echo ""
	@echo "  🌐 数据翻译 (Google Translate):"
	@echo "  make translate-job-config  - 翻译职业配置到日语"
	@echo "  make translate-profile-tag - 翻译个人资料标签到日语"
	@echo "  make translate-all         - 翻译所有数据到日语"
	@echo ""

# 构建项目
build:
	#GO111MODULE=on CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags ${ldflags} -o ${BIN_DIR}/$(BINARY_NAME) main.go
	cd cmd && rm -f $(BINARY_NAME) && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME) main.go
	echo "\n编译时间: "$(shell date +'%Y-%m-%d %H:%M:%S')"\n编译分支: "$(shell git rev-parse --abbrev-ref HEAD)
clean:
	${GOCMD} clean
	rm -rf ${BIN_DIR}/*

test:
	${GOCMD} test ./...

# 初始化部署环境（安装必需的工具）
deploy-init:
	@echo "🔧 Initializing deployment environment..."
	@echo "\n📦 Checking Homebrew..."
	@command -v brew >/dev/null 2>&1 || { echo "❌ Homebrew not found. Installing..."; /bin/bash -c "$$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"; }
	@echo "✅ Homebrew is ready"
	@echo "\n📦 Checking pv (Pipe Viewer)..."
	@command -v pv >/dev/null 2>&1 || { echo "Installing pv..."; brew install pv; }
	@echo "✅ pv is ready"
	@echo "\n📦 Checking rsync..."
	@command -v rsync >/dev/null 2>&1 || { echo "Installing rsync..."; brew install rsync; }
	@echo "✅ rsync is ready"
	@echo "\n✅ All deployment dependencies are installed!"
	@echo "\n📝 Installed tools:"
	@echo "  - pv:    $$(pv --version 2>&1 | head -n1)"
	@echo "  - rsync: $$(rsync --version 2>&1 | head -n1)"
	@echo "  - go:    $$(go version)"
	@echo "\n🎉 You can now run 'make deploy-test' or 'make deploy-release'"

deploy-test:
	@echo "🚀 Building Test..."
	make build
	@echo "\n📂 Syncing i18n locales (tar -> pv -> ssh)..."
	@# 1. 确保远程目录存在
	@/usr/bin/ssh OhayoTest "mkdir -p /www/wwwroot/$(BINARY_NAME)/locales/"
	@# 2. 打包 locales 目录 -> pv 显示进度 -> ssh 传输并解压 (2>/dev/null 隐藏远程 tar 警告)
	@COPYFILE_DISABLE=1 tar czf - -C internal/i18n locales | pv | /usr/bin/ssh OhayoTest "tar xzf - -C /www/wwwroot/$(BINARY_NAME)/ 2>/dev/null"
	@echo "\n📤 Uploading binary with progress bar..."
	@pv cmd/$(BINARY_NAME) | /usr/bin/ssh OhayoTest "cat > /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp && chmod +x /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp"
	@echo "\n🔄 Replacing binary and sending SIGHUP for smooth restart..."
	@/usr/bin/ssh OhayoTest "mv /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME) && chown www:www /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME) && kill -1 \$$(cat /var/tmp/gopids/$(BINARY_NAME).pid)"
	@echo "\n✅ Deploy and smooth restart complete!"

deploy-release:
	@echo "🚀 Building Release..."
	@read -p "⚠️  Are you sure you want to build and deploy release? (y/N) " ans && [ "$$ans" = "y" ] || { echo "❌ Aborted."; exit 1; }
	make build
	@echo "\n📂 Syncing i18n locales (tar -> pv -> ssh)..."
	@/usr/bin/ssh OhayoRelease "mkdir -p /www/wwwroot/$(BINARY_NAME)/locales/"
	@COPYFILE_DISABLE=1 tar czf - -C internal/i18n locales | pv | /usr/bin/ssh OhayoRelease "tar xzf - -C /www/wwwroot/$(BINARY_NAME)/ 2>/dev/null"
	@echo "\n📤 Uploading binary with progress bar..."
	@pv cmd/$(BINARY_NAME) | /usr/bin/ssh OhayoRelease "cat > /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp && chmod +x /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp"
	@echo "\n🔄 Replacing binary and sending SIGHUP for smooth restart..."
	@/usr/bin/ssh OhayoRelease "mv /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME).tmp /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME) && chown www:www /www/wwwroot/$(BINARY_NAME)/$(BINARY_NAME) && kill -1 \$$(cat /var/tmp/gopids/$(BINARY_NAME).pid)"
	@echo "\n✅ Deploy and smooth restart complete!"

# API文档生成 (Swagger)
swagger:
	@echo "📖 生成所有模块的 Swagger 文档..."
	@sh ./docs/swagger.sh -m all
	@echo "✅ Swagger 文档生成完成！"
	@echo "生成的文档位置："
	@echo "  - docs/mapp/swagger.json"
	@echo "  - docs/app/swagger.json"
	@echo "  - docs/web/swagger.json"
	@echo "  - docs/manage/swagger.json"

swagger-mapp:
	@echo "📖 生成 mapp 模块的 Swagger 文档..."
	@sh ./docs/swagger.sh -m mapp
	@echo "✅ Swagger 文档生成完成！"
	@echo "文档位置: docs/mapp/swagger.json"

swagger-app:
	@echo "📖 生成 app 模块的 Swagger 文档..."
	@sh ./docs/swagger.sh -m app
	@echo "✅ Swagger 文档生成完成！"
	@echo "文档位置: docs/app/swagger.json"

swagger-web:
	@echo "📖 生成 web 模块的 Swagger 文档..."
	@sh ./docs/swagger.sh -m web
	@echo "✅ Swagger 文档生成完成！"
	@echo "文档位置: docs/web/swagger.json"

swagger-manage:
	@echo "📖 生成 manage 模块的 Swagger 文档..."
	@sh ./docs/swagger.sh -m manage
	@echo "✅ Swagger 文档生成完成！"
	@echo "文档位置: docs/manage/swagger.json"

# 翻译管理
i18n-to-local:
	@echo "📥 从 Traduora 同步翻译到本地..."
	@cd cmd && go run main.go traduora to-local -e debug

i18n-to-remote:
	@echo "📤 从本地同步翻译到 Traduora..."
	@cd cmd && go run main.go traduora to-remote -e debug

# 数据翻译
translate-job-config:
	@echo "🌍 翻译职业配置到日语..."
	@cd cmd && go run main.go translate job_config -e debug

translate-profile-tag:
	@echo "🌍 翻译个人资料标签到日语..."
	@cd cmd && go run main.go translate profile_tag -e debug

translate-all:
	@echo "🌍 翻译所有数据到日语..."
	@cd cmd && go run main.go translate all -e debug

.PHONY: help build test clean deploy-init deploy-test deploy-release swagger swagger-mapp swagger-app swagger-web swagger-manage i18n-to-local i18n-to-remote translate-job-config translate-profile-tag translate-all
