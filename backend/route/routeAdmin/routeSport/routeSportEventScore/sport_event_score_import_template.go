package routeSportEventScore

import (
	"fmt"
	"net/url"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
)

type SportEventScoreImportTemplateActionParam struct {
}

func (p *SportEventScoreImportTemplateActionParam) Validate() error {
	return nil
}

type SportEventScoreImportTemplateActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportTemplateRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportTemplateActionParam
	type ActionResult = SportEventScoreImportTemplateActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_import_template", action.Handle(actionConfig, func(c *gin.Context) error {
		f := excelize.NewFile()
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Println(err)
			}
		}()

		// 创建一个工作表
		index, err := f.NewSheet("Sheet2")
		if err != nil {
			err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 设置单元格的值
		err = f.SetCellValue("Sheet2", "A2", "Hello world.")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = f.SetCellValue("Sheet1", "B2", 100)
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 设置工作簿的默认工作表
		f.SetActiveSheet(index)

		// 写入下载流
		var filename = url.QueryEscape("比赛分数录入模板.xlsx")
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		// c.Header("Content-Disposition", "attachment; filename="+filename)
		c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+filename)
		// c.Header("File-Name", filename)
		c.Header("Content-Transfer-Encoding", "binary")
		c.Header("Cache-Control", "no-cache")

		err = f.Write(c.Writer)
		if err != nil {
			err = fmt.Errorf("excel文件写入下载流，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		return nil
	}))
}
