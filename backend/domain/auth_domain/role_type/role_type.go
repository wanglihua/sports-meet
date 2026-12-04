package role_type

import (
	"database/sql"

	"cube/core/code_type"
)

var _ sql.Scanner = (*RoleType)(nil)

// 这个看后面是否确实用得着

type RoleType struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

func (t *RoleType) Scan(value any) (err error) {
	*t, err = code_type.DbScan(value, GetList, None())
	return err
}

func ClassAdviser() RoleType {
	return RoleType{
		Id:   100,
		Name: "班主任",
		Tag:  "primary",
	}
}

func DataInput() RoleType {
	return RoleType{
		Id:   200,
		Name: "数据录入",
		Tag:  "success",
	}
}

func None() RoleType {
	return RoleType{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []RoleType {
	return []RoleType{
		ClassAdviser(),
		DataInput(),
	}
}

func GetById(id int32) RoleType {
	return code_type.GetById(id, GetList, None())
}
