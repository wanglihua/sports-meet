package domainSport

type AthleteGender struct {
	Id     int32  `json:"id"`
	Name   string `json:"name"`
	Tag    string `json:"tag"`
	Effect string `json:"effect"`
}

func (ag AthleteGender) Male() AthleteGender {
	return AthleteGender{
		Id:     100,
		Name:   "男",
		Tag:    "primary",
		Effect: "dark",
	}
}

func (ag AthleteGender) Female() AthleteGender {
	return AthleteGender{
		Id:     200,
		Name:   "女",
		Tag:    "danger",
		Effect: "light",
	}
}

func (ag AthleteGender) None() AthleteGender {
	return AthleteGender{
		Id:     0,
		Name:   "",
		Tag:    "",
		Effect: "",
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
