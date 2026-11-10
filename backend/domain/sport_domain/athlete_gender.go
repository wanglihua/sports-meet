package sport_domain

type AthleteGender struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (ag AthleteGender) Male() AthleteGender {
	return AthleteGender{
		Id:   100,
		Name: "男子",
		Tag:  "primary",
	}
}

func (ag AthleteGender) Female() AthleteGender {
	return AthleteGender{
		Id:   200,
		Name: "女子",
		Tag:  "danger",
	}
}

func (ag AthleteGender) None() AthleteGender {
	return AthleteGender{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (ag AthleteGender) GetList() []AthleteGender {
	return []AthleteGender{
		ag.Male(),
		ag.Female(),
	}
}

func (ag AthleteGender) GetById(id int32) AthleteGender {
	for _, s := range ag.GetList() {
		if s.Id == id {
			return s
		}
	}

	return ag.None()
}

func (ag AthleteGender) IsNone(id int32) bool {
	return ag.GetById(id) == ag.None()
}
