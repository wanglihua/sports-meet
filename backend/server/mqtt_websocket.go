package server

import (
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"

	"cube/config"
	"cube/core"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/sirupsen/logrus"
)

// ErrInvalidMessage indicates that a message payload was not valid.
var ErrInvalidMessage = errors.New("message type not binary")

var _ listeners.Listener = (*Websocket)(nil)

// Websocket is a listener for establishing websocket connections.
type Websocket struct { // [MQTT-4.2.0-1]
	ginEngine *gin.Engine
	establish listeners.EstablishFn // the server's establish connection handler
	upgrader  *websocket.Upgrader   //  upgrade the incoming http/tcp connection to a websocket compliant connection.
}

// NewWebsocket initializes and returns a new Websocket listener, listening on an address.
func NewWebsocket(engine *gin.Engine) *Websocket {
	return &Websocket{
		ginEngine: engine,
		upgrader: &websocket.Upgrader{
			Subprotocols: []string{"mqtt"},
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

func (l *Websocket) ID() string {
	return "mqtt_websocket"
}

func (l *Websocket) Address() string {
	return config.MqttWebSocketUrl
}

func (l *Websocket) Protocol() string {
	return config.MqttWebSocketProtocol
}

// Init initializes the listener.
func (l *Websocket) Init(log *slog.Logger) error {

	l.ginEngine.GET(config.MqttWebSocketUrl, func(c *gin.Context) {
		conn, err := l.upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			_ = core.HandleError(err)
			return
		}

		defer func() {
			err = conn.Close()
			if err != nil {
				_ = core.HandleError(err)
			}
		}()

		err = l.establish(l.ID(), &wsConn{Conn: conn.NetConn(), c: conn})
		if err != nil {
			logrus.Warn(err)
		}
	})

	return nil
}

// Serve starts waiting for new Websocket connections, and calls the connection
// establishment callback for any received.
func (l *Websocket) Serve(establish listeners.EstablishFn) {
	l.establish = establish
}

// Close closes the listener and any client connections.
func (l *Websocket) Close(closeClients listeners.CloseFn) {
	closeClients(l.ID())
}

var _ net.Conn = (*wsConn)(nil)

type wsConn struct {
	net.Conn
	c *websocket.Conn

	// reader for the current message (can be nil)
	r io.Reader
}

// Read reads the next span of bytes from the websocket connection and returns the number of bytes read.
func (ws *wsConn) Read(p []byte) (int, error) {
	if ws.r == nil {
		op, r, err := ws.c.NextReader()
		if err != nil {
			return 0, err
		}

		if op != websocket.BinaryMessage {
			err = ErrInvalidMessage
			return 0, err
		}

		ws.r = r
	}

	var n int
	for {
		// buffer is full, return what we've read so far
		if n == len(p) {
			return n, nil
		}

		br, err := ws.r.Read(p[n:])
		n += br
		if err != nil {
			// when ANY error occurs, we consider this the end of the current message (either because it really is, via
			// io.EOF, or because something bad happened, in which case we want to drop the remainder)
			ws.r = nil

			if errors.Is(err, io.EOF) {
				err = nil
			}

			return n, err
		}
	}
}

// Write writes bytes to the websocket connection.
func (ws *wsConn) Write(p []byte) (int, error) {
	err := ws.c.WriteMessage(websocket.BinaryMessage, p)
	if err != nil {
		return 0, err
	}

	return len(p), nil
}

// Close signals the underlying websocket conn to close.
func (ws *wsConn) Close() error {
	return ws.Conn.Close()
}
