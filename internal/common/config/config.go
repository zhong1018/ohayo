package config

import (
	"ohayo/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/gookit/config/v2"
	"github.com/gookit/config/v2/yamlv3"
	"github.com/urfave/cli"
)

// LoadConfig
// @Description:
// @param ctx
func LoadConfig(ctx *cli.Context) {
	config.WithOptions(config.ParseEnv)
	config.AddDriver(yamlv3.Driver)
	confStr := getConfig(ctx)
	if err := config.LoadStrings(`json`, confStr); err != nil {
		panic(err)
	}
}

func getConfig(ctx *cli.Context) string {
	var confStr string
	switch ctx.String(`e`) {
	case gin.DebugMode:
		confStr = utils.ReadFile(`./config.local.json`)
	case gin.TestMode:
		confStr = utils.ReadFile(`./config.test.json`)
	case gin.ReleaseMode:
		confStr = utils.ReadFile(`./config.release.json`)
	}

	return confStr
}
