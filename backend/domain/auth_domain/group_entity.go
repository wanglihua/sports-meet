package auth_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type GroupEntity struct {
	Id          int64         `db:"id" json:"id"`                   // id
	Name        string        `db:"name" json:"name"`               // 名称
	Description string        `db:"description" json:"description"` // 描述
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`  // 创建时间
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`  // 更新时间
}

func (e *GroupEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = GroupTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"name":        t.Name,
		"description": t.Description,
		"create_time": t.CreateTime,
		"update_time": t.UpdateTime,
	}
}

type TGroupTable struct {
	exp.IdentifierExpression

	Id          exp.IdentifierExpression // id
	Name        exp.IdentifierExpression // 名称
	Description exp.IdentifierExpression // 描述
	CreateTime  exp.IdentifierExpression // 创建时间
	UpdateTime  exp.IdentifierExpression // 更新时间
}

func GroupTable() TGroupTable {
	var t = goqu.T("tbl_group")

	var table = TGroupTable{
		IdentifierExpression: t,

		Id:          t.Col("id"),
		Name:        t.Col("name"),
		Description: t.Col("description"),
		CreateTime:  t.Col("create_time"),
		UpdateTime:  t.Col("update_time"),
	}

	return table
}
