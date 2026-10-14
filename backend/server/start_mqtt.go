package server

import (
	"fmt"

	"sport/config"
	"sport/core"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
)

func StartMqtt() {
	server := mqtt.New(nil)
	var err = server.AddHook(new(auth.AllowHook), nil) // Allow all connections.
	if err != nil {
		core.LogStartupError(err)
		return
	}

	var mqttWebsocketPort = config.GetEnv(config.MqttWebsocketPortEnv, config.MqttWebsocketPortDefault)
	var webSocketListener = listeners.NewWebsocket(listeners.Config{ID: "mqtt_websocket", Address: fmt.Sprintf(":%s", mqttWebsocketPort)})
	// var tcpListener = listeners.NewTCP(listeners.Config{ID: "mqtt_tcp", Address: fmt.Sprintf(":%s", "8083")})

	err = server.AddListener(webSocketListener)
	if err != nil {
		core.LogStartupError(err)
		return
	}

	//err = server.AddListener(tcpListener)
	//if err != nil {
	//	core.LogStartupError(err)
	//	return
	//}

	go func() {
		// 每一个 go routine 都需要一个 recover 来捕获异常
		defer func() {
			if err := recover(); err != nil {
				core.LogStartupError(fmt.Errorf("%s", fmt.Sprint(err)))
			}
		}()

		err := server.Serve()
		if err != nil {
			core.LogStartupError(err)
			return
		}
	}()
}
