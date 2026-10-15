package serviceSportEventScore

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

	return nil
}
