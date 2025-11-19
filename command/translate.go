package command

import (
	"fmt"
	"ohayo/internal/common/config"
	"ohayo/internal/common/global"
	"ohayo/internal/model"
	"ohayo/pkg/wslogger"

	"github.com/bregydoc/gtranslate"
	"github.com/urfave/cli"
)

/**
@Description: 翻译命令 - 用于翻译job_config和profile_tag
@Author: claude
@Date: 2025-11-19
**/

// TranslateCommand 翻译命令
func TranslateCommand() cli.Command {
	translateCommand := cli.Command{
		Name:   `translate`,
		Usage:  `翻译job_config和profile_tag到日语`,
		Action: runTranslate,
		Subcommands: []cli.Command{
			{
				Name:   `job_config`,
				Usage:  `翻译职业配置`,
				Action: translateJobConfig,
				Flags: []cli.Flag{
					envModeFlag(),
				},
				Before: initializeForTranslate,
			},
			{
				Name:   `profile_tag`,
				Usage:  `翻译个人资料标签`,
				Action: translateProfileTag,
				Flags: []cli.Flag{
					envModeFlag(),
				},
				Before: initializeForTranslate,
			},
			{
				Name:   `all`,
				Usage:  `翻译所有数据`,
				Action: translateAll,
				Flags: []cli.Flag{
					envModeFlag(),
				},
				Before: initializeForTranslate,
			},
		},
	}
	return translateCommand
}

// initializeForTranslate 初始化翻译命令
var configLoaded bool

func initializeForTranslate(ctx *cli.Context) error {
	if !configLoaded {
		config.LoadConfig(ctx)
		initDB()
		configLoaded = true
	}
	return nil
}

// runTranslate 默认action - 翻译所有数据
func runTranslate(ctx *cli.Context) {
	if ctx.NArg() == 0 {
		fmt.Println("请指定要翻译的内容: job_config | profile_tag | all")
		fmt.Println("示例: ./ohayo translate job_config")
		return
	}
}

// translateJobConfig 翻译职业配置
func translateJobConfig(ctx *cli.Context) {
	wslogger.Info("开始翻译职业配置...")

	var jobConfigs []model.JobConfig
	if err := global.DB.Find(&jobConfigs).Error; err != nil {
		wslogger.Errorf("查询职业配置失败: %v", err)
		return
	}

	wslogger.Infof("找到 %d 条职业配置记录", len(jobConfigs))

	successCount := 0
	failCount := 0

	for _, jc := range jobConfigs {
		// 检查是否已翻译
		var dbRecord model.JobConfig
		if err := global.DB.Where("id = ?", jc.ID).First(&dbRecord).Error; err != nil {
			wslogger.Errorf("查询记录失败: %v", err)
			failCount++
			continue
		}

		// 如果name_jp字段已有值，跳过
		if dbRecord.NameJp != "" {
			wslogger.Infof("ID %d: 已有日语翻译，跳过 (名称: %s)", jc.ID, jc.Name)
			continue
		}

		// 翻译为日语
		jpText, err := gtranslate.TranslateWithParams(jc.Name, gtranslate.TranslationParams{
			From: "zh-CN",
			To:   "ja",
		})
		if err != nil {
			wslogger.Errorf("ID %d 翻译失败 (%s -> ja): %v", jc.ID, jc.Name, err)
			failCount++
			continue
		}

		wslogger.Infof("ID %d: %s -> %s", jc.ID, jc.Name, jpText)

		// 更新数据库
		if err := global.DB.Model(&model.JobConfig{}).Where("id = ?", jc.ID).Update("name_jp", jpText).Error; err != nil {
			wslogger.Errorf("更新记录失败 ID %d: %v", jc.ID, err)
			failCount++
			continue
		}

		successCount++
	}

	wslogger.Infof("职业配置翻译完成！成功: %d, 失败: %d", successCount, failCount)
}

// translateProfileTag 翻译个人资料标签
func translateProfileTag(ctx *cli.Context) {
	wslogger.Info("开始翻译个人资料标签...")

	var profileTags []model.ProfileTag
	if err := global.DB.Find(&profileTags).Error; err != nil {
		wslogger.Errorf("查询个人资料标签失败: %v", err)
		return
	}

	wslogger.Infof("找到 %d 条个人资料标签记录", len(profileTags))

	successCount := 0
	failCount := 0

	for _, pt := range profileTags {
		// 检查是否已翻译
		var dbRecord model.ProfileTag
		if err := global.DB.Where("id = ?", pt.ID).First(&dbRecord).Error; err != nil {
			wslogger.Errorf("查询记录失败: %v", err)
			failCount++
			continue
		}

		// 如果title_jp字段已有值，跳过
		if dbRecord.TitleJp != "" {
			wslogger.Infof("ID %d: 已有日语翻译，跳过 (标题: %s)", pt.ID, pt.Title)
			continue
		}

		// 翻译为日语
		jpText, err := gtranslate.TranslateWithParams(pt.Title, gtranslate.TranslationParams{
			From: "zh-CN",
			To:   "ja",
		})
		if err != nil {
			wslogger.Errorf("ID %d 翻译失败 (%s -> ja): %v", pt.ID, pt.Title, err)
			failCount++
			continue
		}

		wslogger.Infof("ID %d: %s -> %s", pt.ID, pt.Title, jpText)

		// 更新数据库
		if err := global.DB.Model(&model.ProfileTag{}).Where("id = ?", pt.ID).Update("title_jp", jpText).Error; err != nil {
			wslogger.Errorf("更新记录失败 ID %d: %v", pt.ID, err)
			failCount++
			continue
		}

		successCount++
	}

	wslogger.Infof("个人资料标签翻译完成！成功: %d, 失败: %d", successCount, failCount)
}

// translateAll 翻译所有数据
func translateAll(ctx *cli.Context) {
	wslogger.Info("开始翻译所有数据...")

	translateJobConfig(ctx)
	fmt.Println("")
	translateProfileTag(ctx)

	wslogger.Info("所有翻译任务完成！")
}
