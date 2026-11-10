package pass_res_cate

import "cube/domain/auth_domain"

// Storage 仓储管理
const Storage = int64(217080801497089)

func GetAllPassResCateEntityList() []auth_domain.PassResCateEntity {
	return []auth_domain.PassResCateEntity{
		auth_domain.PassResCateEntity{
			Id:          Storage,
			Name:        "仓储管理",
			Description: "仓储管理",
			Ordinal:     300,
		},
	}
}
