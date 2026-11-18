package group_pass_res_list_mode

import (
	"cube/core/code_type"
)

type GroupPassResListMode struct {
	code_type.CodeType
}

func All() GroupPassResListMode {
	return GroupPassResListMode{
		Id:   100,
		Name: "显示所有",
	}
}

func Auth() GroupPassResListMode {
	return GroupPassResListMode{
		Id:   200,
		Name: "仅已授权",
	}
}

func None() GroupPassResListMode {
	return GroupPassResListMode{}
}

func GetList() []GroupPassResListMode {
	return []GroupPassResListMode{
		All(),
		Auth(),
	}
}

func GetById(id int32) GroupPassResListMode {
	return code_type.GetById(id, GetList, None())
}
