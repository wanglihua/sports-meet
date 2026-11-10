package auth_domain

import (
	"cube/core"

	"github.com/doug-martin/goqu/v9"
	"github.com/doug-martin/goqu/v9/exp"
)

// GroupMemberEntity 群组成员
type GroupMemberEntity struct {
	Id         int64         `db:"id" json:"id"`                  // id
	GroupId    int64         `db:"group_id" json:"groupId"`       // 群组
	UserId     int64         `db:"user_id" json:"userId"`         // 用户
	CreateTime core.DateTime `db:"create_time" json:"createTime"` // 创建时间
}

func (e *GroupMemberEntity) GetColMap() map[string]exp.IdentifierExpression {
	var t = GroupMemberTable()
	return map[string]exp.IdentifierExpression{
		"id":          t.Id,
		"group_id":    t.GroupId,
		"user_id":     t.UserId,
		"create_time": t.CreateTime,
	}
}

type TGroupMemberTable struct {
	exp.IdentifierExpression

	Id         exp.IdentifierExpression // id
	GroupId    exp.IdentifierExpression // 群组
	UserId     exp.IdentifierExpression // 用户
	CreateTime exp.IdentifierExpression // 创建时间
}

func GroupMemberTable() TGroupMemberTable {
	var t = goqu.T("tbl_group_member")

	var table = TGroupMemberTable{
		IdentifierExpression: t,

		Id:         t.Col("id"),
		GroupId:    t.Col("group_id"),
		UserId:     t.Col("user_id"),
		CreateTime: t.Col("create_time"),
	}

	return table
}
