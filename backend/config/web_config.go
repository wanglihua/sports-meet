package config

import "fmt"

const SessionSecret = "6f3b8ded65bd7a4db11625ac84e579bb"
const SessionName = "session_id"
const WebPortDefault = "81"
const WebPortEnv = "WEB_PORT"
const MqttWebSocketUrl = "/websocket"
const MqttWebSocketProtocol = "ws"
const SessionTimeoutSeconds = 60 * 60 // 60 分钟

const StaticRouteUrl = "/static"
const UploadRouteUrl = "/upload"

// methods

var localWebSocketUrl string = ""

func GetLocalWebSocketUrl() string {
	if localWebSocketUrl == "" {
		var webPort = GetEnv(WebPortEnv, WebPortDefault)
		localWebSocketUrl = fmt.Sprintf("%s://localhost:%s%s", MqttWebSocketProtocol, webPort, MqttWebSocketUrl)
	}

	return localWebSocketUrl
}
