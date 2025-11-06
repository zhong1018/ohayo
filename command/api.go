package command

import (
	"flag"

	"ohayo/internal"

	"github.com/gin-gonic/gin"
	"github.com/urfave/cli"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/10/31
**/

// DefaultApiCommand
// @Description: 默认的api模式
// @return cli.Command
func DefaultApiCommand() cli.Command {
	defaultWebCommand := cli.Command{
		Name:   `api`,
		Usage:  `Api接口`,
		Action: runApi,
		Before: initialize,
		Flags: []cli.Flag{
			envModeFlag(),
			groundFlag(),
		},
	}
	return defaultWebCommand
}

func runApi(ctx *cli.Context) {
	env := ctx.String(`e`)
	flag.Parse()
	gin.SetMode(env)
	internal.Run(ctx)
}
