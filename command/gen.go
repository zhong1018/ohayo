package command

import (
	"os"

	"ohayo/internal/common/global"

	"github.com/urfave/cli"
	"gorm.io/gen"

	_ "gorm.io/gen"
)

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/11/21
**/

// GenCommand
// @Description:
// @return cli.Command
func GenCommand() cli.Command {
	genCommand := cli.Command{
		Name:   `gen`,
		Usage:  `生成gorm`,
		Action: runGen,
		Before: initialize,
		Flags: []cli.Flag{
			envModeFlag(),
			groundFlag(),
		},
	}
	return genCommand
}

func runGen(ctx *cli.Context) {
	g := gen.NewGenerator(gen.Config{
		OutPath: "./dal/query",
		Mode:    gen.WithoutContext | gen.WithDefaultQuery | gen.WithQueryInterface, // generate mode
		/* Mode: gen.WithoutContext|gen.WithDefaultQuery*/
		// if you want the nullable field generation property to be pointer type, set FieldNullable true
		FieldNullable:     true,
		FieldCoverable:    true,
		FieldSignable:     true,
		FieldWithTypeTag:  true,
		FieldWithIndexTag: true,
		// if you want to generate index tags from database, set FieldWithIndexTag true
		/* FieldWithIndexTag: true,*/
		// if you want to generate type tags from database, set FieldWithTypeTag true
		/* FieldWithTypeTag: true,*/
		// if you need unit tests for query code, set WithUnitTest true
		// WithUnitTest: true,
	})
	g.UseDB(global.DB)
	tables := g.GenerateAllTable()
	g.ApplyBasic(tables...)
	g.Execute()
	os.Exit(1)
}
