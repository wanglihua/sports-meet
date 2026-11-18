package sport_event_score_route

import (
	"fmt"
	"net/url"
	"slices"

	"cube/core"
	"cube/core/excel"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_gender"
	"cube/domain/sport_domain/athlete_grade"
	"cube/domain/sport_domain/sport_event_stage"
	"cube/route/action"
	"cube/service/sport_event_score_service"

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

func sportEventScoreExportRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventScoreExportActionParam
	type ActionResult = SportEventScoreExportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	var sportEventScoreService = sport_event_score_service.GetSportEventScoreService()

	router.POST("sport_event_score_export", action.Handle(actionConfig, func(c *gin.Context) error {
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

		var sm = sport_domain.SportMeetTable()
		var se = sport_domain.SportEventTable()
		var sec = sport_domain.SportEventScoreTable()

		var sportEvent sport_domain.SportEventEntity
		has, err := db.GetById(se, param.EventId, &sportEvent)
		if err != nil {
			err = fmt.Errorf("按Id获取比赛信息，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = core.ValidationError(fmt.Sprintf("指定的比赛信息#%d不存在", param.EventId))
			return err
		}

		var meetId = sportEvent.SportMeetId
		var meet sport_domain.SportMeetEntity
		has, err = db.GetById(sm, meetId, &meet)
		if err != nil {
			err = fmt.Errorf("按id获取运动会记录发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		if !has {
			err = fmt.Errorf("指定的运动会记录#%d不存在", meetId)
			logrus.Error(err)
			return err
		}

		err = sportEventScoreService.Rank(param.EventId)
		if err != nil {
			err = fmt.Errorf("生成排名时发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		// 数据
		var scoreList = make([]sport_domain.SportEventScoreEntity, 0)
		err = db.From(sec).
			Select(goqu.Star()).
			Where(sec.SportEventId.Eq(param.EventId)).
			ScanStructs(&scoreList)
		if err != nil {
			err = fmt.Errorf("查询比赛分数列表，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var numLimit uint = 8 // 取前8名， 可能长跑的时候不一样一些

		var grade = athlete_grade.GetById(sportEvent.Grade)
		var gradeName = grade.Name
		var gradeAlias = grade.Alias

		var gender = athlete_gender.GetById(sportEvent.Gender).Name
		var stage = sport_event_stage.GetById(sportEvent.Stage).Name

		excelFile := excelize.NewFile()
		defer func() {
			if err := excelFile.Close(); err != nil {
				fmt.Println(err)
			}
		}()

		contentStyle, err := excelFile.NewStyle(&excelize.Style{
			Border: []excelize.Border{
				{Type: "left", Color: "000000", Style: 1},
				{Type: "top", Color: "000000", Style: 1},
				{Type: "bottom", Color: "000000", Style: 1},
				{Type: "right", Color: "000000", Style: 1},
			},
			Alignment: &excelize.Alignment{
				Horizontal: "center",
			},
			Font: &excelize.Font{
				Bold: false,
				Size: 11,
			},
		})

		if err != nil {
			err = fmt.Errorf("生成Excel样式发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		titleStyle, err := excelFile.NewStyle(&excelize.Style{
			Border: []excelize.Border{
				{Type: "left", Color: "000000", Style: 1},
				{Type: "top", Color: "000000", Style: 1},
				{Type: "bottom", Color: "000000", Style: 1},
				{Type: "right", Color: "000000", Style: 1},
			},
			Alignment: &excelize.Alignment{
				Horizontal: "center",
			},
			Font: &excelize.Font{
				Bold: true,
				Size: 14,
			},
		})

		if err != nil {
			err = fmt.Errorf("生成Excel样式发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		err = excelFile.SetDefaultFont("宋体")
		if err != nil {
			err = fmt.Errorf("设置Excel默认字体发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var rowHeight float64 = 22

		// 工作表 录入数据
		{
			var sheet = "录入数据"
			index, err := excelFile.NewSheet(sheet)
			if err != nil {
				err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 设置工作簿的默认工作表
			excelFile.SetActiveSheet(index)

			// 标题
			var cell = "A1"
			err = excelFile.SetCellValue(sheet, cell, "号码")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "B1"
			err = excelFile.SetCellValue(sheet, cell, "班级")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "C1"
			err = excelFile.SetCellValue(sheet, cell, "姓名")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cell = "D1"
			err = excelFile.SetCellValue(sheet, cell, "得分")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 复制数据
			var sheetScoreList = make([]sport_domain.SportEventScoreEntity, len(scoreList))
			// for index, score := range scoreList {
			// 	sheetScoreList[index] = score
			// }
			copy(sheetScoreList, scoreList)

			for index, score := range sheetScoreList {
				cell = fmt.Sprintf("A%d", index+2)
				err = excelFile.SetCellValue(sheet, cell, score.Code)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("B%d", index+2)
				err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("%s%d", gradeAlias, score.ClassNum))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("C%d", index+2)
				err = excelFile.SetCellValue(sheet, cell, score.Name)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cell = fmt.Sprintf("D%d", index+2)
				err = excelFile.SetCellValue(sheet, cell, score.Score.InexactFloat64())
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}

			var rowCount = len(sheetScoreList) + 1

			for rowIndex := range rowCount {
				err = excelFile.SetRowHeight(sheet, rowIndex+1, rowHeight)
				if err != nil {
					err = fmt.Errorf("设置行高发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}
		}

		// 工作表 决赛检录
		{
			var sheet = "决赛检录"
			_, err := excelFile.NewSheet(sheet)
			if err != nil {
				err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 标题
			cellBegin, err := excel.CellIndexToCode(0, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err := excel.CellIndexToCode(0, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, fmt.Sprintf("**高级中学%s决赛检录单", meet.Name))
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cellBegin, cellEnd, titleStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 比赛名称
			cellBegin, err = excel.CellIndexToCode(1, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err = excel.CellIndexToCode(1, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, fmt.Sprintf("%s%s%s", gradeName, gender, sportEvent.Name))
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 数据
			var sheetScoreCount = int(numLimit)
			if len(scoreList) < int(numLimit) {
				sheetScoreCount = len(scoreList)
			}

			var sheetScoreList = make([]sport_domain.SportEventScoreEntity, sheetScoreCount)
			{
				var tempScoreList = make([]sport_domain.SportEventScoreEntity, len(scoreList))
				// for index, score := range scoreList {
				// 	tempScoreList[index] = score
				// }
				copy(tempScoreList, scoreList)

				slices.SortFunc(tempScoreList, func(a, b sport_domain.SportEventScoreEntity) int {
					return int(a.Rank - b.Rank)
				})

				for index, _ := range sheetScoreList {
					sheetScoreList[index] = tempScoreList[index]
				}
			}

			if len(sheetScoreList) >= 8 {
				var tempScoreList = make([]sport_domain.SportEventScoreEntity, 8)
				// tempScoreList[0] = sheetScoreList[3]
				// tempScoreList[1] = sheetScoreList[4]
				// tempScoreList[2] = sheetScoreList[2]
				// tempScoreList[3] = sheetScoreList[5]
				// tempScoreList[4] = sheetScoreList[1]
				// tempScoreList[5] = sheetScoreList[6]
				// tempScoreList[6] = sheetScoreList[0]
				// tempScoreList[7] = sheetScoreList[7]

				tempScoreList[0] = sheetScoreList[6] // 7
				tempScoreList[1] = sheetScoreList[4] // 5
				tempScoreList[2] = sheetScoreList[2] // 3
				tempScoreList[3] = sheetScoreList[0] // 1
				tempScoreList[4] = sheetScoreList[1] // 2
				tempScoreList[5] = sheetScoreList[3] // 4
				tempScoreList[6] = sheetScoreList[5] // 6
				tempScoreList[7] = sheetScoreList[7] // 8

				for index := range 8 {
					sheetScoreList[index] = tempScoreList[index]
				}
			}

			// 道次
			cell, err := excel.CellIndexToCode(2, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "道次")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 号码
			cell, err = excel.CellIndexToCode(3, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "号码")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 单位
			cell, err = excel.CellIndexToCode(4, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "单位")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 姓名
			cell, err = excel.CellIndexToCode(5, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "姓名")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 成绩
			cell, err = excel.CellIndexToCode(6, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "成绩")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			for index, score := range sheetScoreList {
				// 道次
				cell, err = excel.CellIndexToCode(2, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, core.NumToChinese(int32(index+1)))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 号码
				cell, err = excel.CellIndexToCode(3, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Code)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 单位
				cell, err = excel.CellIndexToCode(4, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("%s%d", gradeAlias, score.ClassNum))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 姓名
				cell, err = excel.CellIndexToCode(5, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Name)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 成绩
				cell, err = excel.CellIndexToCode(6, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Score.InexactFloat64())
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}

			// 编排记录员
			cellBegin, err = excel.CellIndexToCode(8, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err = excel.CellIndexToCode(8, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, "编排记录员：                                  编排记录长：")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			var rowCount = 9
			err = excelFile.SetRowHeight(sheet, 1, rowHeight*1.5)
			if err != nil {
				err = fmt.Errorf("设置行高发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			for rowIndex := range rowCount {
				err = excelFile.SetRowHeight(sheet, rowIndex+1, rowHeight)
				if err != nil {
					err = fmt.Errorf("设置行高发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}
		}

		// 工作表 成绩公告
		{
			var sheet = "成绩公告"
			_, err := excelFile.NewSheet(sheet)
			if err != nil {
				err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 标题
			cellBegin, err := excel.CellIndexToCode(0, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err := excel.CellIndexToCode(0, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, fmt.Sprintf("**高级中学%s成绩公告单", meet.Name))
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cellBegin, cellEnd, titleStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 比赛名称
			cellBegin, err = excel.CellIndexToCode(1, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err = excel.CellIndexToCode(1, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, fmt.Sprintf("%s%s%s", gradeName, gender, sportEvent.Name))
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 数据
			var sheetScoreCount = int(numLimit)
			if len(scoreList) < int(numLimit) {
				sheetScoreCount = len(scoreList)
			}

			var sheetScoreList = make([]sport_domain.SportEventScoreEntity, sheetScoreCount)
			{
				var tempScoreList = make([]sport_domain.SportEventScoreEntity, len(scoreList))
				// for index, score := range scoreList {
				// 	tempScoreList[index] = score
				// }
				copy(tempScoreList, scoreList)

				slices.SortFunc(tempScoreList, func(a, b sport_domain.SportEventScoreEntity) int {
					return int(a.Rank - b.Rank)
				})

				for index, _ := range sheetScoreList {
					sheetScoreList[index] = tempScoreList[index]
				}
			}

			// 名次
			cell, err := excel.CellIndexToCode(2, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "名次")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 号码
			cell, err = excel.CellIndexToCode(3, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "号码")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 单位
			cell, err = excel.CellIndexToCode(4, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "单位")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 姓名
			cell, err = excel.CellIndexToCode(5, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "姓名")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 成绩
			cell, err = excel.CellIndexToCode(6, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cell, "成绩")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
			if err != nil {
				err = fmt.Errorf("设置单元格格式发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			for index, score := range sheetScoreList {
				// 名次
				cell, err = excel.CellIndexToCode(2, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("第%s名", core.NumToChinese(score.Rank)))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 号码
				cell, err = excel.CellIndexToCode(3, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Code)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 单位
				cell, err = excel.CellIndexToCode(4, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("%s%d", gradeAlias, score.ClassNum))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 姓名
				cell, err = excel.CellIndexToCode(5, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Name)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 成绩
				cell, err = excel.CellIndexToCode(6, index+1)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Score.InexactFloat64())
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}

			// 编排记录员
			cellBegin, err = excel.CellIndexToCode(8, 0)
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			cellEnd, err = excel.CellIndexToCode(8, int(numLimit))
			if err != nil {
				err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
			if err != nil {
				err = fmt.Errorf("合并单元格发生错误错误，%w", err)
				logrus.Error(err)
				return err
			}

			err = excelFile.SetCellValue(sheet, cellBegin, "编排记录员：                                  编排记录长：")
			if err != nil {
				err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			var rowCount = 9
			err = excelFile.SetRowHeight(sheet, 1, rowHeight*1.5)
			if err != nil {
				err = fmt.Errorf("设置行高发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			for rowIndex := range rowCount {
				err = excelFile.SetRowHeight(sheet, rowIndex+1, rowHeight)
				if err != nil {
					err = fmt.Errorf("设置行高发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}
		}

		// 工作表 总表数据
		{
			var sheet = "总表数据"
			_, err := excelFile.NewSheet(sheet)
			if err != nil {
				err = fmt.Errorf("创建Excel工作表，发生错误，%w", err)
				logrus.Error(err)
				return err
			}

			// 数据
			var sheetScoreCount = len(scoreList)
			var sheetScoreList = make([]sport_domain.SportEventScoreEntity, sheetScoreCount)
			{
				var tempScoreList = make([]sport_domain.SportEventScoreEntity, len(scoreList))
				// for index, score := range scoreList {
				// 	tempScoreList[index] = score
				// }
				copy(tempScoreList, scoreList)

				slices.SortFunc(tempScoreList, func(a, b sport_domain.SportEventScoreEntity) int {
					return int(a.Rank - b.Rank)
				})

				for index, _ := range sheetScoreList {
					sheetScoreList[index] = tempScoreList[index]
				}
			}

			for index, score := range sheetScoreList {
				// 班级

				// 名次
				cellBegin, err := excel.CellIndexToCode(0, index*3)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				cellEnd, err := excel.CellIndexToCode(0, index*3+2)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.MergeCell(sheet, cellBegin, cellEnd)
				if err != nil {
					err = fmt.Errorf("合并单元格发生错误错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cellBegin, fmt.Sprintf("第%s名", core.NumToChinese(int32(index+1))))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cellBegin, cellEnd, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// title
				cell, err := excel.CellIndexToCode(1, index*3)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "班级")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// value
				cell, err = excel.CellIndexToCode(2, index*3)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("%s%d", gradeAlias, score.ClassNum))
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 姓名
				// title
				cell, err = excel.CellIndexToCode(1, index*3+1)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "姓名")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// value
				cell, err = excel.CellIndexToCode(2, index*3+1)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Name)
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 得分
				// title
				cell, err = excel.CellIndexToCode(1, index*3+2)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "得分")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// value
				cell, err = excel.CellIndexToCode(2, index*3+2)
				if err != nil {
					err = fmt.Errorf("数字索引转单元格名称，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, score.Score.InexactFloat64())
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}

			// 长公告
			{
				// 名次
				cell, err := excel.CellIndexToCode(5, 0)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "名次")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 号码
				cell, err = excel.CellIndexToCode(6, 0)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "号码")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 单位
				cell, err = excel.CellIndexToCode(7, 0)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "单位")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 姓名
				cell, err = excel.CellIndexToCode(8, 0)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "姓名")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				// 成绩
				cell, err = excel.CellIndexToCode(9, 0)
				if err != nil {
					err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellValue(sheet, cell, "成绩")
				if err != nil {
					err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
				if err != nil {
					err = fmt.Errorf("设置单元格格式发生错误，%w", err)
					logrus.Error(err)
					return err
				}

				for index, score := range sheetScoreList {
					// 名次
					cell, err = excel.CellIndexToCode(5, index+1)
					if err != nil {
						err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("第%s名", core.NumToChinese(score.Rank)))
					if err != nil {
						err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
					if err != nil {
						err = fmt.Errorf("设置单元格格式发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					// 号码
					cell, err = excel.CellIndexToCode(6, index+1)
					if err != nil {
						err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellValue(sheet, cell, score.Code)
					if err != nil {
						err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
					if err != nil {
						err = fmt.Errorf("设置单元格格式发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					// 单位
					cell, err = excel.CellIndexToCode(7, index+1)
					if err != nil {
						err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellValue(sheet, cell, fmt.Sprintf("%s%d", gradeAlias, score.ClassNum))
					if err != nil {
						err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
					if err != nil {
						err = fmt.Errorf("设置单元格格式发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					// 姓名
					cell, err = excel.CellIndexToCode(8, index+1)
					if err != nil {
						err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellValue(sheet, cell, score.Name)
					if err != nil {
						err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
					if err != nil {
						err = fmt.Errorf("设置单元格格式发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					// 成绩
					cell, err = excel.CellIndexToCode(9, index+1)
					if err != nil {
						err = fmt.Errorf("数字转单元格代码，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellValue(sheet, cell, score.Score.InexactFloat64())
					if err != nil {
						err = fmt.Errorf("写入单元格内容，发生错误，%w", err)
						logrus.Error(err)
						return err
					}

					err = excelFile.SetCellStyle(sheet, cell, cell, contentStyle)
					if err != nil {
						err = fmt.Errorf("设置单元格格式发生错误，%w", err)
						logrus.Error(err)
						return err
					}
				}
			}

			var rowCount = 10

			for rowIndex := range rowCount {
				err = excelFile.SetRowHeight(sheet, rowIndex+1, rowHeight)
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
		var filename = url.QueryEscape(fmt.Sprintf("%s_%s_%s_%s比赛数据导出.xlsx", gradeName, gender, sportEvent.Name, stage))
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
