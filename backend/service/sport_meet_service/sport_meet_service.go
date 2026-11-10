package sport_meet_service

import (
	"fmt"

	"cube/core"
	"cube/domain/sport_domain"

	"github.com/sirupsen/logrus"
)

type SportMeetService interface {
	// GetCurrentSportMeetId 获取当前举行的运动会Id
	GetCurrentSportMeetId() (int64, error)
}

var defaultSportMeetService SportMeetService = &SportMeetServiceImpl{}

func GetSportMeetService() SportMeetService {
	return defaultSportMeetService
}

var _ SportMeetService = (*SportMeetServiceImpl)(nil)

type SportMeetServiceImpl struct {
}

func (sm SportMeetServiceImpl) GetCurrentSportMeetId() (int64, error) {
	var db = core.GetDb()

	var t = sport_domain.SportMeetTable()

	var currentIdList = make([]int64, 0)
	var err = db.From(t).
		Select(t.Id).
		Where(t.Current.Eq(true)).
		Limit(2).
		ScanVals(&currentIdList)
	if err != nil {
		err = fmt.Errorf("查询当前举行中的运动会发生错误，%w", err)
		logrus.Error(err)
		return 0, err
	}

	if len(currentIdList) == 0 {
		err = fmt.Errorf("当存在当前举行中的运动会，请到运动会界面设置")
		logrus.Error(err)
		return 0, err
	}

	if len(currentIdList) == 2 {
		err = fmt.Errorf("当前举行中的运动会必须唯一，请到运动会界面设置某个运动会为当前举行")
		logrus.Error(err)
		return 0, err
	}

	return currentIdList[0], nil
}
