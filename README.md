# 项目名称
* Ohayo项目-服务端

## 使用方式
* 提供API供Ohayo-WEB及后台接口

## 运行版本要求
* golang1.22.2

## 项目负责人
* 张铭群、钟育霖

## 使用方式
* 配置文件区分
    * 将cmd文件夹下config.sample.json复制一份根据所在环境重命名
        * 本地环境
            * config.local.json
        * 测试环境
            * config.test.json
        * 正式环境
            * config.release.json
* 启动命令
    * ./tmp/main api -e debug -g app
* 启动参数
    * -e 指定当前环境模式 可选 debug(默认)/test/release
    * -g 指定当前执行分组路由 可选 app(默认)

* 当下部署方式
    * 通过执行如下命令或者 运行 makefile build
    * cd cmd && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o paradiseai main.go
    * // 上传 paradiseai 可执行文件到服务器替换

## Swagger文档生成
* 项目使用Swagger自动生成API文档，便于前后端接口对接和测试
* 使用方法
    * 确保已安装Swag工具：
        * 如未安装，脚本会自动安装：`go install github.com/swaggo/swag/cmd/swag@latest`
    * 生成Swagger文档
        * 生成所有模块文档：`sh ./docs/swagger.sh -m all`
        * 生成特定模块文档：
            * App模块：`sh ./docs/swagger.sh -m app`
            * Web模块：`sh ./docs/swagger.sh -m web`
            * Manage模块：`sh ./docs/swagger.sh -m manage`
            * Callback模块：`sh ./docs/swagger.sh -m callback`
            * Cron模块：`sh ./docs/swagger.sh -m cron`
    * 生成的文档位于 `docs/{module}/swagger.json`，可导入API测试工具（如Apifox）使用
* API注释规范
    * 在API函数上方添加Swagger格式的注释
    * 基本格式示例：
      ```go
      // GetUserInfo godoc
      // @Summary 获取用户信息
      // @Description 获取用户基本信息接口
      // @Tags user
      // @Accept json
      // @Produce json
      // @Param id query int true "用户ID"
      // @Success 200 {object} resp.Response{data=model.User} "成功"
      // @Router /mapp/user/info [get]
      // @Security ApiKeyAuth
      ```
    * 详细规范请参考 `docs/swagger_guide.md`
