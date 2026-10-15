package domainSport

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// SportEventEntity 比赛
type SportEventEntity struct {
	Id          int64         `db:"id" json:"id"`                     // 主键Id
	SportMeetId int64         `db:"sport_meet_id" json:"sportMeetId"` // 运动会
	Name        string        `db:"name" json:"name"`                 // 名称
	Grade       int32         `db:"grade" json:"grade"`               // 年级
	Gender      int32         `db:"gender" json:"gender"`             // 性别
	Type        int32         `db:"type" json:"type"`                 // 类型
	Stage       int32         `db:"stage" json:"stage"`               // 预决赛
	OrderNum    int32         `db:"order_num" json:"orderNum"`        // 排序号
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`    // 创建时间
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`    // 更新时间
}

func (e *SportEventEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = SportEventTable()
	return map[string]exp.IdentifierExpression{
		"id":            t.Id,
		"sport_meet_id": t.SportMeetId,
		"name":          t.Name,
		"grade":         t.Grade,
		"gender":        t.Gender,
		"type":          t.Type,
		"stage":         t.Stage,
		"order_num":     t.OrderNum,
		"create_time":   t.CreateTime,
		"update_time":   t.UpdateTime,
	}
}

type TSportEventTable struct {
	exp.IdentifierExpression

	Id          exp.IdentifierExpression // 主键Id
	SportMeetId exp.IdentifierExpression // 运动会
	Name        exp.IdentifierExpression // 名称
	Grade       exp.IdentifierExpression // 年级
	Gender      exp.IdentifierExpression // 性别
	Type        exp.IdentifierExpression // 类型
	Stage       exp.IdentifierExpression // 预决赛
	OrderNum    exp.IdentifierExpression // 排序号
	CreateTime  exp.IdentifierExpression // 创建时间
	UpdateTime  exp.IdentifierExpression // 更新时间
}

func SportEventTable() TSportEventTable {
	var t = goqu.T("tbl_sport_event")

	var table = TSportEventTable{
		IdentifierExpression: t,

		Id:          t.Col("id"),
		SportMeetId: t.Col("sport_meet_id"),
		Name:        t.Col("name"),
		Grade:       t.Col("grade"),
		Gender:      t.Col("gender"),
		Type:        t.Col("type"),
		Stage:       t.Col("stage"),
		OrderNum:    t.Col("order_num"),
		CreateTime:  t.Col("create_time"),
		UpdateTime:  t.Col("update_time"),
	}

	return table
}
