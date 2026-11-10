package warehouse_service

type WarehouseService interface {
}

var defaultWarehouseService WarehouseService = &WarehouseServiceImpl{}

func GetWarehouseService() WarehouseService {
	return defaultWarehouseService
}

var _ WarehouseService = (*WarehouseServiceImpl)(nil)

type WarehouseServiceImpl struct{}
