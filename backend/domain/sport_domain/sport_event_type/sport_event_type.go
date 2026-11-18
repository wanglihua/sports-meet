package sport_event_type

import "cube/core/code_type"

type SportEventType struct {
	code_type.CodeType
	Tag string `json:"tag"`
}

func Field() SportEventType {
	return SportEventType{
		Id:   100,
		Name: "田赛",
		Tag:  "success",
	}
}

func Track() SportEventType {
	return SportEventType{
		Id:   200,
		Name: "径赛",
		Tag:  "warning",
	}
}

func LongDistanceRace() SportEventType {
	return SportEventType{
		Id:   300,
		Name: "长跑",
		Tag:  "info",
	}
}

func None() SportEventType {
	return SportEventType{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func IsNone(id int32) bool {
	return GetById(id) == None()
}

func GetList() []SportEventType {
	return []SportEventType{
		Field(),
		Track(),
		LongDistanceRace(),
	}
}

func GetById(id int32) SportEventType {
	return code_type.GetById(id, GetList, None())
}
