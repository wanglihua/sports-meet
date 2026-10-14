package serviceSportMeet

type SportMeetService interface {
}

var defaultSportMeetService SportMeetService = &SportMeetServiceImpl{}

func GetSportMeetService() SportMeetService {
	return defaultSportMeetService
}

var _ SportMeetService = (*SportMeetServiceImpl)(nil)

type SportMeetServiceImpl struct{}
