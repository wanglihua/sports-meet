package domainSport

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/shopspring/decimal"
)

// SportEventScoreEntity 比赛得分
type SportEventScoreEntity struct {
	Id           int64           `db:"id" json:"id"`                       // 主键Id
	SportMeetId  int64           `db:"sport_meet_id" json:"sportMeetId"`   // 运动会
	SportEventId int64           `db:"sport_event_id" json:"sportEventId"` // 比赛
	Code         string          `db:"code" json:"code"`                   // 号码
	Grade        int32           `db:"grade" json:"grade"`                 // 年级
	ClassNum     int32           `db:"class_num" json:"classNum"`          // 班级
	Gender       int32           `db:"gender" json:"gender"`               // 性别
	Name         string          `db:"name" json:"name"`                   // 姓名
	Score        decimal.Decimal `db:"score" json:"score"`                 // 得分
	Rank         int32           `db:"rank" json:"rank"`                   // 名次
	CreateTime   core.DateTime   `db:"create_time" json:"createTime"`      // 创建时间
	UpdateTime   core.DateTime   `db:"update_time" json:"updateTime"`      // 更新时间
}

func (e *SportEventScoreEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = SportEventScoreTable()
	return map[string]exp.IdentifierExpression{
		"id":             t.Id,
		"sport_meet_id":  t.SportMeetId,
		"sport_event_id": t.SportEventId,
		"code":           t.Code,
		"grade":          t.Grade,
		"class_num":      t.ClassNum,
		"gender":         t.Gender,
		"name":           t.Name,
		"score":          t.Score,
		"rank":           t.Rank,
		"create_time":    t.CreateTime,
		"update_time":    t.UpdateTime,
	}
}

type TSportEventScoreTable struct {
	exp.IdentifierExpression

	Id           exp.IdentifierExpression // 主键Id
	SportMeetId  exp.IdentifierExpression // 运动会
	SportEventId exp.IdentifierExpression // 比赛
	Code         exp.IdentifierExpression // 号码
	Grade        exp.IdentifierExpression // 年级
	ClassNum     exp.IdentifierExpression // 班级
	Gender       exp.IdentifierExpression // 性别
	Name         exp.IdentifierExpression // 姓名
	Score        exp.IdentifierExpression // 得分
	Rank         exp.IdentifierExpression // 名次
	CreateTime   exp.IdentifierExpression // 创建时间
	UpdateTime   exp.IdentifierExpression // 更新时间
}

func SportEventScoreTable() TSportEventScoreTable {
	var t = goqu.T("tbl_sport_event_score")

	var table = TSportEventScoreTable{
		IdentifierExpression: t,

		Id:           t.Col("id"),
		SportMeetId:  t.Col("sport_meet_id"),
		SportEventId: t.Col("sport_event_id"),
		Code:         t.Col("code"),
		Grade:        t.Col("grade"),
		ClassNum:     t.Col("class_num"),
		Gender:       t.Col("gender"),
		Name:         t.Col("name"),
		Score:        t.Col("score"),
		Rank:         t.Col("rank"),
		CreateTime:   t.Col("create_time"),
		UpdateTime:   t.Col("update_time"),
	}

	return table
}
