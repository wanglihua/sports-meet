package domainAuth

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// PassResEntity 权限资源
type PassResEntity struct {
	Id          int64         `db:"id" json:"id"`                   // id
	CateId      int64         `db:"cate_id" json:"cateId"`          // 类别
	Name        string        `db:"name" json:"name"`               // 名称
	Description string        `db:"description" json:"description"` // 描述
	Ordinal     int64         `db:"ordinal" json:"ordinal"`         // 排序号
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`  // 创建时间
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`  // 更新时间
}

func (e *PassResEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = PassResTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"cate_id":     t.CateId,
		"name":        t.Name,
		"description": t.Description,
		"ordinal":     t.Ordinal,
		"create_time": t.CreateTime,
		"update_time": t.UpdateTime,
	}
}

type TPassResTable struct {
	exp.IdentifierExpression

	Id          exp.IdentifierExpression // id
	CateId      exp.IdentifierExpression // 类别
	Name        exp.IdentifierExpression // 名称
	Description exp.IdentifierExpression // 描述
	Ordinal     exp.IdentifierExpression // 排序号
	CreateTime  exp.IdentifierExpression // 创建时间
	UpdateTime  exp.IdentifierExpression // 更新时间
}

func PassResTable() TPassResTable {
	var t = goqu.T("tbl_pass_res")

	var table = TPassResTable{
		IdentifierExpression: t,

		Id:          t.Col("id"),
		CateId:      t.Col("cate_id"),
		Name:        t.Col("name"),
		Description: t.Col("description"),
		Ordinal:     t.Col("ordinal"),
		CreateTime:  t.Col("create_time"),
		UpdateTime:  t.Col("update_time"),
	}

	return table
}
