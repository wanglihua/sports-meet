package athlete_gender

import (
	"database/sql"

	"cube/core/code_type"
)

var _ sql.Scanner = (*AthleteGender)(nil)

type AthleteGender struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

func (t *AthleteGender) Scan(value any) (err error) {
	*t, err = code_type.DbScan(value, GetList, None())
	return err
}

func Male() AthleteGender {
	return AthleteGender{
		Id:   100,
		Name: "男子",
		Tag:  "primary",
	}
}

func Female() AthleteGender {
	return AthleteGender{
		Id:   200,
		Name: "女子",
		Tag:  "danger",
	}
}

func None() AthleteGender {
	return AthleteGender{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []AthleteGender {
	return []AthleteGender{
		Male(),
		Female(),
	}
}

func GetById(id int32) AthleteGender {
	return code_type.GetById(id, GetList, None())
}
