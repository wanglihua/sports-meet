package job

import (
	"fmt"

	"sport/config"
	"sport/core"
	"sport/service/serviceMqtt"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/robfig/cron/v3"
	"github.com/sirupsen/logrus"
)

var jobRunner *cron.Cron = nil

var mqttClient mqtt.Client = nil
var jobStatusTopic string = ""

func StartJob() {
	jobRunner = cron.New(
		cron.WithSeconds(),
		cron.WithLocation(core.TimeLocation),
		cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)),
	)

	// CRON表达式详解 https://help.aliyun.com/zh/document_detail/133509.html

	//AddTest1Job()

	//AddTest2Job()

	AddGcJob()

	// 这个还是人工自己运行比较合适
	// AddVacuumFullJob()

	connectMqtt()

	jobRunner.Start()
}

func connectMqtt() {
	var mqttClientOptions = mqtt.NewClientOptions()
	// mqttClientOptions.AddBroker(fmt.Sprintf("tcp://localhost:%s", "8083"))

	var mqttWebsocketPort = config.GetEnv(config.MqttWebsocketPortEnv, config.MqttWebsocketPortDefault)
	mqttClientOptions.AddBroker(fmt.Sprintf("ws://localhost:%s", mqttWebsocketPort))
	mqttClientOptions.SetClientID("go-mqtt-client-job-status")

	var connectHandler mqtt.OnConnectHandler = func(client mqtt.Client) {
		logrus.Debug("Job Scheduler Connected to MQTT Broker")
	}

	var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
		logrus.Errorf("Job Scheduler mqtt Connection lost: %v", err)
	}

	mqttClientOptions.OnConnect = connectHandler
	mqttClientOptions.OnConnectionLost = connectLostHandler

	mqttClient = mqtt.NewClient(mqttClientOptions)

	if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
		var err = fmt.Errorf("连接mqtt服务器，发生错误，%w", token.Error())
		logrus.Error(err)
	}

	var mqttService = serviceMqtt.GetMqttService()
	jobStatusTopic = mqttService.GetJobStatusTopic()
}

type EntryItem struct {
	Id      cron.EntryID
	Name    string
	Message string
	Status  Status
}

var EntryItemList = make([]EntryItem, 0)

func GetEntryItemById(id cron.EntryID) *EntryItem {
	if EntryItemList == nil {
		return nil
	}

	for index, _ := range EntryItemList {
		var entry = &EntryItemList[index]
		if entry.Id == id {
			return entry
		}
	}

	return nil
}

func GetEntryList() []cron.Entry {
	return jobRunner.Entries()
}

func jobRun(id cron.EntryID, fn func() error) {
	var s = Status{}
	defer func() {
		if err := recover(); err != nil {
			err = fmt.Errorf("任务运行发生异常，%s", fmt.Sprint(err))
			logrus.Error(err)

			var entry = GetEntryItemById(id)
			if entry != nil {
				entry.Message = fmt.Sprint(err)
				entry.Status = s.Fail()
			}
		}
	}()

	// var entry = GetEntryItemById(id) 这里不能调用这个 否则 id 总是为0

	var entry *EntryItem = nil
	for index, _ := range EntryItemList {
		var e = &EntryItemList[index]
		if e.Id == id {
			entry = e
		}
	}

	if entry != nil {
		entry.Message = "任务运行中"
		entry.Status = s.Start()
	}

	// 发送 mqtt 通知
	if mqttClient.IsConnected() == false {
		if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
			var err = fmt.Errorf("连接mqtt服务器，发生错误，%w", token.Error())
			logrus.Error(err)
		}
	}

	if mqttClient.IsConnected() {
		token := mqttClient.Publish(jobStatusTopic, 0, false, "job begin")
		token.Wait()
	}

	err := fn()

	if err != nil {
		err = fmt.Errorf("任务运行，发生错误，%w", err)
		logrus.Error(err)
		if entry != nil {
			entry.Message = fmt.Sprint(err)
			entry.Status = s.Fail()
		}
	} else {
		if entry != nil {
			entry.Message = "任务运行成功"
			entry.Status = s.Success()
		}
	}

	// 发送 mqtt 通知
	if mqttClient.IsConnected() {
		token := mqttClient.Publish(jobStatusTopic, 0, false, "job end")
		token.Wait()
	}
}

func addJob(name string, cronSpec string, fn func() error) {
	var entryId cron.EntryID
	var err error

	entryId, err = jobRunner.AddFunc(cronSpec, func() {
		jobRun(entryId, fn)
	})

	if err != nil {
		err = fmt.Errorf("注册定时任务 %s，发生错误，%w", name, err)
		logrus.Error(err)
		return
	}

	EntryItemList = append(EntryItemList, EntryItem{
		Id:      entryId,
		Name:    name,
		Message: "任务注册成功",
		Status:  Status{}.NotStart(),
	})
}
