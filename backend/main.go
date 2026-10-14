package main

import (
	"fmt"

	"sport/config"
	"sport/core"
	"sport/route"
	"sport/server"
)

func main() {
	err := core.InitApp()
	if err != nil {
		core.LogStartupError(err)
		return
	}

	var engine = server.CreateGinEngine()
	route.Route(engine)

	var webPort = config.GetEnv(config.WebPortEnv, config.WebPortDefault)
	err = engine.Run(fmt.Sprintf(":%s", webPort))
	if err != nil {
		core.LogStartupError(err)
		return
	}

	fmt.Printf("启动成功，请不要关闭本窗口，在浏览器中访问: http://localhost:%s/", webPort)
	fmt.Println()
}
