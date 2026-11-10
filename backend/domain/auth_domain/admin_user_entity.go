package auth_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

type AdminUserEntity struct {
	Id         int64         `db:"id" json:"id"`                  // 主键id
	UserId     int64         `db:"user_id" json:"userId"`         // 系统用户
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 创建时间
}

func (e *AdminUserEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = AdminUserTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"user_id":     t.UserId,
		"create_time": t.CreateTime,
	}
}

type TAdminUserTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // 主键id
	UserId     exp.IdentifierExpression // 系统用户
	CreateTime exp.IdentifierExpression // 创建时间
}

func AdminUserTable() TAdminUserTable {
	var t = goqu.T("tbl_admin_user")

	var table = TAdminUserTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		UserId:     t.Col("user_id"),
		CreateTime: t.Col("create_time"),
	}

	return table
}
