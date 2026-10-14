package routeJob

import (
	"fmt"
	"net/http"
	"strings"

	"sport/core"
	"sport/domain/passRes"
	"sport/job"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type JobListActionParam struct {
	Name string `form:"name"`
}

type JobEntryListItem struct {
	Id         int    `json:"id"`
	Name       string `json:"name"`
	Message    string `json:"message"`
	StatusName string `json:"statusName"`
	StatusTag  string `json:"statusTag"`
	PrevTime   string `json:"prevTime"`
	NextTime   string `json:"nextTime"`
}

type JobListActionResult struct {
	core.ResultMessage
	JobList  []JobEntryListItem `json:"jobList"`
	JobCount int                `json:"jobCount"`
}

func jobListRoute(routerGroup *gin.RouterGroup) {
	type ActionParam = JobListActionParam
	type ActionResult = JobListActionResult

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.AdminOnly,
	}

	routerGroup.POST("job_list", action.Handle(actionConfig, func(c *gin.Context) error {
		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		var nameQuery = strings.TrimSpace(param.Name)

		var jobEntryList = job.GetEntryList()
		var jobList = make([]JobEntryListItem, 0)
		for _, entry := range jobEntryList {
			var ei = job.GetEntryItemById(entry.ID)
			if ei == nil {
				ei = &job.EntryItem{}
			}

			if nameQuery == "" || strings.Contains(ei.Name, nameQuery) {
				jobList = append(jobList, JobEntryListItem{
					Id:         int(entry.ID),
					Name:       ei.Name,
					Message:    ei.Message,
					StatusName: ei.Status.Name,
					StatusTag:  ei.Status.Tag,
					PrevTime:   entry.Prev.Format("2006-01-02 15:04:05"),
					NextTime:   entry.Next.Format("2006-01-02 15:04:05"),
				})
			}
		}

		var jobCount = len(jobList)

		c.JSON(http.StatusOK, ActionResult{
			Success:  true,
			Message:  "success",
			JobList:  jobList,
			JobCount: jobCount,
		})

		return nil
	}))
}
