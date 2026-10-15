package routeSportEventScore

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"

	"github.com/xuri/excelize/v2"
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

		defer func() {
			err := file.Close()
			if err != nil {
				err = fmt.Errorf("关闭上传文件 file，发生错误，%w", err)
				logrus.Error(err)
			}
		}()

		excelFile, err := excelize.OpenReader(file)
		if err != nil {
			err = fmt.Errorf("打开Excel文件，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		defer func() {
			err := excelFile.Close()
			if err != nil {
				err = fmt.Errorf("关闭Excel文件，发生错误，%w", err)
				logrus.Error(err)
			}
		}()

		var sheetList = excelFile.GetSheetList()
		if len(sheetList) == 0 {
			return core.ValidationError("excel文件中没有找到工作表")
		}

		// 只导入第一个工作表
		var sheet = sheetList[0]

		rows, err := excelFile.Rows(sheet)
		if err != nil {
			err = fmt.Errorf("获取工作表行，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		defer func() {
			err := rows.Close()
			if err != nil {
				err = fmt.Errorf("关闭工作表行，发生错误，%w", err)
				logrus.Error(err)
			}
		}()

		// 略过标题行
		rows.Next()

		// 循环数据行
		var scoreList = make([]domainSport.SportEventScoreEntity, 0)

		var ag = domainSport.AthleteGrade{}
		var rowIndex = 0
		for rows.Next() {
			rowIndex++

			row, err := rows.Columns()
			if err != nil {
				err = fmt.Errorf("获取excel行中的列，错误，%w", err)
				logrus.Error(err)
				return err
			}

			var rowComplete = false

			for index, value := range row {
				value = strings.TrimSpace(value)

				if index == 0 && value == "" {
					rowComplete = true
					break
				}

				var current = -1

				var score domainSport.SportEventScoreEntity

				// 号码
				current++
				if index == current {
					score.Code = value
				}

				// 年级
				current++
				if index == current {
					if value == "" {
						return core.ValidationError(fmt.Sprintf("第%d行，年级不能为空", rowIndex+1))
					}

					var grade = ag.GetByName(value)
					if grade == ag.None() {
						return core.ValidationError(fmt.Sprintf("第%d行，年级数据录入有误", rowIndex+1))
					}

					score.Grade = grade.Id
				}

				// 班级
				current++
				if index == current {
					if value == "" {
						return core.ValidationError(fmt.Sprintf("第%d行，班级不能为空", rowIndex+1))
					}

					classNum, err := strconv.Atoi(value)
					if err != nil {
						return core.ValidationError(fmt.Sprintf("第%d行，班级数据录入有误", rowIndex+1))
					}

					if classNum <= 0 || classNum > 1000 {
						return core.ValidationError(fmt.Sprintf("第%d行，班级数据录入有误", rowIndex+1))
					}

					score.ClassNum = int32(classNum)
				}

				// 姓名
				current++
				if index == current {
					if value == "" {
						return core.ValidationError(fmt.Sprintf("第%d行，姓名不能为空", rowIndex+1))
					}

					score.Name = value
				}

				// 得分
				current++
				if index == current {
					if value == "" {
						return core.ValidationError(fmt.Sprintf("第%d行，得分不能为空", rowIndex+1))
					}

					scoreNum, err := strconv.ParseFloat(value, 64)
					if err != nil {
						return core.ValidationError(fmt.Sprintf("第%d行，得分数据录入有误", rowIndex+1))
					}

					score.Score = decimal.NewFromFloat(scoreNum)
				}

				scoreList = append(scoreList, score)
			}

			if rowComplete {
				break
			}
		}

		// 做数据插入或更新

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "成绩导入成功",
		})

		return nil
	}))
}
