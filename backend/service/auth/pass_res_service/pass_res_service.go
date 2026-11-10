package pass_res_service

import (
	"fmt"

	"cube/core"
	"cube/domain/auth_domain"
	"cube/domain/pass_res"

	"github.com/sirupsen/logrus"
)

type PassResService interface {
	InitData() error
}

var defaultPassResService PassResService = &PassResServiceImpl{}

func GetPassResService() PassResService {
	return defaultPassResService
}

var _ PassResService = (*PassResServiceImpl)(nil)

type PassResServiceImpl struct{}

func (p PassResServiceImpl) InitData() error {
	// passResList
	var passResList = pass_res.GetAllPassResEntityList()

	// passResIdList
	var passResIdList = make([]int64, 0)
	for _, v := range passResList {
		passResIdList = append(passResIdList, v.Id)
	}

	var db = core.GetDb()

	var pr = auth_domain.PassResTable()
	var passResListInDb = make([]auth_domain.PassResEntity, 0)
	var err = db.From(pr).
		Where(pr.Id.In(passResIdList)).
		ScanStructs(&passResListInDb)
	if err != nil {
		err = fmt.Errorf("查询授权资源列表发生错误，%w", err)
		logrus.Error(err)
		return err
	}

	var findPassResInDb = func(passResId int64) *auth_domain.PassResEntity {
		for _, v := range passResListInDb {
			if v.Id == passResId {
				return &v
			}
		}

		return nil
	}

	for _, res := range passResList {
		var passResInDb = findPassResInDb(res.Id)
		if passResInDb == nil {
			// 原来数据库中不存在，就新增
			_, err = db.Save(pr, core.Record{
				pr.Id:          res.Id,
				pr.CateId:      res.CateId,
				pr.Name:        res.Name,
				pr.Description: res.Description,
				pr.Ordinal:     res.Ordinal,
			})

			if err != nil {
				err = fmt.Errorf("保存授权资源#%d，发生错误，%w", res.Id, err)
				logrus.Error(err)
				return err
			}
		} else {
			// 做可能的更新
			var record = make(core.Record)

			if res.CateId != passResInDb.CateId {
				record[pr.CateId] = res.CateId
			}

			if res.Name != passResInDb.Name {
				record[pr.Name] = res.Name
			}

			if res.Description != passResInDb.Description {
				record[pr.Description] = res.Description
			}

			if res.Ordinal != passResInDb.Ordinal {
				record[pr.Ordinal] = res.Ordinal
			}

			if len(record) > 0 {
				record[pr.Id] = res.Id

				_, err = db.Update(pr, record)
				if err != nil {
					err = fmt.Errorf("更新授权资源#%d，发生错误，%w", res.Id, err)
					logrus.Error(err)
					return err
				}
			}
		}
	}

	return nil
}
