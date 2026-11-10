package sport_domain

type SportEventType struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (es SportEventType) Field() SportEventType {
	return SportEventType{
		Id:   100,
		Name: "田赛",
		Tag:  "success",
	}
}

func (es SportEventType) Track() SportEventType {
	return SportEventType{
		Id:   200,
		Name: "径赛",
		Tag:  "warning",
	}
}

func (es SportEventType) LongDistanceRace() SportEventType {
	return SportEventType{
		Id:   300,
		Name: "长跑",
		Tag:  "info",
	}
}

func (es SportEventType) None() SportEventType {
	return SportEventType{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (es SportEventType) GetList() []SportEventType {
	return []SportEventType{
		es.Field(),
		es.Track(),
		es.LongDistanceRace(),
	}
}

func (es SportEventType) GetById(id int32) SportEventType {
	for _, s := range es.GetList() {
		if s.Id == id {
			return s
		}
	}

	return es.None()
}

func (es SportEventType) IsNone(id int32) bool {
	return es.GetById(id) == es.None()
}
