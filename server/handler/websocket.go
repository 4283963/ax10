package handler

import (
	"net/http"

	"ordering-system/service"
	"ordering-system/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	svc *service.WebSocketService
	hub *ws.Hub
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func NewWebSocketHandler(svc *service.WebSocketService, hub *ws.Hub) *WebSocketHandler {
	return &WebSocketHandler{svc: svc, hub: hub}
}

func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	tableID := c.Param("tableId")
	userID := c.Param("userId")

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	h.svc.HandleConnection(c.Request.Context(), conn, tableID, userID)
}
