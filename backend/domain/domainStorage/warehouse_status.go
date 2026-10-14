package domainStorage

type WarehouseStatus struct {
	Id   int32  `json:"id"`
	Name string `json:"name"`
	Tag  string `json:"tag"`
}

func (ws WarehouseStatus) Enabled() WarehouseStatus {
	return WarehouseStatus{
		Id:   100,
		Name: "已启用",
		Tag:  "success",
	}
}

func (ws WarehouseStatus) Disabled() WarehouseStatus {
	return WarehouseStatus{
		Id:   200,
		Name: "已禁用",
		Tag:  "danger",
	}
}

func (ws WarehouseStatus) None() WarehouseStatus {
	return WarehouseStatus{
		Id:   0,
		Name: "",
		Tag:  "",
	}
}

func (ws WarehouseStatus) GetList() []WarehouseStatus {
	return []WarehouseStatus{
		ws.Enabled(),
		ws.Disabled(),
	}
}

func (ws WarehouseStatus) GetById(id int32) WarehouseStatus {
	for _, s := range ws.GetList() {
		if s.Id == id {
			return s
		}
	}

	return ws.None()
}
