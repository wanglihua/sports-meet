package pass_res_cate_service

import (
	"fmt"
	"testing"

	"cube/core"

	"github.com/sirupsen/logrus"
)

func TestInitData(t *testing.T) {
	var db = core.GetDb()

	_, err := db.Exec(`
TRUNCATE TABLE tbl_pass_res_cate CASCADE;
`)
	if err != nil {
		err = fmt.Errorf("错误，%w", err)
		logrus.Error(err)
		t.Error(err)
	}

	var passResCateService = GetPassResCateService()
	err = passResCateService.InitData()
	if err != nil {
		err = fmt.Errorf("错误，%w", err)
		logrus.Error(err)
		t.Error(err)
	}
}
