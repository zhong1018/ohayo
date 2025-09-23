# Swagger API文档指南

## 简介

本项目使用Swagger自动生成API文档。Swagger是一个强大的API文档工具，它可以根据代码中的注释自动生成API文档。

## 如何生成Swagger文档

项目提供了一个脚本来生成Swagger文档，可以按模块生成：

```bash
# 生成所有模块的文档
./docs/swagger.sh

# 生成特定模块的文档（app, web, manage）
./docs/swagger.sh -m app
./docs/swagger.sh -m web
./docs/swagger.sh -m manage
```

生成的文档位于`docs/{module}/swagger.json`，可以导入到API测试工具（如Apifox）中使用。

## API注释格式

为了正确生成Swagger文档，需要按照特定格式编写API注释。以下是一个示例：

```go
// GetUserAccountRecordList godoc
// @Summary 获取用户账户流水记录列表
// @Description 获取用户账户流水记录列表接口
// @Tags account
// @Accept json
// @Produce json
// @Param data body requestApp.ListAccountRecordReq true "请求参数"
// @Success 200 {object} resp.Response{data=[]map[string]interface{}} "成功"
// @Router /mapp/account/get_user_account_record_list [post]
// @Security ApiKeyAuth
```

### 常用注释标签

- `@Summary`: API接口简短描述
- `@Description`: API接口详细描述
- `@Tags`: API分组标签
- `@Accept`: 接收的数据格式（如json, xml）
- `@Produce`: 返回的数据格式（如json, xml）
- `@Param`: 参数描述，格式为 `@Param 参数名 参数位置 数据类型 是否必须 "描述" 其他属性`
  - 参数位置：path, query, header, body, formData
  - 数据类型：string, integer, number, boolean, array, object
  - 是否必须：true, false
- `@Success`: 成功响应描述，格式为 `@Success 状态码 {响应类型} 响应对象 "描述"`
- `@Failure`: 失败响应描述，格式同上
- `@Router`: API路由，格式为 `@Router 路径 [HTTP方法]`
- `@Security`: 安全验证方式

## 注意事项

1. 确保在每个API函数上方添加完整的Swagger注释
2. 确保请求和响应结构体有明确的字段注释
3. 生成文档前确保代码编译通过
