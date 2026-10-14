package action

import (
	"sport/core"

	"github.com/gin-gonic/gin"
)

type Config struct {
	Transaction bool
	PassRes     int64
}

func Handle(cfg *Config, fn func(c *gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var transaction = false
		var passRes = int64(0)

		if cfg != nil {
			transaction = cfg.Transaction
			passRes = cfg.PassRes
		}

		core.ErrorHandle(c, func() error {
			// check user auth
			_ = passRes

			if !transaction {
				return fn(c)
			}

			return core.Transaction(func() error {
				return fn(c)
			})
		})
	}
}
