package auth_domain

import (
	"cube/core"
	"cube/domain/auth_domain/user_status"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
	"github.com/jinzhu/now"
)

// UserEntity 用户
type UserEntity struct {
	Id            int64                  `db:"id" json:"id"`                         // 主键id
	LoginName     string                 `db:"login_name" json:"loginName"`          // 登录名
	UserName      string                 `db:"user_name" json:"userName"`            // 用户名
	Password      string                 `db:"password" json:"password"`             // 密码
	Salt          string                 `db:"salt" json:"salt"`                     // 盐
	LastLoginTime core.DateTime          `db:"last_login_time" json:"lastLoginTime"` // 最近登录
	Status        user_status.UserStatus `db:"status" json:"status"`                 // 状态#type:UserStatus
	CreateTime    core.DateTime          `db:"create_time" json:"createTime"`        // 创建时间
	UpdateTime    core.DateTime          `db:"update_time" json:"updateTime"`        // 更新时间
}

func (e UserEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = UserTable()
	return map[string]exp.IdentifierExpression{
		"id":              t.Id,
		"login_name":      t.LoginName,
		"user_name":       t.UserName,
		"password":        t.Password,
		"salt":            t.Salt,
		"last_login_time": t.LastLoginTime,
		"status":          t.Status,
		"create_time":     t.CreateTime,
		"update_time":     t.UpdateTime,
	}
}

func (e UserEntity) GetRecord() core.Record {
	// 可以通过这里判断和修改的方式给字段默认值

	if e.Id <= 0 {
		e.LastLoginTime = core.DateTime(now.MustParse("2001-01-01"))
	}

	var t = UserTable()
	return core.Record{
		t.Id:            e.Id,
		t.LoginName:     e.LoginName,
		t.UserName:      e.UserName,
		t.Password:      e.Password,
		t.Salt:          e.Salt,
		t.LastLoginTime: e.LastLoginTime,
		t.Status:        e.Status,
		t.CreateTime:    e.CreateTime,
		t.UpdateTime:    e.UpdateTime,
	}
}

type TUserTable struct {
	exp.IdentifierExpression

	Id            exp.IdentifierExpression // 主键id
	LoginName     exp.IdentifierExpression // 登录名
	UserName      exp.IdentifierExpression // 用户名
	Password      exp.IdentifierExpression // 密码
	Salt          exp.IdentifierExpression // 盐
	LastLoginTime exp.IdentifierExpression // 最近登录
	Status        exp.IdentifierExpression // 状态#type:UserStatus
	CreateTime    exp.IdentifierExpression // 创建时间
	UpdateTime    exp.IdentifierExpression // 更新时间
}

func UserTable() TUserTable {
	var t = goqu.T("tbl_user")

	var table = TUserTable{
		IdentifierExpression: t,

		Id:            t.Col("id"),
		LoginName:     t.Col("login_name"),
		UserName:      t.Col("user_name"),
		Password:      t.Col("password"),
		Salt:          t.Col("salt"),
		LastLoginTime: t.Col("last_login_time"),
		Status:        t.Col("status"),
		CreateTime:    t.Col("create_time"),
		UpdateTime:    t.Col("update_time"),
	}

	return table
}
