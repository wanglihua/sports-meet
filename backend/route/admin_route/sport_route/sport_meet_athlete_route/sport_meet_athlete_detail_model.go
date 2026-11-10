package sport_meet_athlete_route

type SportMeetAthleteDetailModel struct {
	Id          int64  `json:"id"`
	SportMeetId int64  `json:"sportMeetId"`
	Grade       int32  `json:"grade"`
	ClassNum    int32  `json:"classNum"`
	Gender      int32  `json:"gender"`
	Code        string `json:"code"`
	Name        string `json:"name"`
}
