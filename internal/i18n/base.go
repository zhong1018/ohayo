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
	"regexp"
	"sync"

	"ohayo/internal/common/consts"
	"ohayo/internal/i18n/mapp"

	"github.com/urfave/cli"
)

// I18nMap 多语言map
var I18nMap map[int]map[string]map[string]string

var i18nOnce sync.Once

// InitI18n
// @Description:
// @since 2022-12-02 10:47:25
func InitI18n(ctx *cli.Context) {
	I18nMap = map[int]map[string]map[string]string{}

	if ctx.String(`g`) == "app" {
		i18nOnce.Do(func() {
			I18nMap[consts.I18nLanguageZhTw] = mapp.InitZhTw()
			I18nMap[consts.I18nLanguageZhCn] = mapp.InitZhCn()
		})
	}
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
