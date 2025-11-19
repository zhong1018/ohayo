/*
*
@Description:
@Author: MingQun Zhang
@Date: 2022/12/2
*
*/
package i18n

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"ohayo/internal/common/consts"

	"github.com/urfave/cli"
	"gopkg.in/yaml.v3"
)

// I18nMap 多语言map
var I18nMap map[int]map[string]map[string]string

var i18nOnce sync.Once

// InitI18n
// @Description: 初始化多语言，从YAML文件加载
// @since 2022-12-02 10:47:25
func InitI18n(ctx *cli.Context) {
	I18nMap = map[int]map[string]map[string]string{}

	// mapp 和 manage 模式都需要加载多语言配置
	if ctx.String(`g`) == "mapp" || ctx.String(`g`) == "manage" {
		i18nOnce.Do(func() {
			// 从YAML文件加载多语言配置
			// 优先尝试加载当前目录下的 locales 目录
			// 如果不存在，则尝试加载 internal/i18n/locales 目录（开发环境）
			I18nMap[consts.I18nLanguageZhCn] = loadYAML("locales/zh_cn.yaml")
			I18nMap[consts.I18nLanguageZhTw] = loadYAML("locales/zh_tw.yaml")
			I18nMap[consts.I18nLanguageJaJp] = loadYAML("locales/ja_jp.yaml")
		})
	}
}

// loadYAML
// @Description: 加载YAML配置文件
// @param filepath YAML文件路径
// @return map[string]map[string]string 多语言映射表
// @since 2024-11-14
func loadYAML(yamlPath string) map[string]map[string]string {
	// 获取当前工作目录
	wd, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("获取工作目录失败: %v", err))
	}

	// 如果当前在 cmd 目录下，需要向上一级（开发环境兼容）
	if filepath.Base(wd) == "cmd" {
		wd = filepath.Dir(wd)
		// 开发环境下，路径需要加上 internal/i18n/
		yamlPath = filepath.Join("internal/i18n", yamlPath)
	}

	// 构建完整路径
	fullPath := filepath.Join(wd, yamlPath)

	// 读取文件
	data, err := os.ReadFile(fullPath)
	if err != nil {
		panic(fmt.Sprintf("读取i18n文件失败 [%s]: %v", fullPath, err))
	}

	// 解析YAML
	var result map[string]map[string]string
	if err := yaml.Unmarshal(data, &result); err != nil {
		panic(fmt.Sprintf("解析i18n文件失败 [%s]: %v", fullPath, err))
	}

	return result
}

// I18nConvert
// @Description: 转换多语言
// @param ctx
// @param text
// @since 2024-08-23 13:50:17
func I18nConvert(lang int, text string) string {

	translateStr := text
	if lanMap, foundLang := I18nMap[lang]; foundLang {

		// 先找到完全匹配的直接返回
		if len(lanMap[consts.I18nKeyText]) > 0 {
			if msgI18n, foundMsg := lanMap[consts.I18nKeyText][text]; foundMsg {
				return msgI18n
			}
		}

		// 再处理正则
		if len(lanMap[consts.I18nKeyReg]) > 0 {
			for reg, sprint := range lanMap[consts.I18nKeyReg] {
				re := regexp.MustCompile(reg)
				matches := re.FindStringSubmatch(text)
				if len(matches) >= 2 {
					args := make([]any, len(matches[1:]))
					for i, v := range matches[1:] {
						args[i] = v
					}

					return fmt.Sprintf(sprint, args...)
				}
			}
		}
	}

	return translateStr
}
