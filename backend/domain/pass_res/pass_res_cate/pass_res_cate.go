package pass_res_cate

import "cube/domain/domainAuth"

// Storage 仓储管理
const Storage = int64(217080801497089)

func GetAllPassResCateEntityList() []domainAuth.PassResCateEntity {
	return []domainAuth.PassResCateEntity{
		domainAuth.PassResCateEntity{
			Id:          Storage,
			Name:        "仓储管理",
			Description: "仓储管理",
			Ordinal:     300,
		},
	}
}
