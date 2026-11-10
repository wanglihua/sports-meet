package pass_res_cate_service

import (
	"fmt"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res/pass_res_cate"

	"github.com/sirupsen/logrus"
)

type PassResCateService interface {
	InitData() error
}

var defaultPassResCateService PassResCateService = &PassResCateServiceImpl{}

func GetPassResCateService() PassResCateService {
	return defaultPassResCateService
}

var _ PassResCateService = (*PassResCateServiceImpl)(nil)

type PassResCateServiceImpl struct{}

func (p PassResCateServiceImpl) InitData() error {
	// cateList
	var cateList = pass_res_cate.GetAllPassResCateEntityList()

	// cateIdList
	var cateIdList = make([]int64, 0)
	for _, v := range cateList {
		cateIdList = append(cateIdList, v.Id)
	}

	var db = core.GetDb()

	var rc = auth_domain.PassResCateTable()
	var cateListInDb = make([]auth_domain.PassResCateEntity, 0)
	var err = db.From(rc).
		Where(rc.Id.In(cateIdList)).
		ScanStructs(&cateListInDb)
	if err != nil {
		err = fmt.Errorf("查询权限资源列表发生错误，%w", err)
		logrus.Error(err)
		return err
	}

	var findCateInDb = func(cateId int64) *auth_domain.PassResCateEntity {
		for _, v := range cateListInDb {
			if v.Id == cateId {
				return &v
			}
		}

		return nil
	}

	for _, cate := range cateList {
		var cateInDb = findCateInDb(cate.Id)
		if cateInDb == nil {
			// 原来数据库中不存在，就新增
			_, err = db.Save(rc, core.Record{
				rc.Id:          cate.Id,
				rc.Name:        cate.Name,
				rc.Description: cate.Description,
				rc.Ordinal:     cate.Ordinal,
			})

			if err != nil {
				err = fmt.Errorf("保存授权资源类别#%d，发生错误，%w", cate.Id, err)
				logrus.Error(err)
				return err
			}
		} else {
			// 做可能的更新
			var record = make(core.Record)

			if cate.Name != cateInDb.Name {
				record[rc.Name] = cate.Name
			}

			if cate.Description != cateInDb.Description {
				record[rc.Description] = cate.Description
			}

			if cate.Ordinal != cateInDb.Ordinal {
				record[rc.Ordinal] = cate.Ordinal
			}

			if len(record) > 0 {
				record[rc.Id] = cate.Id

				_, err = db.Update(rc, record)
				if err != nil {
					err = fmt.Errorf("更新授权资源类别#%d，发生错误，%w", cate.Id, err)
					logrus.Error(err)
					return err
				}
			}
		}
	}

	return nil
}
