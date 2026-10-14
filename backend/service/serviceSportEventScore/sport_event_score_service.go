package serviceSportEventScore

type SportEventScoreService interface {
}

var defaultSportEventScoreService SportEventScoreService = &SportEventScoreServiceImpl{}

func GetSportEventScoreService() SportEventScoreService {
	return defaultSportEventScoreService
}

var _ SportEventScoreService = (*SportEventScoreServiceImpl)(nil)

type SportEventScoreServiceImpl struct{}
