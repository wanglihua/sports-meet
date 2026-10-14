package servicePassRes

import (
	"fmt"
	"testing"

	"sport/core"
	"sport/service/auth/servicePassResCate"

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

	var passResCateService = servicePassResCate.GetPassResCateService()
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
