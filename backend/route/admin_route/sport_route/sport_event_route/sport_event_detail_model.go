package sport_event_route

type SportEventDetailModel struct {
	Id       int64  `json:"id"`
	Name     string `json:"name"`
	Grade    int32  `json:"grade"`
	Gender   int32  `json:"gender"`
	Type     int32  `json:"type"`
	Stage    int32  `json:"stage"`
	OrderNum int32  `json:"orderNum"`
}
