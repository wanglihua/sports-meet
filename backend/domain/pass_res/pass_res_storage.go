package pass_res

import (
	"cube/domain/auth_domain"
	"cube/domain/pass_res/pass_res_cate"
)

// Warehouse 仓库
const Warehouse int64 = 217081063063555

// Shelf 货架
const Shelf int64 = 217081063063556

// StorageLoc 仓位
const StorageLoc int64 = 217081063063558

// GetStoragePassResList 获取 仓储管理 授权资源列表
func GetStoragePassResList() []int64 {
	var passResIdList []int64 = make([]int64, 0)

	var passResEntityList = GetStoragePassResEntityList()
	for _, e := range passResEntityList {
		passResIdList = append(passResIdList, e.Id)
	}

	return passResIdList
}

func GetStoragePassResEntityList() []auth_domain.PassResEntity {
	return []auth_domain.PassResEntity{
		auth_domain.PassResEntity{
			Id:          Warehouse,
			CateId:      pass_res_cate.Storage,
			Name:        "仓库",
			Description: "仓库",
			Ordinal:     100,
		},
		auth_domain.PassResEntity{
			Id:          Shelf,
			CateId:      pass_res_cate.Storage,
			Name:        "货架",
			Description: "货架",
			Ordinal:     200,
		},
		auth_domain.PassResEntity{
			Id:          StorageLoc,
			CateId:      pass_res_cate.Storage,
			Name:        "仓位",
			Description: "仓位",
			Ordinal:     300,
		},
	}
}
