package group_member_route

type GroupMemberListMode struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
}

func (m GroupMemberListMode) All() GroupMemberListMode {
	return GroupMemberListMode{
		Id:   100,
		Name: "显示所有",
	}
}

func (m GroupMemberListMode) Member() GroupMemberListMode {
	return GroupMemberListMode{
		Id:   200,
		Name: "仅成员关联",
	}
}

func (m GroupMemberListMode) None() GroupMemberListMode {
	return GroupMemberListMode{
		Id:   0,
		Name: "",
	}
}

func (m GroupMemberListMode) GetList() []GroupMemberListMode {
	return []GroupMemberListMode{
		m.All(),
		m.Member(),
	}
}

func (m GroupMemberListMode) GetById(id int32) GroupMemberListMode {
	for _, mode := range m.GetList() {
		if mode.Id == id {
			return mode
		}
	}

	return m.None()
}

func (m GroupMemberListMode) IsNone(id int32) bool {
	return m.GetById(id) == m.None()
}
