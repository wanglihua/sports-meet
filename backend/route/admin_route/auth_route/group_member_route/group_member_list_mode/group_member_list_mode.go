package group_member_list_mode

import (
	"cube/core/code_type"
)

type GroupMemberListMode struct {
	code_type.CodeType
}

func All() GroupMemberListMode {
	return GroupMemberListMode{
		Id:   100,
		Name: "显示所有",
	}
}

func Member() GroupMemberListMode {
	return GroupMemberListMode{
		Id:   200,
		Name: "仅成员关联",
	}
}

func None() GroupMemberListMode {
	return GroupMemberListMode{}
}

func GetList() []GroupMemberListMode {
	return []GroupMemberListMode{
		All(),
		Member(),
	}
}

func GetById(id int32) GroupMemberListMode {
	return code_type.GetById(id, GetList, None())
}
