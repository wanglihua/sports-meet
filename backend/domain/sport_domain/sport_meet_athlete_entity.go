package sport_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// SportMeetAthleteEntity 运动员
type SportMeetAthleteEntity struct {
	Id          int64         `db:"id" json:"id"`                     // 主键Id
	SportMeetId int64         `db:"sport_meet_id" json:"sportMeetId"` // 运动会
	Grade       int32         `db:"grade" json:"grade"`               // 年级
	ClassNum    int32         `db:"class_num" json:"classNum"`        // 班级
	Gender      int32         `db:"gender" json:"gender"`             // 性别
	Code        string        `db:"code" json:"code"`                 // 号码
	Name        string        `db:"name" json:"name"`                 // 姓名
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`    // 创建时间
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`    // 更新时间
}

func (e *SportMeetAthleteEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = SportMeetAthleteTable()
	return map[string]exp.IdentifierExpression{
		"id":            t.Id,
		"sport_meet_id": t.SportMeetId,
		"grade":         t.Grade,
		"class_num":     t.ClassNum,
		"gender":        t.Gender,
		"code":          t.Code,
		"name":          t.Name,
		"create_time":   t.CreateTime,
		"update_time":   t.UpdateTime,
	}
}

type TSportMeetAthleteTable struct {
	exp.IdentifierExpression

	Id          exp.IdentifierExpression // 主键Id
	SportMeetId exp.IdentifierExpression // 运动会
	Grade       exp.IdentifierExpression // 年级
	ClassNum    exp.IdentifierExpression // 班级
	Gender      exp.IdentifierExpression // 性别
	Code        exp.IdentifierExpression // 号码
	Name        exp.IdentifierExpression // 姓名
	CreateTime  exp.IdentifierExpression // 创建时间
	UpdateTime  exp.IdentifierExpression // 更新时间
}

func SportMeetAthleteTable() TSportMeetAthleteTable {
	var t = goqu.T("tbl_sport_meet_athlete")

	var table = TSportMeetAthleteTable{
		IdentifierExpression: t,

		Id:          t.Col("id"),
		SportMeetId: t.Col("sport_meet_id"),
		Grade:       t.Col("grade"),
		ClassNum:    t.Col("class_num"),
		Gender:      t.Col("gender"),
		Code:        t.Col("code"),
		Name:        t.Col("name"),
		CreateTime:  t.Col("create_time"),
		UpdateTime:  t.Col("update_time"),
	}

	return table
}
