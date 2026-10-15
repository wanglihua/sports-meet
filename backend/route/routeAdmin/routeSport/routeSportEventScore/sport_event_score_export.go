package routeSportEventScore

import (
	"fmt"
	"net/url"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
	"github.com/xuri/excelize/v2"
)

type SportEventScoreExportActionParam struct {
	EventId int64 `json:"eventId"`
}

func (p *SportEventScoreExportActionParam) Validate() error {
	if p.EventId <= 0 {
		return fmt.Errorf("比赛Id不能为空")
	}

	return nil
}

type SportEventScoreExportActionResult struct {
	core.ResultMessage
}

func sportEventScoreExportRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = SportEventScoreExportActionParam
	type ActionResult = SportEventScoreExportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("sport_event_score_export", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var se = domainSport.SportEventTable()
		var sec = domainSport.SportEventScoreTable()

		var sportEvent domainSport.SportEventEntity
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

		var grade = domainSport.AthleteGrade{}.GetById(sportEvent.Grade).Name
		var gender = domainSport.AthleteGender{}.GetById(sportEvent.Gender).Name
		var stage = domainSport.SportEventStage{}.GetById(sportEvent.Stage).Name

		excelFile := excelize.NewFile()
		defer func() {
			if err := excelFile.Close(); err != nil {
				fmt.Println(err)
			}
		}()

		var rowHeight float64 = 22

		// 工作表 录入数据
		{
			var sheetName = "录入数据"
			index, err := excelFile.NewSheet(sheetName)
			if err != nil {
				err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 设置工作簿的默认工作表
			excelFile.SetActiveSheet(index)

			// 标题
			var cell = "A1"
			err = excelFile.SetCellValue(sheetName, cell, "号码")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "B1"
			err = excelFile.SetCellValue(sheetName, cell, "年级")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "C1"
			err = excelFile.SetCellValue(sheetName, cell, "班级")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "D1"
			err = excelFile.SetCellValue(sheetName, cell, "姓名")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "E1"
			err = excelFile.SetCellValue(sheetName, cell, "得分")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 数据
			var scoreList = make([]domainSport.SportEventScoreEntity, 0)
			err = db.From(sec).
				Select(goqu.Star()).
				Where(sec.SportEventId.Eq(param.EventId)).
				ScanStructs(&scoreList)
			if err != nil {
				err = fmt.Errorf("查询比赛分数列表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			for index, score := range scoreList {
				cell = fmt.Sprintf("A%d", index+2)
				err = excelFile.SetCellValue(sheetName, cell, score.Code)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("B%d", index+2)
				err = excelFile.SetCellValue(sheetName, cell, grade)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("C%d", index+2)
				err = excelFile.SetCellValue(sheetName, cell, score.ClassNum)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("D%d", index+2)
				err = excelFile.SetCellValue(sheetName, cell, score.Name)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("E%d", index+2)
				err = excelFile.SetCellValue(sheetName, cell, score.Score.InexactFloat64())
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}

			var rowCount = len(scoreList) + 1

			for rowIndex := range rowCount {
				err = excelFile.SetRowHeight(sheetName, rowIndex+1, rowHeight)
				if err != nil {
					err = fmt.Errorf("设置行高发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}
		}

		err = excelFile.DeleteSheet("Sheet1")
		if err != nil {
			err = fmt.Errorf("移除工作表时，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 写入下载流
		var filename = url.QueryEscape(fmt.Sprintf("%s_%s_%s_%s比赛数据导出.xlsx", grade, gender, sportEvent.Name, stage))
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Header("Content-Disposition", "attachment; filename*=UTF-8''"+filename)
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
