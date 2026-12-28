package main

import (
	"blogx_server/core"
	"blogx_server/flags"
	"blogx_server/global"
	"fmt"
)

func main() {
	flags.Parse()
	fmt.Println(flags.FlagOptions)
	global.Config = core.ReadConf()
	core.InitLogrus()
	global.DB = core.InitDB()

	// logrus.Warn("xxx")
	// logrus.Debug("yyy")
	// logrus.Error("zzz")
	// logrus.Info("121")
}
