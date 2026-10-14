package routeSite

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

// just a websocket demo
func siteWebsocketRoute(routerGroup *gin.RouterGroup) {

	var upgrader = websocket.Upgrader{
		// Allow all origins for development; restrict this in production.
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	routerGroup.GET("websocket", func(c *gin.Context) {
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			logrus.Errorf("WebSocket upgrade error: %v", err)
			fmt.Printf("WebSocket upgrade error: %v\n", err)
			return
		}
		defer conn.Close()

		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				logrus.Errorf("Read error: %v", err)
				break
			}

			fmt.Printf("Received: %s\n", message)

			if err := conn.WriteMessage(messageType, message); err != nil {
				logrus.Errorf("Write error: %v", err)
				break
			}
		}

	})
}
