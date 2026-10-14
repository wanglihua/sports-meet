package routeSportEvent

type SportEventDetailModel struct {
	Id          int64  `json:"id"`
	SportMeetId int64  `json:"sportMeetId"`
	Name        string `json:"name"`
	Grade       int32  `json:"grade"`
	Gender      int32  `json:"gender"`
	Type        int32  `json:"type"`
	OrderNum    int32  `json:"orderNum"`
}
