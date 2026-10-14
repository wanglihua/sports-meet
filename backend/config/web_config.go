package config

const SessionSecret = "6f3b8ded65bd7a4db11625ac84e579bb"
const SessionName = "session_id"
const WebPortDefault = "81"
const WebPortEnv = "WEB_PORT"
const MqttWebsocketPortDefault = "8082"
const MqttWebsocketPortEnv = "MQTT_WEBSOCKET_PORT"
const SessionTimeoutSeconds = 40 * 60 // 40 分钟

const StaticRouteUrl = "/static"
const UploadRouteUrl = "/upload"
