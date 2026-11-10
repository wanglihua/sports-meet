package group_pass_res_route

type GroupPassResListMode struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}

func (m GroupPassResListMode) All() GroupPassResListMode {
	return GroupPassResListMode{
		Id:   100,
		Name: "显示所有",
	}
}

func (m GroupPassResListMode) Auth() GroupPassResListMode {
	return GroupPassResListMode{
		Id:   200,
		Name: "仅已授权",
	}
}

func (m GroupPassResListMode) None() GroupPassResListMode {
	return GroupPassResListMode{
		Id:   0,
		Name: "",
	}
}

func (m GroupPassResListMode) GetList() []GroupPassResListMode {
	return []GroupPassResListMode{
		m.All(),
		m.Auth(),
	}
}

func (m GroupPassResListMode) GetById(id int32) GroupPassResListMode {
	for _, mode := range m.GetList() {
		if mode.Id == id {
			return mode
		}
	}

	return m.None()
}

func (m GroupPassResListMode) IsNone(id int32) bool {
	return m.GetById(id) == m.None()
}
