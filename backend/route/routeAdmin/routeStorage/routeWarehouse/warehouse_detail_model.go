package routeWarehouse

type WarehouseDetailModel struct {
	Id          int64  `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      int32  `json:"status"`
}
