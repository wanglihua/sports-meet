package mqtt_service

import (
	"fmt"

	"cube/core/hash"
)

type MqttService interface {
	GetMessageTopic(userId int64) string
	GetJobStatusTopic() string
}

var defaultMqttService MqttService = &MqttServiceImpl{}

func GetMqttService() MqttService {
	return defaultMqttService
}

var _ MqttService = (*MqttServiceImpl)(nil)

type MqttServiceImpl struct {
}

func (s *MqttServiceImpl) GetMessageTopic(userId int64) string {
	var md5 = hash.Md5("m_ervdaa_adas" + fmt.Sprint(userId) + "dla_9%42")
	return fmt.Sprintf("message_%s", md5)
}

func (s *MqttServiceImpl) GetJobStatusTopic() string {
	var md5 = hash.Md5("56878931_ggf_aee42")
	return fmt.Sprintf("job_status_%s", md5)
}
