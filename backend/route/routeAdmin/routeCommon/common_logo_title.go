package routeCommon

import (
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/domainSport"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type CommonLogoActionParam struct {
}

type CommonLogoActionResult struct {
	core.ResultMessage
	Title string `json:"title"`
}

func commonLogoTitleRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = CommonLogoActionParam
	type ActionResult = CommonLogoActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.LoginRequired,
	}

	routerGroup.POST("logo_title", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var db = core.GetDb()

		var title = ""
		var sm = domainSport.SportMeetTable()
		_, err = db.From(sm).
			Where(sm.Current.Eq(true)).
			Select(sm.Name).
			Limit(1).
			ScanVal(&title)
		if err != nil {
			err = fmt.Errorf("查询举行中运动会名称，发生错误，%w", err)
			logrus.Error(err)
			return err
		}

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "success",
			Title:   title,
		})

		return nil
	}))
}
