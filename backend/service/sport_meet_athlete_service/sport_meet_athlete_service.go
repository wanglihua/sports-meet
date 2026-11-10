package sport_meet_athlete_service

type SportMeetAthleteService interface {
}

var defaultSportMeetAthleteService SportMeetAthleteService = &SportMeetAthleteServiceImpl{}

func GetSportMeetAthleteService() SportMeetAthleteService {
	return defaultSportMeetAthleteService
}

var _ SportMeetAthleteService = (*SportMeetAthleteServiceImpl)(nil)

type SportMeetAthleteServiceImpl struct{}
