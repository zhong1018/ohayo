package command

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"ohayo/internal/common/config"
	"ohayo/pkg/traduora"

	gookitConf "github.com/gookit/config/v2"
	"github.com/urfave/cli"
	"gopkg.in/yaml.v3"
)

// TraduoraCommand 创建 Traduora 命令
func TraduoraCommand() cli.Command {
	return cli.Command{
		Name:  "traduora",
		Usage: "Traduora 翻译管理工具",
		Subcommands: []cli.Command{
			{
				Name:   "to-local",
				Usage:  "从 Traduora 同步翻译到本地",
				Action: exportTranslations,
				Before: initTraduoraConfig,
				Flags: []cli.Flag{
					envModeFlag(),
				},
			},
			{
				Name:   "to-remote",
				Usage:  "从本地同步翻译到 Traduora",
				Action: importTranslations,
				Before: initTraduoraConfig,
				Flags: []cli.Flag{
					envModeFlag(),
				},
			},
		},
	}
}

// initTraduoraConfig 初始化配置
func initTraduoraConfig(ctx *cli.Context) error {
	config.LoadConfig(ctx)
	return nil
}

// getTraduoraClient 获取 Traduora 客户端
func getTraduoraClient() (*traduora.Client, error) {
	cfg := traduora.Config{
		BaseURL:      gookitConf.String("traduora.base_url"),
		ProjectID:    gookitConf.String("traduora.project_id"),
		ClientID:     gookitConf.String("traduora.client_id"),
		ClientSecret: gookitConf.String("traduora.client_secret"),
		Username:     gookitConf.String("traduora.username"),
		Password:     gookitConf.String("traduora.password"),
	}

	// 验证必要配置
	if cfg.BaseURL == "" || cfg.ProjectID == "" || cfg.ClientID == "" ||
		cfg.ClientSecret == "" || cfg.Username == "" || cfg.Password == "" {
		return nil, fmt.Errorf("Traduora 配置不完整，请检查 config 文件")
	}

	return traduora.NewClient(cfg), nil
}

// getLocalesDir 获取本地翻译文件目录
func getLocalesDir() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("获取工作目录失败: %v", err))
	}

	// 如果当前在 cmd 目录下，需要向上一级
	if filepath.Base(wd) == "cmd" {
		wd = filepath.Dir(wd)
	}

	return filepath.Join(wd, "internal", "i18n", "locales")
}

// exportTranslations 导出翻译
func exportTranslations(ctx *cli.Context) error {
	fmt.Println("📥 开始从 Traduora 同步翻译到本地...")

	client, err := getTraduoraClient()
	if err != nil {
		return err
	}

	// 获取导出格式
	format := traduora.ExportFormat(gookitConf.String("traduora.export_format", "yamlnested"))

	// 定义语言映射 (Traduora locale code -> 本地文件名)
	localeMap := map[string]string{
		"zh_CN": "zh_cn.yaml",
		"zh_TW": "zh_tw.yaml",
		"ja_JP": "ja_jp.yaml",
	}

	localesDir := getLocalesDir()

	// 确保目录存在
	if err := os.MkdirAll(localesDir, 0755); err != nil {
		return fmt.Errorf("创建翻译目录失败: %w", err)
	}

	successCount := 0
	errorCount := 0

	// 导出每个语言
	for localeCode, fileName := range localeMap {
		fmt.Printf("  导出 %s...\n", localeCode)

		data, err := client.Export(localeCode, format)
		if err != nil {
			fmt.Printf("  ❌ 导出失败 [%s]: %v\n", localeCode, err)
			errorCount++
			continue
		}

		// 解析并重新格式化 YAML，确保正确的引号
		formattedData, err := reformatYAML(data, localeCode)
		if err != nil {
			fmt.Printf("  ❌ 格式化 YAML 失败 [%s]: %v\n", localeCode, err)
			errorCount++
			continue
		}

		// 写入文件
		filePath := filepath.Join(localesDir, fileName)
		if err := os.WriteFile(filePath, formattedData, 0644); err != nil {
			fmt.Printf("  ❌ 写入文件失败 [%s]: %v\n", fileName, err)
			errorCount++
			continue
		}

		fmt.Printf("  ✅ 成功导出到 %s\n", filePath)
		successCount++
	}

	fmt.Printf("\n📊 导出完成！成功: %d, 失败: %d\n", successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("部分导出失败")
	}

	return nil
}

// importTranslations 导入翻译
func importTranslations(ctx *cli.Context) error {
	fmt.Println("📤 开始从本地同步翻译到 Traduora...")

	client, err := getTraduoraClient()
	if err != nil {
		return err
	}

	// 获取导入格式
	format := traduora.ExportFormat(gookitConf.String("traduora.export_format", "yamlnested"))

	// 定义语言映射 (本地文件名 -> Traduora locale code)
	fileLocaleMap := map[string]string{
		"zh_cn.yaml": "zh_CN",
		"zh_tw.yaml": "zh_TW",
		"ja_jp.yaml": "ja_JP",
	}

	localesDir := getLocalesDir()
	successCount := 0
	errorCount := 0

	// 导入每个语言
	for fileName, localeCode := range fileLocaleMap {
		filePath := filepath.Join(localesDir, fileName)

		// 检查文件是否存在
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			fmt.Printf("  ⚠️  文件不存在，跳过: %s\n", filePath)
			continue
		}

		fmt.Printf("  导入 %s -> %s...\n", fileName, localeCode)

		// 读取文件内容
		fileContent, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Printf("  ❌ 读取文件失败 [%s]: %v\n", fileName, err)
			errorCount++
			continue
		}

		// 导入到 Traduora
		if err := client.Import(localeCode, fileContent, format, fileName); err != nil {
			fmt.Printf("  ❌ 导入失败 [%s]: %v\n", localeCode, err)
			errorCount++
			continue
		}

		fmt.Printf("  ✅ 成功导入 %s\n", localeCode)
		successCount++
	}

	fmt.Printf("\n📊 导入完成！成功: %d, 失败: %d\n", successCount, errorCount)

	if errorCount > 0 {
		return fmt.Errorf("部分导入失败")
	}

	return nil
}

