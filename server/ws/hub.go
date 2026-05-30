package ws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/go-redis/redis/v9"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

type Client struct {
	Hub     *Hub
	Conn    *websocket.Conn
	Send    chan []byte
	TableID string
	UserID  string
}

type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	clients    map[string]map[*Client]bool
	broadcast  chan *BroadcastMsg
	register   chan *Client
	unregister chan *Client
	mu         sync.RWMutex
	rdb        *redis.Client
}

type BroadcastMsg struct {
	TableID string
	Data    []byte
}

type OnlineUser struct {
	UserID   string `json:"userId"`
	UserName string `json:"userName"`
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{
		clients:    make(map[string]map[*Client]bool),
		broadcast:  make(chan *BroadcastMsg, 256),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		rdb:        rdb,
	}
}

func (h *Hub) onlineKey(tableID string) string {
	return fmt.Sprintf("online:%s", tableID)
}

func (h *Hub) parseOnlineValue(val string) (string, string) {
	parts := strings.SplitN(val, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return val, val
}

func (h *Hub) formatOnlineValue(userID, userName string) string {
	return fmt.Sprintf("%s:%s", userID, userName)
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			if h.clients[client.TableID] == nil {
				h.clients[client.TableID] = make(map[*Client]bool)
			}
			h.clients[client.TableID][client] = true
			h.mu.Unlock()
			zap.L().Info("client connected", zap.String("tableId", client.TableID), zap.String("userId", client.UserID))

			key := h.onlineKey(client.TableID)
			if err := h.rdb.SAdd(context.Background(), key, client.UserID).Err(); err != nil {
				zap.L().Warn("add online user failed", zap.Error(err))
			}
			h.rdb.Expire(context.Background(), key, 24*time.Hour)

			h.broadcastOnlineCount(client.TableID)

		case client := <-h.unregister:
			h.mu.Lock()
			if clients, ok := h.clients[client.TableID]; ok {
				if _, ok := clients[client]; ok {
					delete(clients, client)
					close(client.Send)
					if len(clients) == 0 {
						delete(h.clients, client.TableID)
					}
				}
			}
			h.mu.Unlock()
			zap.L().Info("client disconnected", zap.String("tableId", client.TableID), zap.String("userId", client.UserID))

			key := h.onlineKey(client.TableID)
			if err := h.rdb.SRem(context.Background(), key, client.UserID).Err(); err != nil {
				zap.L().Warn("remove online user failed", zap.Error(err))
			}

			h.broadcastOnlineCount(client.TableID)

		case msg := <-h.broadcast:
			h.mu.RLock()
			clients := h.clients[msg.TableID]
			h.mu.RUnlock()
			for client := range clients {
				select {
				case client.Send <- msg.Data:
				default:
					h.mu.Lock()
					close(client.Send)
					delete(h.clients[msg.TableID], client)
					h.mu.Unlock()
				}
			}
		}
	}
}

func (h *Hub) Register() chan *Client {
	return h.register
}

func (h *Hub) GetOnlineUsers(ctx context.Context, tableID string) ([]OnlineUser, error) {
	key := h.onlineKey(tableID)
	vals, err := h.rdb.SMembers(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	users := make([]OnlineUser, 0, len(vals))
	for _, val := range vals {
		userID, userName := h.parseOnlineValue(val)
		users = append(users, OnlineUser{UserID: userID, UserName: userName})
	}
	return users, nil
}

func (h *Hub) GetOnlineUserCount(ctx context.Context, tableID string) (int, error) {
	key := h.onlineKey(tableID)
	count, err := h.rdb.SCard(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func (h *Hub) SetUserName(ctx context.Context, tableID, userID, userName string) error {
	key := h.onlineKey(tableID)
	oldVal := h.formatOnlineValue(userID, "")
	newVal := h.formatOnlineValue(userID, userName)
	pipe := h.rdb.Pipeline()
	pipe.SRem(ctx, key, oldVal)
	pipe.SAdd(ctx, key, newVal)
	_, err := pipe.Exec(ctx)
	return err
}

func (h *Hub) BroadcastToTable(ctx context.Context, tableID, msgType string, data interface{}) error {
	payload, err := json.Marshal(Message{
		Type: msgType,
		Data: data,
	})
	if err != nil {
		return err
	}

	channel := "table:" + tableID
	if err := h.rdb.Publish(ctx, channel, string(payload)).Err(); err != nil {
		return err
	}
	return nil
}

func (h *Hub) SendToUser(ctx context.Context, tableID, userID string, msgType string, data interface{}) error {
	payload, err := json.Marshal(Message{
		Type: msgType,
		Data: data,
	})
	if err != nil {
		return err
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	clients := h.clients[tableID]
	for client := range clients {
		if client.UserID == userID {
			select {
			case client.Send <- payload:
				return nil
			default:
				h.mu.RUnlock()
				h.mu.Lock()
				close(client.Send)
				delete(h.clients[tableID], client)
				h.mu.Unlock()
				h.mu.RLock()
			}
		}
	}
	return fmt.Errorf("user %s not connected", userID)
}

func (h *Hub) broadcastOnlineCount(tableID string) {
	count, _ := h.GetOnlineUserCount(context.Background(), tableID)
	users, _ := h.GetOnlineUsers(context.Background(), tableID)

	msg := map[string]interface{}{
		"type": "online_count",
		"data": map[string]interface{}{
			"tableId": tableID,
			"count":   count,
			"users":   users,
		},
		"timestamp": time.Now().UnixMilli(),
	}
	payload, _ := json.Marshal(msg)
	channel := "table:" + tableID
	h.rdb.Publish(context.Background(), channel, string(payload))
}

func (h *Hub) SubscribeTable(ctx context.Context, tableID string) {
	channel := "table:" + tableID
	sub := h.rdb.Subscribe(ctx, channel)
	defer sub.Close()

	ch := sub.Channel()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			h.broadcast <- &BroadcastMsg{
				TableID: tableID,
				Data:    []byte(msg.Payload),
			}
		}
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			ping, _ := json.Marshal(Message{Type: "ping"})
			if err := c.Conn.WriteMessage(websocket.TextMessage, ping); err != nil {
				return
			}
		}
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		if msg.Type == "pong" {
			c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			continue
		}

		if msg.Type == "set_user_name" {
			if userName, ok := msg.Data.(string); ok {
				c.Hub.SetUserName(context.Background(), c.TableID, c.UserID, userName)
			}
		}
	}
}
