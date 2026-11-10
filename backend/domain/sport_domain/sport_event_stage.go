package sport_domain

type SportEventStage struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (es SportEventStage) Pre() SportEventStage {
	return SportEventStage{
		Id:   100,
		Name: "预赛",
		Tag:  "success",
	}
}

func (es SportEventStage) SemiFinal() SportEventStage {
	return SportEventStage{
		Id:   200,
		Name: "半决赛",
		Tag:  "warning",
	}
}

func (es SportEventStage) Final() SportEventStage {
	return SportEventStage{
		Id:   300,
		Name: "决赛",
		Tag:  "danger",
	}
}

func (es SportEventStage) None() SportEventStage {
	return SportEventStage{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (es SportEventStage) GetList() []SportEventStage {
	return []SportEventStage{
		es.Pre(),
		es.SemiFinal(),
		es.Final(),
	}
}

func (es SportEventStage) GetById(id int32) SportEventStage {
	for _, s := range es.GetList() {
		if s.Id == id {
			return s
		}
	}

	return es.None()
}

func (es SportEventStage) IsNone(id int32) bool {
	return es.GetById(id) == es.None()
}
