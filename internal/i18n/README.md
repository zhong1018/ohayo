# i18n 多语言系统

## 📖 概述

本项目的多语言系统已从硬编码的 Go Map 迁移至 YAML 配置文件，支持更灵活的维护和扩展。

## 🌍 支持的语言

- **简体中文** (`zh_cn.yaml`) - `consts.I18nLanguageZhCn = 2`
- **繁体中文** (`zh_tw.yaml`) - `consts.I18nLanguageZhTw = 1`
- **日本語** (`ja_jp.yaml`) - `consts.I18nLanguageJaJp = 3`

## 📁 文件结构

```
internal/i18n/
├── base.go              # 核心逻辑和YAML加载
├── base_test.go         # 单元测试
├── README.md            # 本文档
└── locales/
    ├── zh_cn.yaml       # 简体中文翻译
    ├── zh_tw.yaml       # 繁体中文翻译
    └── ja_jp.yaml       # 日语翻译
```

## 🚀 使用方法

### 1. Service层返回错误

**无需改动！** 继续使用 `errors.New()` 即可：

```go
// internal/service/avtivity.go
func (s *ActivityService) CheckActivity(activityId int) error {
    var activity model.Activity
    if err := s.db.Where("id = ?", activityId).First(&activity).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return errors.New("活动不存在")  // ← 无需改动
        }
        return err
    }
    return nil
}
```

### 2. API层返回响应

**无需改动！** 继续使用 `resp.FailWithMessage()` 即可：

```go
// internal/api/mapp/activity.go
func DetailActivity(ctx *gin.Context) {
    if err := logic.GetActivityDetail(); err != nil {
        resp.FailWithMessage(ctx, err.Error())  // ← 自动翻译
        return
    }
}
```

### 3. 自动翻译流程

```
errors.New("活动不存在")
    ↓
resp.FailWithMessage(ctx, "活动不存在")
    ↓
MsgTranslate(ctx, "活动不存在")
    ↓
i18n.I18nConvert(lang, "活动不存在")
    ↓
查找 I18nMap[lang]["text"]["活动不存在"]
    ↓
返回对应语言翻译：
  - 简体中文: "活动不存在"
  - 繁体中文: "活動不存在"
  - 日语: "イベントが存在しません"
```

## 📝 添加新翻译

### 方式一：编辑YAML文件（推荐）

直接编辑对应语言的YAML文件：

```yaml
# locales/zh_cn.yaml
text:
  "新的错误信息": "新的错误信息的翻译"
  "用户余额不足": "用户余额不足，请充值"
```

### 方式二：批量添加

使用任何文本编辑器打开YAML文件，按照现有格式添加即可：

```yaml
text:
  # 新功能模块
  "功能未开放": "功能未开放"
  "权限不足": "权限不足，请联系管理员"
  "操作频繁": "操作过于频繁，请稍后再试"
```

## 🔧 YAML格式说明

### 基本结构

```yaml
# 固定文本翻译
text:
  "原文": "译文"
  "系统错误": "系統錯誤，請重試"  # 繁体中文
  
# 正则表达式翻译
regex:
  "^与「(.+)」聊天$": "与「%v」聊天"
```

### 注意事项

1. **引号必须使用双引号** `""`
2. **冒号后必须有空格** `"key": "value"`
3. **支持中文注释** 使用 `#` 开头
4. **保持缩进一致** 使用2个空格
5. **特殊字符需转义** 如 `\"` 表示引号

## 🌟 特性

### 1. 精确匹配

完全匹配原文，直接返回译文：

```go
I18nConvert(lang, "用户不存在")
// 简体中文: "用户不存在"
// 繁体中文: "使用者不存在"
// 日语: "ユーザーが存在しません"
```

### 2. 正则匹配

支持正则表达式动态替换：

```go
I18nConvert(lang, "与「张三」聊天")
// 匹配正则: ^与「(.+)」聊天$
// 提取参数: "张三"
// 返回: 与「张三」聊天
```

### 3. 兜底机制

未找到翻译时，返回原文：

```go
I18nConvert(lang, "未定义的错误")
// 返回: "未定义的错误" (原文)
```

## 📊 统计信息

当前翻译覆盖率：

| 语言 | 文本翻译 | 正则规则 | 文件 |
|------|---------|---------|------|
| 简体中文 | 81 条 | 1 条 | zh_cn.yaml |
| 繁体中文 | 81 条 | 1 条 | zh_tw.yaml |
| 日本語 | 81 条 | 1 条 | ja_jp.yaml |

## 🔍 查找未翻译文本

在项目中查找所有 `errors.New()` 调用：

```bash
grep -r "errors.New(" internal/ | grep -v "_test.go"
```

## ⚠️ 迁移说明

### 已完成

- ✅ 创建YAML配置文件（3个语言）
- ✅ 修改 `base.go` 支持YAML加载
- ✅ 删除旧的硬编码文件 `mapp/*.go`
- ✅ 添加 `gopkg.in/yaml.v3` 依赖
- ✅ 迁移所有现有翻译（81条）

### 无需修改

- ✅ Service层代码（`errors.New()` 保持不变）
- ✅ API层代码（`resp.FailWithMessage()` 保持不变）
- ✅ 翻译逻辑（`I18nConvert()` 保持不变）

## 🎯 最佳实践

1. **统一错误信息** - 相同含义使用相同原文
2. **简洁明了** - 错误信息保持简短易懂
3. **及时更新** - 新增错误信息及时添加翻译
4. **保持一致** - 三个语言的翻译数量应保持一致
5. **定期检查** - 使用 Python 验证YAML格式

## 🛠️ 维护工具

### 验证YAML格式

```bash
python3 -c "import yaml; yaml.safe_load(open('internal/i18n/locales/zh_cn.yaml'))"
```

### 统计翻译数量

```bash
python3 -c "
import yaml
with open('internal/i18n/locales/zh_cn.yaml') as f:
    data = yaml.safe_load(f)
    print(f'Text: {len(data[\"text\"])}')
    print(f'Regex: {len(data[\"regex\"])}')
"
```

## 📞 联系方式

如有问题请联系开发团队。

