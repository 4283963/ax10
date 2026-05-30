package service

import (
	"context"
	"fmt"

	"ordering-system/ws"

	"github.com/go-redis/redis/v9"
	"github.com/gorilla/websocket"
)

type WebSocketService struct {
	hub *ws.Hub
	rdb *redis.Client
}

func NewWebSocketService(hub *ws.Hub, rdb *redis.Client) *WebSocketService {
	return &WebSocketService{hub: hub, rdb: rdb}
}

func (s *WebSocketService) HandleConnection(ctx context.Context, conn *websocket.Conn, tableID, userID string) {
	client := &ws.Client{
		Hub:     s.hub,
		Conn:    conn,
		Send:    make(chan []byte, 256),
		TableID: tableID,
		UserID:  userID,
	}

	s.hub.Register() <- client

	go client.WritePump()
	go client.ReadPump()
}

func (s *WebSocketService) GetOnlineUsers(ctx context.Context, tableID string) ([]ws.OnlineUser, error) {
	return s.hub.GetOnlineUsers(ctx, tableID)
}

func (s *WebSocketService) GetOnlineUserCount(ctx context.Context, tableID string) (int, error) {
	key := fmt.Sprintf("online:%s", tableID)
	members, err := s.rdb.SCard(ctx, key).Result()
	return int(members), err
}
