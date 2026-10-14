package job

import (
	"fmt"

	"sport/core"

	"github.com/sirupsen/logrus"
)

func AddVacuumFullJob() {
	// 这个还是人工自己运行比较合适
	addJob("Vacuum Full", "0 0 0 0 */1 *", func() error {
		var db = core.GetDb()
		_, err := db.Exec("VACUUM FULL")
		if err != nil {
			err = fmt.Errorf("VACUUM FULL 发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		return nil
	})
}
