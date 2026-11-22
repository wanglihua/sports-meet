package server

import (
	"cube/config"
	"cube/core"
	"cube/middleware"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/memstore"
	sessionRedis "github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"
)

func CreateGinEngine() *gin.Engine {
	var engine = gin.Default()

	var store sessions.Store
	if config.AppRelease() == false { // 开发时是 Debug 模式，使用 redis 可以减少大量登录
		var redisAddress = config.GetEnv(config.RedisAddressEnv, config.RedisAddressDefault)
		var err error // 下面的 "=" 如果用 ":=" 会重新声明一个变量 store，造成上面的 var store sessions.Store 实际一直是 nil
		store, err = sessionRedis.NewStore(10, "tcp", redisAddress, "", "", []byte(config.SessionSecret))
		if err != nil {
			core.LogStartupError(err)
			return nil
		}

		const sessionMaxAge = 60 * 60 * 24 * 30 * 365

		store.Options(sessions.Options{
			Path:   "/", // 必须要加上这个，否则有可能会不同路径下产生不同的 session id
			MaxAge: sessionMaxAge,
		})

		redisStore, err := sessionRedis.GetRedisStore(store)
		if err != nil {
			core.LogStartupError(err)
			return nil
		}

		redisStore.SetKeyPrefix("sport:")
		redisStore.SetMaxAge(sessionMaxAge + 60) // redis 中比 session cookie 中多存那么一会会
	} else { // 生产环境暂时不用 redis，就放到内存中存储
		store = memstore.NewStore([]byte(config.SessionSecret))
		store.Options(sessions.Options{
			Path:   "/", // 必须要加上这个，否则有可能会不同路径下产生不同的 session id
			MaxAge: config.SessionTimeoutSeconds,
		})
	}

	engine.Use(sessions.Sessions(config.SessionName, store))

	// 把这些中间件放在上面的 session 配置之后，才能在中间件中正常使用session
	// 最上面的中间件先执行后退出

	// 如果配置成是反向代理的后端，这个gip压缩就不需要了
	// 这个必须放在 engine.Use(middleware.Site())后面，
	// 否则 Site() 中捕获异常后，压缩过程会被意外中断，造成客户端接收不到响应数据
	// engine.Use(gzip.Gzip(gzip.DefaultCompression))

	engine.Use(middleware.Site())
	engine.Use(middleware.CrossSite())

	engine.Use(gzip.Gzip(gzip.DefaultCompression)) // 还是放在这里，主要错误由 action.Handle() 来处理

	return engine
}

func CreateGinAdminGroup(engine *gin.Engine) *gin.RouterGroup {
	return engine.Group("/api/admin")
}

func CreateGinSiteGroup(engine *gin.Engine) *gin.RouterGroup {
	return engine.Group("/api")
}

func CreateGinStaticGroup(engine *gin.Engine) *gin.RouterGroup {
	return engine.Group("")
}