// reformatYAML 重新格式化 YAML，确保所有键值都有正确的引号
func reformatYAML(data []byte, locale string) ([]byte, error) {
	// 先尝试解析为通用接口以查看结构
	var rawContent interface{}
	if err := yaml.Unmarshal(data, &rawContent); err != nil {
		return nil, fmt.Errorf("解析 YAML 失败: %w", err)
	}

	// 尝试将接口转换为我们需要的结构
	content := make(map[string]map[string]string)

	if contentMap, ok := rawContent.(map[string]interface{}); ok {
		for section, sectionData := range contentMap {
			if sectionMap, ok := sectionData.(map[string]interface{}); ok {
				content[section] = make(map[string]string)
				for key, value := range sectionMap {
					// 处理不同类型的值
					switch v := value.(type) {
					case string:
						// 简单字符串值
						cleanKey := cleanYAMLKey(key)
						content[section][cleanKey] = v

					case map[string]interface{}:
						// 嵌套 map（因为 YAML 中键包含 :\n 导致的嵌套）
						// 需要重新组合完整的键
						for subKey, subValue := range v {
							if strValue, ok := subValue.(string); ok {
								// 重组完整的键：父键 + 子键
								fullKey := key + ":" + subKey
								cleanKey := cleanYAMLKey(fullKey)
								content[section][cleanKey] = strValue
							}
						}

					case int, int64, float64:
						// 数字类型转字符串
						cleanKey := cleanYAMLKey(key)
						content[section][cleanKey] = fmt.Sprintf("%v", v)
					}
				}
			}
		}
	} else {
		return nil, fmt.Errorf("YAML 格式不正确，无法解析为预期结构")
	}

	// 构建格式化的 YAML
	var buf bytes.Buffer

	// 添加文件头注释（根据内容判断语言）
	if strings.Contains(string(data), "Traditional Chinese") || strings.Contains(string(data), "繁体") {
		buf.WriteString("# 繁体中文翻译配置\n# Traditional Chinese Translation Configuration\n\n")
	} else if strings.Contains(string(data), "简体") || strings.Contains(string(data), "Simplified Chinese") {
		buf.WriteString("# 简体中文翻译配置\n# Simplified Chinese Translation Configuration\n\n")
	} else if strings.Contains(string(data), "日本語") || strings.Contains(string(data), "Japanese") {
		buf.WriteString("# 日本語翻译配置\n# Japanese Translation Configuration\n\n")
	}

	// 先写 text 部分
	if textMap, ok := content["text"]; ok && len(textMap) > 0 {
		buf.WriteString("text:\n")

		// 对 key 排序以保持一致的顺序
		keys := make([]string, 0, len(textMap))
		for key := range textMap {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			value := textMap[key]
			// 确保键和值都有双引号
			buf.WriteString(fmt.Sprintf("  \"%s\": \"%s\"\n", escapeYAMLString(key), escapeYAMLString(value)))
		}
		buf.WriteString("\n")
	}

	// 再写 regex 部分
	if regexMap, ok := content["regex"]; ok && len(regexMap) > 0 {
		buf.WriteString("# 正则匹配文案转换\nregex:\n")

		// 对 key 排序以保持一致的顺序
		keys := make([]string, 0, len(regexMap))
		for key := range regexMap {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			value := regexMap[key]
			// 正则表达式和值都需要双引号
			buf.WriteString(fmt.Sprintf("  \"%s\": \"%s\"\n", escapeYAMLString(key), escapeYAMLString(value)))
		}
	}

	return buf.Bytes(), nil
}

// escapeYAMLString 转义 YAML 字符串中的特殊字符
func escapeYAMLString(s string) string {
	// 注意：必须先替换反斜杠，再替换双引号
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	// 保持其他特殊字符原样（冒号、换行符等在双引号内是安全的）
	return s
}

// cleanYAMLKey 清理 YAML 键中的换行符和多余空格
// Traduora 的 regex 键可能包含换行符，导致被解析为嵌套结构
// 例如：父键 "^与「(" + 子键 "+)」聊天$" 重组后为 "^与「(:+)」聊天$"
// 需要将 ":+" 替换为 ".+"
func cleanYAMLKey(key string) string {
	// 替换正则表达式中的 ":+" 为 ".+"
	// 这样 "^与「(:+)」聊天$" 变成 "^与「(.+)」聊天$"
	key = strings.ReplaceAll(key, ":+", ".+")

	// 也处理可能还存在的 ":\n" 格式（向后兼容）
	key = strings.ReplaceAll(key, ":\n", ".")

	// 移除多余的空白字符
	key = strings.TrimSpace(key)

	// 处理可能存在的多个连续空格
	for strings.Contains(key, "  ") {
		key = strings.ReplaceAll(key, "  ", " ")
	}

	return key
}
