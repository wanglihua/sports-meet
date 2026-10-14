package core

import (
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"

	"sport/config"

	"github.com/gin-gonic/gin"
	fileRotateLogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"
)

// InitApp 这个方法在 main 的开头调用
func InitApp() error {

	err := config.LoadEnvFile()
	if err != nil {
		LogStartupError(err)
		return err
	}

	runtime.GOMAXPROCS(runtime.NumCPU())
	setupGinMode() // 这个放在下面的日志设置之前，因为日志设置里面要用到这个 gin mode
	setupLog()

	// 启动时自动加载，后面只需访问  Core.TimeLocation 就行。实际上数据库初始化时也加载过了
	_, err = LoadAsiaShanghaiTimeLocation()
	if err != nil {
		LogStartupError(err)
		return err
	}

	return nil
}

// LogStartupError 记录应用初始化时的错误，不是请求时。两者记录时有点不一样
func LogStartupError(err error) {
	logrus.Error(err)
	logrus.Error(string(debug.Stack()))
	fmt.Println(fmt.Sprint(err))
	fmt.Println(string(debug.Stack()))

	os.Exit(1) // 感觉这个退出还是需要的
}

func setupGinMode() {
	// 只有环境变量中有 GIN_MODE=debug 的才认定为 debug，其余的都认定为 release
	var ginModeDebugEnv = strings.EqualFold(os.Getenv(gin.EnvGinMode), gin.DebugMode)
	if ginModeDebugEnv {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
}

func setupLog() {
	logsPath := getLogsPath()
	if err := os.MkdirAll(logsPath, os.ModePerm); err != nil {
		fmt.Println(err.Error())
	}

	// fmt.Println(logsPath)

	rotateLogFile, err := fileRotateLogs.New(
		filepath.Join(logsPath, "%Y_%m_%d.log"),
		// fileRotateLogs.WithLinkName("/var/log/cli.log"), // 生成软链，指向最新日志文件
		// MaxAge and RotationCount cannot be both set  两者不能同时设置
		// fileRotateLogs.WithMaxAge(6*time.Minute), //clear 最小分钟为单位
		fileRotateLogs.WithRotationCount(100),        //number 默认100份 大于100份 或到了清理时间 开始清理
		fileRotateLogs.WithRotationTime(time.Minute), //rotate 最小为1分钟轮询。默认60s  低于1分钟就按1分钟来
	)

	if err != nil {
		log.Printf("failed to create fileRotateLogs: %s", err)
		return
	}

	logrus.SetReportCaller(true)
	logrus.SetOutput(rotateLogFile)

	//设置日志级别
	if gin.Mode() == gin.DebugMode {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.ErrorLevel)
	}

	// logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05.000",
		ForceColors:     false,
		DisableQuote:    true,
		DisableSorting:  false,
		SortingFunc: func(s []string) {
			priority := map[string]int{
				"time":  1,
				"level": 2,
				"file":  3,
				"func":  4,
				"msg":   5,
			}
			sort.SliceStable(s, func(i, j int) bool {
				pi, pj := priority[s[i]], priority[s[j]]
				switch {
				case pi > 0 && pj > 0:
					return pi < pj
				case pi > 0:
					return true
				case pj > 0:
					return false
				default:
					return s[i] < s[j]
				}
			})
		},
	})
}

func getLogsPath() string {
	return path.Join(GetAppPath(), "logs")
}
