package domainSport

import "strings"

type AthleteGrade struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}

func (ag AthleteGrade) One() AthleteGrade {
	return AthleteGrade{
		Id:   100,
		Name: "高一",
	}
}

func (ag AthleteGrade) Two() AthleteGrade {
	return AthleteGrade{
		Id:   200,
		Name: "高二",
	}
}

func (ag AthleteGrade) Three() AthleteGrade {
	return AthleteGrade{
		Id:   300,
		Name: "高三",
	}
}

func (ag AthleteGrade) None() AthleteGrade {
	return AthleteGrade{
		Id:   0,
		Name: "",
	}
}

func (ag AthleteGrade) GetList() []AthleteGrade {
	return []AthleteGrade{
		ag.One(),
		ag.Two(),
		ag.Three(),
	}
}

func (ag AthleteGrade) GetById(id int32) AthleteGrade {
	for _, s := range ag.GetList() {
		if s.Id == id {
			return s
		}
	}

	return ag.None()
}

func (ag AthleteGrade) GetByName(name string) AthleteGrade {
	name = strings.TrimSpace(name)
	if name == "" {
		return ag.None()
	}

	for _, s := range ag.GetList() {
		if s.Name == name || strings.HasSuffix(s.Name, name) {
			return s
		}
	}

	return ag.None()
}

func (ag AthleteGrade) IsNone(id int32) bool {
	return ag.GetById(id) == ag.None()
}
