package routeSite

import (
	"testing"

	"sport/route/action"
	"sport/server"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSitePingRoute(t *testing.T) {
	var param = PingActionParam{Message: "hello"}
	var result PingActionResult

	var err = action.Test(
		func(engine *gin.Engine) error {
			sitePingRoute(server.CreateGinSiteGroup(engine))
			return nil
		},
		"/api/ping",
		action.TestOption{
			NoUserLogin: true,
		},
		param,
		&result,
	)

	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, true, result.Success)
	assert.Equal(t, "pong, hello", result.Message)
}
