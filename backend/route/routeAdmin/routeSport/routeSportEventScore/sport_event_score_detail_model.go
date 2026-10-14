package routeSportEventScore

import "github.com/shopspring/decimal"

type SportEventScoreDetailModel struct {
	Id           int64           `json:"id"`
	SportMeetId  int64           `json:"sportMeetId"`
	SportEventId int64           `json:"sportEventId"`
	Code         string          `json:"code"`
	Grade        int32           `json:"grade"`
	ClassNum     int32           `json:"classNum"`
	Gender       int32           `json:"gender"`
	Name         string          `json:"name"`
	Score        decimal.Decimal `json:"score"`
	Rank         int32           `json:"rank"`
}
