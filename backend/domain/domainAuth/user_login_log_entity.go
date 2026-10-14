package domainAuth

import (
	"sport/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// UserLoginLogEntity 用户登录日志
type UserLoginLogEntity struct {
	Id         int64         `db:"id" json:"id"`                  // 主键id
	UserId     int64         `db:"user_id" json:"userId"`         // 系统用户
	IpAddress  string        `db:"ip_address" json:"ipAddress"`   // IP地址
	UserAgent  string        `db:"user_agent" json:"userAgent"`   // 用户代理
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 登录时间
}

func (e *UserLoginLogEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = UserLoginLogTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"user_id":     t.UserId,
		"ip_address":  t.IpAddress,
		"user_agent":  t.UserAgent,
		"create_time": t.CreateTime,
	}
}

type TUserLoginLogTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // 主键id
	UserId     exp.IdentifierExpression // 用户
	IpAddress  exp.IdentifierExpression // IP地址
	UserAgent  exp.IdentifierExpression // 用户代理
	CreateTime exp.IdentifierExpression // 登录时间
}

func UserLoginLogTable() TUserLoginLogTable {
	var t = goqu.T("tbl_user_login_log")

	var table = TUserLoginLogTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		UserId:     t.Col("user_id"),
		IpAddress:  t.Col("ip_address"),
		UserAgent:  t.Col("user_agent"),
		CreateTime: t.Col("create_time"),
	}

	return table
}
