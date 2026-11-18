package sport_event_score_route

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"cube/core"
	"cube/domain/pass_res"
	"cube/domain/sport_domain"
	"cube/domain/sport_domain/athlete_grade"
	"cube/route/action"

	"github.com/doug-martin/goqu/v9"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"

	"github.com/xuri/excelize/v2"
)

type SportEventScoreImportActionParam struct {
	EventId int64 `form:"eventId" json:"eventId"`
}

func (p *SportEventScoreImportActionParam) Validate() error {
	if p.EventId <= 0 {
		return fmt.Errorf("比赛Id不能为空")
	}

	return nil
}

type SportEventScoreImportActionResult struct {
	core.ResultMessage
}

func sportEventScoreImportRoute(router *gin.RouterGroup) {
	type ActionParam = SportEventScoreImportActionParam
	type ActionResult = SportEventScoreImportActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     pass_res.AdminOnly,
	}

	router.POST("sport_event_score_import", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.Bind(&param)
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
		var scoreList = make([]sport_domain.SportEventScoreEntity, 0)

		var rowIndex = 0
		for rows.Next() {
			rowIndex++

			row, err := rows.Columns()
			if err != nil {
				err = fmt.Errorf("获取excel行中的列，错误，%w", err)
				logrus.Error(err)
				return err
			}

			var score sport_domain.SportEventScoreEntity

			var rowComplete = false

			for index, value := range row {
				value = strings.TrimSpace(value)

				if index == 0 && value == "" {
					rowComplete = true
					break
				}

				var current = -1

				// 号码
				current++
				if index == current {
					score.Code = value
				}

				// // 年级
				// current++
				// if index == current {
				//	if value == "" {
				//		return core.ValidationError(fmt.Sprintf("第%d行，年级不能为空", rowIndex+1))
				//	}
				//
				//	var grade = ag.GetByName(value)
				//	if grade == ag.None() {
				//		return core.ValidationError(fmt.Sprintf("第%d行，年级数据录入有误", rowIndex+1))
				//	}
				//
				//	score.Grade = grade.Id
				// }

				// 班级
				current++
				if index == current {
					if value == "" {
						return core.ValidationError(fmt.Sprintf("第%d行，班级不能为空", rowIndex+1))
					}

					var val = ([]rune)(value)
					var gradeCode = string(val[0])
					var classCode = strings.TrimSpace(string(val[1:]))

					var grade = athlete_grade.GetByName(gradeCode)
					if grade == athlete_grade.None() {
						return core.ValidationError(fmt.Sprintf("第%d行，年级数据录入有误", rowIndex+1))
					}

					score.Grade = grade.Id

					classNum, err := strconv.Atoi(classCode)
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
			}

			scoreList = append(scoreList, score)

			if rowComplete {
				break
			}
		}

		// 做数据插入或更新
		var codeList = make([]string, 0)
		for _, score := range scoreList {
			codeList = append(codeList, score.Code)
		}

		if len(codeList) == 0 {
			return core.ValidationError("导入的数据列表不能为空")
		}

		var sec = sport_domain.SportEventScoreTable()
		var scoreListExisting = make([]sport_domain.SportEventScoreEntity, 0)
		err = db.From(sec).Select(goqu.Star()).Where(sec.SportEventId.Eq(param.EventId)).ScanStructs(&scoreListExisting)
		if err != nil {
			err = fmt.Errorf("查询已存在的得分列表，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		var findExistingScore = func(code string) *sport_domain.SportEventScoreEntity {
			for _, score := range scoreListExisting {
				if score.Code == code {
					return &score
				}
			}

			return nil
		}

		for _, score := range scoreList {
			if scoreExisting := findExistingScore(score.Code); scoreExisting != nil {
				_, err = db.Update(sec, core.Record{
					sec.Id:           scoreExisting.Id,
					sec.SportMeetId:  sportEvent.SportMeetId,
					sec.SportEventId: sportEvent.Id,
					sec.Grade:        score.Grade,
					sec.ClassNum:     score.ClassNum,
					sec.Gender:       score.Gender,
					sec.Name:         score.Name,
					sec.Score:        score.Score,
				})

				if err != nil {
					err = fmt.Errorf("导入时更新已有得分，发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			} else {
				_, err = db.Save(sec, core.Record{
					sec.SportMeetId:  sportEvent.SportMeetId,
					sec.SportEventId: sportEvent.Id,
					sec.Code:         score.Code,
					sec.Grade:        score.Grade,
					sec.ClassNum:     score.ClassNum,
					sec.Gender:       score.Gender,
					sec.Name:         score.Name,
					sec.Score:        score.Score,
					sec.Rank:         0,
				})

				if err != nil {
					err = fmt.Errorf("比赛得分新增保存发生错误，%w", err)
					logrus.Error(err)
					return err
				}
			}
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "成绩导入成功",
		})

		return nil
	}))
}
