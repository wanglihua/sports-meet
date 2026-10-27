package job

type Status struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (s Status) NotStart() Status {
	return Status{
		Id:   100,
		Name: "尚未运行",
		Tag:  "info",
	}
}

func (s Status) Start() Status {
	return Status{
		Id:   200,
		Name: "正在运行",
		Tag:  "primary",
	}
}

func (s Status) Success() Status {
	return Status{
		Id:   300,
		Name: "运行成功",
		Tag:  "success",
	}
}

func (s Status) Fail() Status {
	return Status{
		Id:   400,
		Name: "运行失败",
		Tag:  "danger",
	}
}

func (s Status) None() Status {
	return Status{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (s Status) GetList() []Status {
	return []Status{
		s.NotStart(),
		s.Start(),
		s.Success(),
		s.Fail(),
	}
}

func (s Status) GetById(id int32) Status {
	for _, s := range s.GetList() {
		if s.Id == id {
			return s
		}
	}

	return s.None()
}

func (s Status) IsNone(id int32) bool {
	return s.GetById(id) == s.None()
}
