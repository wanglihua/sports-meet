package core

import (
	"fmt"
	"sync"
	"time"

	"sport/core/timezone"

	"github.com/sirupsen/logrus"
)

// TimeLocation 时区设置，启动时加载到这里后，后面就直接用这个了
var TimeLocation *time.Location = nil

var onceLoadTimeLocation sync.Once

// LoadAsiaShanghaiTimeLocation 这样做的好处是 windows 下没有 zoneinfo.zip 也可以正常运行
func LoadAsiaShanghaiTimeLocation() (*time.Location, error) {
	var err error = nil
	onceLoadTimeLocation.Do(func() {
		TimeLocation, err = time.LoadLocationFromTZData("Asia/Shanghai", timezone.ShanghaiZoneInfoBytes)
		if err != nil {
			err = fmt.Errorf("加载时区信息文件错误")
			logrus.Error(err)
		}
	})

	if err != nil {
		return nil, err
	}

	if TimeLocation == nil {
		return nil, fmt.Errorf("未能正确初始化时区")
	}

	return TimeLocation, nil
}
