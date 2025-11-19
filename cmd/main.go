package main

import (
	"os"

	"ohayo/command"

	"github.com/urfave/cli"
)

func main() {
	cliApp := cli.NewApp()
	cliApp.Name = `create by GO`
	cliApp.Usage = `[ohayo]AI陪聊服务端`
	cliApp.Commands = getCommands()
	cliApp.Flags = append(cliApp.Flags, []cli.Flag{}...)
	err := cliApp.Run(os.Args)
	if err != nil {
		panic(err)
	}
}

/**
@Description:
@Author: MingQun Zhang
@Date: 2022/10/31
**/

func getCommands() []cli.Command {

	var commandList []cli.Command
	commandList = append(
		commandList,
		command.DefaultApiCommand(),
		command.GenCommand(),
		command.TraduoraCommand(),
		command.TranslateCommand(),
	)

	return commandList
}
