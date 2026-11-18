package sport_event_stage

import "cube/core/code_type"

type SportEventStage struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

func Pre() SportEventStage {
	return SportEventStage{
		Id:   100,
		Name: "预赛",
		Tag:  "success",
	}
}

func SemiFinal() SportEventStage {
	return SportEventStage{
		Id:   200,
		Name: "半决赛",
		Tag:  "warning",
	}
}

func Final() SportEventStage {
	return SportEventStage{
		Id:   300,
		Name: "决赛",
		Tag:  "danger",
	}
}

func None() SportEventStage {
	return SportEventStage{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []SportEventStage {
	return []SportEventStage{
		Pre(),
		SemiFinal(),
		Final(),
	}
}

func GetById(id int32) SportEventStage {
	return code_type.GetById(id, GetList, None())
}
