package routeHome

import (
	"errors"
	"fmt"
	"net/http"

	"sport/core"
	"sport/domain/passRes"
	"sport/route/action"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/sirupsen/logrus"
)

type HomeUploadFileParam struct {
}

type HomeUploadFileResult struct {
	core.ResultMessage
}

// 文件上传并限制上传大小的一个示例
// https://github.com/gin-gonic/examples/tree/master/upload-file/limit-bytes
func homeUploadFileRoute(routerGroup *gin.RouterGroup) {
	const maxUploadSize = 1 << 24 // 1 << 20 1MB, 1 << 24 16MB

	type ActionParam = HomeUploadFileParam
	type ActionResult = HomeUploadFileResult

	const fileFormName = "file"

	var actionConfig = &action.Config{
		Transaction: true,
		PassRes:     passRes.LoginRequired,
	}

	routerGroup.POST("home_upload_file", action.Handle(actionConfig, func(c *gin.Context) error {
		// Wrap the body reader so only MaxUploadSize bytes are allowed
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadSize)

		var param = ActionParam{}
		var err = c.ShouldBindWith(&param, binding.JSON)
		if err != nil {
			err = fmt.Errorf("数据绑定错误，%w", err)
			logrus.Error(err)
			return err
		}

		// Parse multipart form (limit maxMemory for demonstration, not for size restriction)
		if err := c.Request.ParseMultipartForm(maxUploadSize); err != nil {
			// Check for *http.MaxBytesError for upload size limit exceeded (portable way)
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				err = fmt.Errorf("上传文件不能大于 %d bytes, %w", maxUploadSize, err)
				logrus.Error(err)
				return err
			}

			// Other form errors
			err = fmt.Errorf("解析上传文件发生错误, %w", err)
			logrus.Error(err)
			return err
		}

		file, _, err := c.Request.FormFile(fileFormName)
		if err != nil {
			err = fmt.Errorf("上传文件%s表单字段不存在: %w", fileFormName, err)
			logrus.Error(err)
			return err
		}

		defer func() {
			err = file.Close()
			if err != nil {
				err = fmt.Errorf("关闭上传文件发生错误，%w", err)
				logrus.Error(err)
			}
		}()

		// For demonstration, we ignore saving the file, but could copy to disk or buffer
		// _, err = io.Copy(io.Discard, file) // Uncomment if you want to read all bytes

		c.JSON(http.StatusOK, ActionResult{
			Success: true,
			Message: "文件上传成功",
		})

		return nil
	}))
}
