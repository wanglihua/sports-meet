package auth_domain

type UserStatus struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (us UserStatus) Enabled() UserStatus {
	return UserStatus{
		Id:   100,
		Name: "已启用",
		Tag:  "success",
	}
}

func (us UserStatus) Disabled() UserStatus {
	return UserStatus{
		Id:   200,
		Name: "已禁用",
		Tag:  "danger",
	}
}

func (us UserStatus) None() UserStatus {
	return UserStatus{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (us UserStatus) GetList() []UserStatus {
	return []UserStatus{
		us.Enabled(),
		us.Disabled(),
	}
}

func (us UserStatus) GetById(id int32) UserStatus {
	for _, s := range us.GetList() {
		if s.Id == id {
			return s
		}
	}

	return us.None()
}

func (us UserStatus) IsNone(id int32) bool {
	return us.GetById(id) == us.None()
}
