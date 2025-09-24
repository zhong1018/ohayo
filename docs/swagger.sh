#!/bin/bash

# 默认模块
MODULE="all"

# 解析命令行参数
while getopts ":m:" opt; do
  case $opt in
    m)
      MODULE=$OPTARG
      ;;
    \?)
      echo "Invalid option: -$OPTARG" >&2
      exit 1
      ;;
    :)
      echo "Option -$OPTARG requires an argument." >&2
      exit 1
      ;;
  esac
done

# 确保Swag工具已安装
if ! command -v ~/go/bin/swag &> /dev/null; then
    echo "Swag工具未找到，正在安装..."
    go install github.com/swaggo/swag/cmd/swag@latest
fi

SWAG_CMD=~/go/bin/swag

# 创建docs目录（如果不存在）
mkdir -p ./app
mkdir -p ./mapp
mkdir -p ./web
mkdir -p ./manage
mkdir -p ./callback
mkdir -p ./cron

# 获取项目根目录的绝对路径
PROJECT_ROOT=$(cd $(dirname $0)/.. && pwd)

# 为各模块创建或移动swagger.go文件到对应的API目录
create_or_move_swagger_file() {
    local module=$1
    local dst_file="$PROJECT_ROOT/docs/$module/swagger.go"

    if [ ! -f "$dst_file" ]; then
        echo "警告: $dst_file 不存在，将在docs/$module/目录创建新的swagger.go文件"
        # 如果源文件不存在，创建一个基本的swagger.go文件
        mkdir -p "$(dirname $dst_file)"
        cat > "$dst_file" << 'EOF'
package PLACEHOLDER

// @title EchoAI PLACEHOLDER API
// @version 1.0
// @description EchoAI PLACEHOLDER模块 API 接口文档
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.echoai.com/support
// @contact.email support@echoai.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8090
// @BasePath /
// @schemes http https

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
EOF
        # 替换占位符
        sed -i "" "s/PLACEHOLDER/${module}/g" "$dst_file"
        # 首字母大写模块名（用于标题）
        module_cap=$(echo "${module}" | awk '{print toupper(substr($0,1,1))substr($0,2)}')
        sed -i "" "s/PLACEHOLDER API/${module_cap} API/g" "$dst_file"
    fi
}

case $MODULE in
    "app")
        echo "生成App模块的Swagger文档..."
        create_or_move_swagger_file "app"
        cd $PROJECT_ROOT/internal/api/mapp && $SWAG_CMD init --generalInfo="../../../docs/mapp/swagger.go" --dir="./,../../model,../../request,../../request/mapp,../../response/app,../../common/resp" --output="../../../docs/mapp" --outputTypes=json
        ;;
    "mapp")
        echo "生成MiniApp模块的Swagger文档..."
        create_or_move_swagger_file "mapp"
        cd $PROJECT_ROOT/internal/api/mapp && $SWAG_CMD init --generalInfo="../../../docs/mapp/swagger.go" --dir="./,../../model,../../request,../../request/mapp,../../response/mapp,../../common/resp" --output="../../../docs/mapp" --outputTypes=json
        ;;
    "web")
        echo "生成Web模块的Swagger文档..."
        create_or_move_swagger_file "web"
        cd $PROJECT_ROOT/internal/api/web && $SWAG_CMD init --generalInfo="../../../docs/web/swagger.go" --dir="./,../../request,../../request/web,../../response/web,../../common/resp" --output="../../../docs/web" --outputTypes=json
        ;;
    "manage")
        echo "生成Manage模块的Swagger文档..."
        create_or_move_swagger_file "manage"
        cd $PROJECT_ROOT/internal/api/manage && $SWAG_CMD init --generalInfo="../../../docs/manage/swagger.go" --dir="./,../../request,../../request,../../request/manage,../../response/manage,../../common/resp" --output="../../../docs/manage" --outputTypes=json
        ;;
    "callback")
        echo "生成Callback模块的Swagger文档..."
        create_or_move_swagger_file "callback"
        cd $PROJECT_ROOT/internal/api/callback && $SWAG_CMD init --generalInfo="../../../docs/callback/swagger.go" --dir="./,../../model,../../request,../../common/resp" --output="../../../docs/callback" --outputTypes=json
        ;;
    "cron")
        echo "生成Cron模块的Swagger文档..."
        create_or_move_swagger_file "cron"
        cd $PROJECT_ROOT/internal/api/cron && $SWAG_CMD init --generalInfo="../../../docs/cron/swagger.go" --dir="./,../../model,../../request,../../request/cron,../../common/resp" --output="../../../docs/cron" --outputTypes=json
        ;;
    "all")
        echo "生成所有模块的Swagger文档..."

        echo "生成App模块的Swagger文档..."
        create_or_move_swagger_file "app"
        cd $PROJECT_ROOT/internal/api/mapp && $SWAG_CMD init --generalInfo="../../../docs/mapp/swagger.go" --dir="./,../../model,../../request,../../request/mapp,../../response/mapp,../../common/resp" --output="../../../docs/mapp" --outputTypes=json

        echo "生成MiniApp模块的Swagger文档..."
        create_or_move_swagger_file "mapp"
        cd $PROJECT_ROOT/internal/api/mapp && $SWAG_CMD init --generalInfo="../../../docs/mapp/swagger.go" --dir="./,../../model,../../request,../../request/mapp,../../response/mapp,../../common/resp" --output="../../../docs/mapp" --outputTypes=json

        echo "生成Web模块的Swagger文档..."
        create_or_move_swagger_file "web"
        cd $PROJECT_ROOT/internal/api/web && $SWAG_CMD init --generalInfo="../../../docs/web/swagger.go" --dir="./,../../request,../../request/web,../../response/web,../../common/resp" --output="../../../docs/web" --outputTypes=json

        echo "生成Manage模块的Swagger文档..."
        create_or_move_swagger_file "manage"
        cd $PROJECT_ROOT/internal/api/manage && $SWAG_CMD init --generalInfo="../../../docs/manage/swagger.go" --dir="./,../../request,../../request,../../request/manage,../../response/manage,../../common/resp" --output="../../../docs/manage" --outputTypes=json

        echo "生成Callback模块的Swagger文档..."
        create_or_move_swagger_file "callback"
        cd $PROJECT_ROOT/internal/api/callback && $SWAG_CMD init --generalInfo="../../../docs/callback/swagger.go" --dir="./,../../model,../../request,../../common/resp" --output="../../../docs/callback" --outputTypes=json

        echo "生成Cron模块的Swagger文档..."
        create_or_move_swagger_file "cron"
        cd $PROJECT_ROOT/internal/api/cron && $SWAG_CMD init --generalInfo="../../../docs/cron/swagger.go" --dir="./,../../model,../../request,../../request/cron,../../common/resp" --output="../../../docs/cron" --outputTypes=json
        ;;
    *)
        echo "未知模块: $MODULE"
        echo "可用模块: app, mapp, web, manage, all"
        exit 1
        ;;
esac

echo "Swagger文档生成完成！"
