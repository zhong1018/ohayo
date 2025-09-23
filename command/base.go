package command

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"ohayo/pkg/aws"

	"ohayo/internal/common/config"
	"ohayo/internal/common/global"
	"ohayo/internal/i18n"
	"ohayo/pkg/env"
	"ohayo/pkg/feishu_msg"
	"ohayo/pkg/logger"
	"ohayo/pkg/orm"
	"ohayo/pkg/redis"
	"ohayo/pkg/wslogger"

	"github.com/gin-gonic/gin"
	gookitConf "github.com/gookit/config/v2"
	"github.com/json-iterator/go/extra"
	"github.com/urfave/cli"
	"gorm.io/gorm"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/10/31
**/

func envModeFlag() cli.Flag {
	return cli.StringFlag{
		Name:  `env,e`,
		Value: `debug`,
		Usage: `运行环境: ` + gin.DebugMode + `|` + gin.TestMode + `|` + gin.ReleaseMode,
	}
}

func groundFlag() cli.Flag {
	return cli.StringFlag{
		Name:  `ground,g`,
		Value: `app`,
		Usage: `运行路由分组: app|manage|cron|web`,
	}
}

// initDB
// @Description:
func initDB() {
	var err error

	// 连接新库
	dbConfig := orm.Config{}
	if err = gookitConf.BindStruct(`db`, &dbConfig); err != nil {
		panic(err)
	}
	global.DB, err = orm.NewOrm(`default`, dbConfig)
	if err != nil {
		panic(err)
	}

	orm.HandleDBError(global.DB, handleDBError)
}

func initRedis() {

	var err error
	rdsConfig := redis.Config{}

	if err = gookitConf.BindStruct(`redis`, &rdsConfig); err != nil {
		panic(err)
	}

	global.RdsMap, err = redis.NewRedisList(rdsConfig)
	if err != nil {
		panic(err)
	}
	global.Rds = global.RdsMap.GetAlias(rdsConfig.DbAlias)

	keyPrefix := gookitConf.String(`redis.prefix`)
	if keyPrefix != "" {
		global.RdsPrefix = keyPrefix + ":"
	}
}

func initialize(ctx *cli.Context) error {
	config.LoadConfig(ctx)
	extra.RegisterFuzzyDecoders() // json 转 struct 字符串和数字可以转化

	i18n.InitI18n(ctx)
	initDB()
	initRedis()
	initLogger()
	initAwsR2Client()

	feishu_msg.SendMsgSync(fmt.Sprintf("[%s]%s %s 服务启动成功~", ctx.Command.Name, ctx.String(`g`), ctx.Command.Usage))
	terminal(ctx)

	return nil
}

func initializeForDl(ctx *cli.Context) error {
	config.LoadConfig(ctx)
	extra.RegisterFuzzyDecoders() // json 转 struct 字符串和数字可以转化

	i18n.InitI18n(ctx)
	initLogger()

	feishu_msg.SendMsgSync(fmt.Sprintf("[%s]%s %s 服务启动成功~", ctx.Command.Name, ctx.String(`g`), ctx.Command.Usage))
	terminal(ctx)

	return nil
}

func initAwsR2Client() {
	aws.InitR2(aws.S3Config{
		Region:          gookitConf.String("r2_aws.region"),
		Bucket:          gookitConf.String("r2_aws.bucket"),
		AccessKeyId:     gookitConf.String("r2_aws.access_key_id"),
		SecretAccessKey: gookitConf.String("r2_aws.secret_access_key"),
	}, gookitConf.String(`r2_aws.account_id`), gookitConf.String(`r2_aws.file_url`))
}

func initLogger() {

	// 初始化日志
	logger.InitLogger(`./logs/`+gookitConf.String(`app.name`), `system.log`, 10, 15)
}

// terminal
// @Description:
// @since 2024-04-30 10:50:49
func terminal(ctx *cli.Context) {
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		select {
		case sig := <-c:
			feishu_msg.SendMsgSync(fmt.Sprintf("[%s]%s %s 服务中止退出!!!(%s)", ctx.Command.Name, ctx.String(`g`), ctx.Command.Usage, sig.String()))
		}
	}()
}

// handleDBError
// @Description: 处理数据库错误
// @param db
// @since 2024-06-21 11:52:26
func handleDBError(db *gorm.DB) {
	if db.Error != nil && !errors.Is(db.Error, gorm.ErrRecordNotFound) {
		msg := fmt.Sprintf("sql err: %v, stark: %v", db.Error, string(debug.Stack()))
		wslogger.Error(msg)
		feishu_msg.SendMsg(msg)

		// 如果是生产环境 替换成统一错误
		if env.IsRelease(global.Env) {
			db.Error = errors.New("系统错误")
		}
	}
}
