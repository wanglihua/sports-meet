package sport_event_score_route

import (
	"fmt"
	"net/url"

	"cube/core"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_grade"
	"cube/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
)

type SportEventScoreImportTemplateActionParam struct {
	EventId int64 `json:"eventId"`
}

func (p *SportEventScoreImportTemplateActionParam) Validate() error {
	if p.EventId <= 0 {
		return fmt.Errorf("比赛Id不能为空")
	}

	return nil
}

type SportEventScoreImportTemplateActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportTemplateRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportTemplateActionParam
	type ActionResult = SportEventScoreImportTemplateActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_event_score_import_template", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = param.Validate()
		if err != nil {
			return core.ValidationError(fmt.Sprint(err))
		}

		var db = core.GetDb()

		var se = sport_domain.SportEventTable()
		var sportEvent sport_domain.SportEventEntity
		has, err := db.GetById(se, param.EventId, &sportEvent)
		if err != nil {
			err = fmt.Errorf("按Id获取比赛信息，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = core.ValidationError(fmt.Sprintf("指定的比赛信息#%d不存在", param.EventId))
			logrus.Error(err)
			return err
		}

		var grd = athlete_grade.GetById(sportEvent.Grade)
		// var gradeName = grd.Name
		var gradeAlias = grd.Alias

		excelFile := excelize.NewFile()
		defer func() {
			if err := excelFile.Close(); err != nil {
				fmt.Println(err)
			}
		}()

		// 创建一个工作表
		var sheetName = "Sheet1"
		index, err := excelFile.NewSheet(sheetName)
		if err != nil {
			err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 设置工作簿的默认工作表
		excelFile.SetActiveSheet(index)

		// 标题
		err = excelFile.SetCellValue(sheetName, "A1", "号码")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// err = excelFile.SetCellValue(sheetName, "B1", "年级")
		// if err != nil {
		//	err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
		//	logrus.Error(err)
		//	return err
		// }

		err = excelFile.SetCellValue(sheetName, "B1", "班级")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "C1", "姓名")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "D1", "得分")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 示例内容
		// 数据1
		err = excelFile.SetCellValue(sheetName, "A2", "1234")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// err = excelFile.SetCellValue(sheetName, "B2", gradeName)
		// if err != nil {
		//	err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
		//	logrus.Error(err)
		//	return err
		// }

		err = excelFile.SetCellValue(sheetName, "B2", fmt.Sprintf("%s%d", gradeAlias, 1))
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "C2", "张三")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "D2", 12.3)
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 数据2
		err = excelFile.SetCellValue(sheetName, "A3", "2345")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// err = excelFile.SetCellValue(sheetName, "B3", gradeName)
		// if err != nil {
		//	err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
		//	logrus.Error(err)
		//	return err
		// }

		err = excelFile.SetCellValue(sheetName, "B3", fmt.Sprintf("%s%d", gradeAlias, 2))
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "C3", "李四")
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetCellValue(sheetName, "D3", 23.4)
		if err != nil {
			err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var rowHeight float64 = 22
		for rowIndex := range 2 {
			err = excelFile.SetRowHeight(sheetName, rowIndex+1, rowHeight)
			if err != nil {
				err = fmt.Errorf("设置行高发生错误，%w", err)
				logrus.Error(err)
				return err
			}
		}

		// 写入下载流
		var filename = url.QueryEscape("比赛分数录入模板.xlsx")
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		// c.Header("Content-Disposition", "attachment; filename="+filename)
		c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+filename)
		// c.Header("File-Name", filename)
		c.Header("Content-Transfer-Encoding", "binary")
		c.Header("Cache-Control", "no-cache")

		err = excelFile.Write(c.Writer)
		if err != nil {
			err = fmt.Errorf("excel文件写入下载流，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		return nil
	}))
}
