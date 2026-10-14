package domain

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/shopspring/decimal"
)

type CatEntity struct {
	Id         int64           `db:"id" json:"id"`                  // 主键id
	Name       string          `db:"name" json:"name"`              // 名字
	Amount     decimal.Decimal `db:"amount" json:"amount"`          // 金额
	Male       bool            `db:"male" json:"male"`              // 是不是雄的
	CreateTime core.DateTime   `db:"create_time" json:"createTime"` // 创建时间
	UpdateTime core.DateTime   `db:"update_time" json:"updateTime"` // 更新时间
}

func (e *CatEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = CatTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"name":        t.Name,
		"amount":      t.Amount,
		"male":        t.Male,
		"create_time": t.CreateTime,
		"update_time": t.UpdateTime,
	}
}

type TCatTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // 主键id
	Name       exp.IdentifierExpression // 名字
	Amount     exp.IdentifierExpression // 金额
	Male       exp.IdentifierExpression // 是不是雄的
	CreateTime exp.IdentifierExpression // 创建时间
	UpdateTime exp.IdentifierExpression // 更新时间
}

func CatTable() TCatTable {
	var t = goqu.T("tbl_cat")

	var table = TCatTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		Name:       t.Col("name"),
		Amount:     t.Col("amount"),
		Male:       t.Col("male"),
		CreateTime: t.Col("create_time"),
		UpdateTime: t.Col("update_time"),
	}

	return table
}
