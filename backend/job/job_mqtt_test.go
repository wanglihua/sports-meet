package job

import (
	"fmt"
	"testing"

	"sport/config"
	"sport/service/serviceMqtt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/sirupsen/logrus"
)

func TestMqtt(t *testing.T) {
	var mqttService = serviceMqtt.GetMqttService()

	opts := mqtt.NewClientOptions()

	// opts.AddBroker(fmt.Sprintf("localhost:%s", "8083"))

	var mqttWebsocketPort = config.GetEnv(config.MqttWebsocketPortEnv, config.MqttWebsocketPortDefault)
	opts.AddBroker(fmt.Sprintf("ws://localhost:%s", mqttWebsocketPort))

	opts.SetClientID("go-mqtt-client-job-status")

	var mqttConnectError = false
	var mqttClient = mqtt.NewClient(opts)
	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		var err = fmt.Errorf("连接mqtt服务器，发生错误，%w", token.Error())
		logrus.Error(err)
		mqttConnectError = true
	}

	// 发送 mqtt 通知
	if mqttConnectError == false {
		var topic = mqttService.GetJobStatusTopic()
		token := mqttClient.Publish(topic, 0, false, "")
		token.Wait()
	}
}
