package auth_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type GroupPassResEntity struct {
	Id         int64         `db:"id" json:"id"`                  // Id
	GroupId    int64         `db:"group_id" json:"groupId"`       // 群组
	PassResId  int64         `db:"pass_res_id" json:"passResId"`  // 资源
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 创建时间
}

func (e *GroupPassResEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = GroupPassResTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"group_id":    t.GroupId,
		"pass_res_id": t.PassResId,
		"create_time": t.CreateTime,
	}
}

type TGroupPassResTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // Id
	GroupId    exp.IdentifierExpression // 群组
	PassResId  exp.IdentifierExpression // 资源
	CreateTime exp.IdentifierExpression // 创建时间
}

func GroupPassResTable() TGroupPassResTable {
	var t = goqu.T("tbl_group_pass_res")

	var table = TGroupPassResTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		GroupId:    t.Col("group_id"),
		PassResId:  t.Col("pass_res_id"),
		CreateTime: t.Col("create_time"),
	}

	return table
}
