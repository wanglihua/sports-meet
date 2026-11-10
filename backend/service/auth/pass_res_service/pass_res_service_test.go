package pass_res_service

import (
	"fmt"
	"testing"

	"cube/core"
	"cube/service/auth/pass_res_cate_service"

	"github.com/sirupsen/logrus"
)

func TestInitData(t *testing.T) {
	var db = core.GetDb()

	_, err := db.Exec(`
TRUNCATE TABLE tbl_pass_res_cate CASCADE;
TRUNCATE TABLE tbl_pass_res CASCADE;
`)
	if err != nil {
		err = fmt.Errorf("错误，%w", err)
		logrus.Error(err)
		t.Error(err)
	}

	var passResCateService = pass_res_cate_service.GetPassResCateService()
	err = passResCateService.InitData()
	if err != nil {
		err = fmt.Errorf("错误，%w", err)
		logrus.Error(err)
		t.Error(err)
	}

	var passResService = GetPassResService()
	err = passResService.InitData()
	if err != nil {
		err = fmt.Errorf("错误，%w", err)
		logrus.Error(err)
		t.Error(err)
	}
}
