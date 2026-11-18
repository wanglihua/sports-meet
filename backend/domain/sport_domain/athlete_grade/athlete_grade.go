package athlete_grade

import (
	"database/sql"
	"strings"

	"cube/core/code_type"
)

var _ sql.Scanner = (*AthleteGrade)(nil)

type AthleteGrade struct {
	code_type.CodeType
	Alias string `json:"alias"`
}

func (t *AthleteGrade) Scan(value any) (err error) {
	*t, err = code_type.DbScan(value, GetList, None())
	return err
}

func One() AthleteGrade {
	return AthleteGrade{
		Id:    100,
		Name:  "高一",
		Alias: "一",
	}
}

func Two() AthleteGrade {
	return AthleteGrade{
		Id:    200,
		Name:  "高二",
		Alias: "二",
	}
}

func Three() AthleteGrade {
	return AthleteGrade{
		Id:    300,
		Name:  "高三",
		Alias: "三",
	}
}

func None() AthleteGrade {
	return AthleteGrade{
		Id:   0,
		Name: "",
	}
}

func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []AthleteGrade {
	return []AthleteGrade{
		One(),
		Two(),
		Three(),
	}
}

func GetById(id int32) AthleteGrade {
	return code_type.GetById(id, GetList, None())
}

func GetByName(name string) AthleteGrade {
	name = strings.TrimSpace(name)
	if name == "" {
		return None()
	}

	for _, s := range GetList() {
		if s.Name == name || s.Alias == name {
			return s
		}
	}

	return None()
}
