package job

import (
	"fmt"
	"testing"

	"cube/config"
	"cube/service/mqtt_service"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/sirupsen/logrus"
)

func TestMqtt(t *testing.T) {
	var mqttService = mqtt_service.GetMqttService()

	var mqttClientOptions = mqtt.NewClientOptions()

	// opts.AddBroker(fmt.Sprintf("localhost:%s", "8083"))

	mqttClientOptions.AddBroker(config.GetLocalWebSocketUrl())
	mqttClientOptions.SetClientID("go-mqtt-client-job-status")

	mqttClientOptions.SetClientID("go-mqtt-client-job-status")

	var mqttConnectError = false
	var mqttClient = mqtt.NewClient(mqttClientOptions)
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
