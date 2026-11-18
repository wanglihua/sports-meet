package sport_event_score_service

import (
	"fmt"
	"slices"

	"cube/core"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/sport_event_type"

	"github.com/doug-martin/goqu/v9"
	"github.com/sirupsen/logrus"
)

type SportEventScoreService interface {
	Rank(eventId int64) error
}

var defaultSportEventScoreService SportEventScoreService = &SportEventScoreServiceImpl{}

func GetSportEventScoreService() SportEventScoreService {
	return defaultSportEventScoreService
}

var _ SportEventScoreService = (*SportEventScoreServiceImpl)(nil)

type SportEventScoreServiceImpl struct{}

func (s *SportEventScoreServiceImpl) Rank(eventId int64) error {
	var db = core.GetDb()

	var se = sport_domain.SportEventTable()
	var sportEvent sport_domain.SportEventEntity
	has, err := db.GetById(se, eventId, &sportEvent)
	if err != nil {
		err = fmt.Errorf("按Id获取比赛信息，发生错误，%w", err)
		logrus.Error(err)
		return err
	}

	if !has {
		err = core.ValidationError(fmt.Sprintf("指定的比赛信息#%d不存在", eventId))
		logrus.Error(err)
		return err
	}

	var sec = sport_domain.SportEventScoreTable()

	var eventScoreList []sport_domain.SportEventScoreEntity
	err = db.From(sec).
		Select(goqu.Star()).
		// Where(
		//	goqu.And(
		//		sec.SportEventId.Eq(eventId),
		//		sec.Score.Lt(0), // 没有成绩的不参与排名
		//	),
		// ).
		Where(sec.SportEventId.Eq(eventId)).
		ScanStructs(&eventScoreList)
	if err != nil {
		err = fmt.Errorf("获取比赛成绩列表，发生错误，%w", err)
		logrus.Error(err)
		return err
	}

	var typ = sport_event_type.GetById(sportEvent.Type)

	if typ == sport_event_type.Track() || typ == sport_event_type.LongDistanceRace() {
		slices.SortFunc(eventScoreList, func(a, b sport_domain.SportEventScoreEntity) int {
			return a.Score.Compare(b.Score)
		})
	} else {
		slices.SortFunc(eventScoreList, func(a, b sport_domain.SportEventScoreEntity) int {
			return -a.Score.Compare(b.Score)
		})
	}

	// 列表已按成绩排好序，名次从 1 开始。
	// 若相邻两条成绩相同，则名次相同，且占用相同的名次位（如 1、1、3）。
	var rank int32
	for i := range eventScoreList {
		if i == 0 || eventScoreList[i].Score.Compare(eventScoreList[i-1].Score) != 0 {
			rank = int32(i + 1)
		}

		if eventScoreList[i].Rank == rank {
			continue
		}

		_, err = db.Update(sec, core.Record{
			sec.Id:   eventScoreList[i].Id,
			sec.Rank: rank,
		})

		if err != nil {
			err = fmt.Errorf("更新比赛成绩#%d的名次，发生错误，%w", eventScoreList[i].Id, err)
			logrus.Error(err)
			return err
		}
	}

	return nil
}
