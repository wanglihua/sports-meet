package serviceSportEvent

type SportEventService interface {
}

var defaultSportEventService SportEventService = &SportEventServiceImpl{}

func GetSportEventService() SportEventService {
	return defaultSportEventService
}

var _ SportEventService = (*SportEventServiceImpl)(nil)

type SportEventServiceImpl struct{}
