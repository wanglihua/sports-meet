package routeStatic

import (
	"os"
	"path/filepath"

	"sport/config"
	"sport/core"

	"github.com/gin-gonic/gin"
)

func staticUploadRoute(routerGroup *gin.RouterGroup) {
	// 这个目录可以用户存放下载文件
	var uploadFileDir = filepath.Join(core.GetAppPath(), "static", "upload")
	if _, err := os.Stat(uploadFileDir); os.IsNotExist(err) { // 判断文件文件夹是不是存在
		err = os.MkdirAll(uploadFileDir, os.ModePerm)
		if err != nil {
			core.LogStartupError(err)
			return
		}
	}

	routerGroup.Static(config.UploadRouteUrl, uploadFileDir)
}
