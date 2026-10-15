package routeSportEventScore

import (
	"fmt"
	"mime/multipart"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type SportEventScoreImportActionParam struct {
}

func (p *SportEventScoreImportActionParam) Validate() error {
	return nil
}

type SportEventScoreImportActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportActionParam
	type ActionResult = SportEventScoreImportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_import", action.Handle(actionConfig, func(c *gin.Context) error {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			err = fmt.Errorf("获取上传文件 file，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		file, err := fileHeader.Open()
		if err != nil {
			err = fmt.Errorf("打开上传文件 file，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		defer func(f multipart.File) {
			err := f.Close()
			if err != nil {
				err = fmt.Errorf("关闭上传文件 file，发生错误，%w", err)
				logrus.Error(err)
			}
		}(file)

		return nil
	}))
}
