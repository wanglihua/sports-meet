package pass_res

import "cube/domain/auth_domain"

// GetAllPassResList 获取所有授权资源列表
func GetAllPassResList() []int64 {
	// 不包括最上面的三个特殊值

	var allPassResList = make([]int64, 0)

	var allPassResEntityList = GetAllPassResEntityList()
	for _, e := range allPassResEntityList {
		allPassResList = append(allPassResList, e.Id)
	}

	return allPassResList
}

func GetAllPassResEntityList() []auth_domain.PassResEntity {
	var entityList = make([]auth_domain.PassResEntity, 0)

	entityList = append(entityList, GetStoragePassResEntityList()...) // 仓储管理

	return entityList
}
