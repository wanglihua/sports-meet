package domainStorage

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// WarehouseEntity 仓库
type WarehouseEntity struct {
	Id          int64         `db:"id" json:"id"`                   // 主键Id
	Code        string        `db:"code" json:"code"`               // 编码
	Name        string        `db:"name" json:"name"`               // 名称
	Description string        `db:"description" json:"description"` // 描述
	Status      int32         `db:"status" json:"status"`           // 状态
	CreateTime  core.DateTime `db:"create_time" json:"createTime"`  // 创建时间
	UpdateTime  core.DateTime `db:"update_time" json:"updateTime"`  // 更新时间
}

func (e *WarehouseEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = WarehouseTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"code":        t.Code,
		"name":        t.Name,
		"description": t.Description,
		"status":      t.Status,
		"create_time": t.CreateTime,
		"update_time": t.UpdateTime,
	}
}

type TWarehouseTable struct {
	exp.IdentifierExpression

	Id          exp.IdentifierExpression // 主键Id
	Code        exp.IdentifierExpression // 编码
	Name        exp.IdentifierExpression // 名称
	Description exp.IdentifierExpression // 描述
	Status      exp.IdentifierExpression // 状态
	CreateTime  exp.IdentifierExpression // 创建时间
	UpdateTime  exp.IdentifierExpression // 更新时间
}

func WarehouseTable() TWarehouseTable {
	var t = goqu.T("tbl_warehouse")

	var table = TWarehouseTable{
		IdentifierExpression: t,

		Id:          t.Col("id"),
		Code:        t.Col("code"),
		Name:        t.Col("name"),
		Description: t.Col("description"),
		Status:      t.Col("status"),
		CreateTime:  t.Col("create_time"),
		UpdateTime:  t.Col("update_time"),
	}

	return table
}
