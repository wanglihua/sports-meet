package user_status

import (
	"database/sql"

	"cube/core/code_type"
)

var _ sql.Scanner = (*UserStatus)(nil)

type UserStatus struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

func (t *UserStatus) Scan(value any) (err error) {
	*t, err = code_type.DbScan(value, GetList, None())
	return err
}

func Enabled() UserStatus {
	return UserStatus{
		Id:   100,
		Name: "已启用",
		Tag:  "success",
	}
}

func Disabled() UserStatus {
	return UserStatus{
		Id:   200,
		Name: "已禁用",
		Tag:  "danger",
	}
}

func None() UserStatus {
	return UserStatus{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}
func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []UserStatus {
	return []UserStatus{
		Enabled(),
		Disabled(),
	}
}

func GetById(id int32) UserStatus {
	return code_type.GetById(id, GetList, None())
}
