package sport_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// SportMeetEntity 运动会
type SportMeetEntity struct {
	Id         int64         `db:"id" json:"id"`                  // 主键Id
	Name       string        `db:"name" json:"name"`              // 名称
	Current    bool          `db:"current" json:"current"`        // 当前举行
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 创建时间
	UpdateTime core.DateTime `db:"update_time" json:"updateTime"` // 更新时间
}

func (e *SportMeetEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = SportMeetTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"name":        t.Name,
		"current":     t.Current,
		"create_time": t.CreateTime,
		"update_time": t.UpdateTime,
	}
}

type TSportMeetTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // 主键Id
	Name       exp.IdentifierExpression // 名称
	Current    exp.IdentifierExpression // 当前举行
	CreateTime exp.IdentifierExpression // 创建时间
	UpdateTime exp.IdentifierExpression // 更新时间
}

func SportMeetTable() TSportMeetTable {
	var t = goqu.T("tbl_sport_meet")

	var table = TSportMeetTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		Name:       t.Col("name"),
		Current:    t.Col("current"),
		CreateTime: t.Col("create_time"),
		UpdateTime: t.Col("update_time"),
	}

	return table
}
