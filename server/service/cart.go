package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"ordering-system/model"
	"ordering-system/repository"

	"github.com/go-redis/redis/v9"
	"go.uber.org/zap"
)

type CartService struct {
	rdb      *redis.Client
	dishRepo *repository.DishRepo
}

func NewCartService(rdb *redis.Client, dishRepo *repository.DishRepo) *CartService {
	return &CartService{rdb: rdb, dishRepo: dishRepo}
}

func (s *CartService) cartKey(tableID string) string {
	return fmt.Sprintf("cart:%s", tableID)
}

func (s *CartService) itemField(dishID uint) string {
	return fmt.Sprintf("item:%d", dishID)
}

func (s *CartService) lockKey(tableID string, dishID uint) string {
	return fmt.Sprintf("lock:cart:%s:%d", tableID, dishID)
}

func (s *CartService) AddItem(ctx context.Context, tableID string, dishID uint, quantity int, userID, userName string) error {
	if quantity <= 0 {
		return fmt.Errorf("quantity must be greater than 0")
	}
	if quantity > 99 {
		return fmt.Errorf("quantity exceeds maximum limit")
	}

	dish, err := s.dishRepo.GetDishByID(dishID)
	if err != nil {
		return fmt.Errorf("dish not found: %w", err)
	}

	key := s.cartKey(tableID)
	field := s.itemField(dishID)
	lockKey := s.lockKey(tableID, dishID)

	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 3*time.Second).Result()
	if err != nil {
		return fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return fmt.Errorf("operation too frequent, please try again")
	}
	defer s.rdb.Del(ctx, lockKey)

	txf := func(tx *redis.Tx) error {
		data, err := tx.HGet(ctx, key, field).Result()
		if err != nil && err != redis.Nil {
			return err
		}

		var item model.CartItem
		if err == redis.Nil {
			item = model.CartItem{
				DishID:   dishID,
				DishName: dish.Name,
				Price:    dish.Price.InexactFloat64(),
				Quantity: quantity,
				AddedBy:  userName,
				AddedAt:  time.Now().UnixMilli(),
			}
		} else {
			if err := json.Unmarshal([]byte(data), &item); err != nil {
				return err
			}
			newQty := item.Quantity + quantity
			if newQty > 99 {
				newQty = 99
			}
			item.Quantity = newQty
			item.AddedAt = time.Now().UnixMilli()
		}

		newData, _ := json.Marshal(item)
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.HSet(ctx, key, field, string(newData))
			pipe.HSet(ctx, key, "_updatedAt", time.Now().UnixMilli())
			return nil
		})
		return err
	}

	for i := 0; i < 3; i++ {
		err := s.rdb.Watch(ctx, txf, key)
		if err == nil {
			break
		}
		if err == redis.TxFailedErr {
			continue
		}
		return err
	}

	s.publishCartEvent(ctx, tableID, "item_added", map[string]interface{}{
		"dishId":   dishID,
		"dishName": dish.Name,
		"quantity": quantity,
		"addedBy":  userID,
		"userName": userName,
	})

	return nil
}

func (s *CartService) UpdateItem(ctx context.Context, tableID string, dishID uint, quantity int, userID string) error {
	if quantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}
	if quantity > 99 {
		return fmt.Errorf("quantity exceeds maximum limit")
	}

	key := s.cartKey(tableID)
	field := s.itemField(dishID)
	lockKey := s.lockKey(tableID, dishID)

	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 3*time.Second).Result()
	if err != nil {
		return fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return fmt.Errorf("operation too frequent, please try again")
	}
	defer s.rdb.Del(ctx, lockKey)

	if quantity <= 0 {
		err := s.rdb.Watch(ctx, func(tx *redis.Tx) error {
			exists, err := tx.HExists(ctx, key, field).Result()
			if err != nil {
				return err
			}
			if !exists {
				return nil
			}
			_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
				pipe.HDel(ctx, key, field)
				pipe.HSet(ctx, key, "_updatedAt", time.Now().UnixMilli())
				return nil
			})
			return err
		}, key)

		if err == redis.TxFailedErr {
			return nil
		}
		if err != nil {
			return err
		}

		s.publishCartEvent(ctx, tableID, "item_removed", map[string]interface{}{
			"dishId":    dishID,
			"removedBy": userID,
		})
		return nil
	}

	txf := func(tx *redis.Tx) error {
		data, err := tx.HGet(ctx, key, field).Result()
		if err != nil {
			if err == redis.Nil {
				return fmt.Errorf("cart item not found")
			}
			return err
		}

		var item model.CartItem
		if err := json.Unmarshal([]byte(data), &item); err != nil {
			return err
		}

		item.Quantity = quantity
		item.AddedAt = time.Now().UnixMilli()

		newData, _ := json.Marshal(item)
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.HSet(ctx, key, field, string(newData))
			pipe.HSet(ctx, key, "_updatedAt", time.Now().UnixMilli())
			return nil
		})
		return err
	}

	for i := 0; i < 3; i++ {
		err := s.rdb.Watch(ctx, txf, key)
		if err == nil {
			break
		}
		if err == redis.TxFailedErr {
			continue
		}
		return err
	}

	s.publishCartEvent(ctx, tableID, "item_updated", map[string]interface{}{
		"dishId":    dishID,
		"quantity":  quantity,
		"updatedBy": userID,
	})

	return nil
}

func (s *CartService) RemoveItem(ctx context.Context, tableID string, dishID uint, userID string) error {
	key := s.cartKey(tableID)
	field := s.itemField(dishID)
	lockKey := s.lockKey(tableID, dishID)

	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 3*time.Second).Result()
	if err != nil {
		return fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return fmt.Errorf("operation too frequent, please try again")
	}
	defer s.rdb.Del(ctx, lockKey)

	err = s.rdb.Watch(ctx, func(tx *redis.Tx) error {
		exists, err := tx.HExists(ctx, key, field).Result()
		if err != nil {
			return err
		}
		if !exists {
			return nil
		}
		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.HDel(ctx, key, field)
			pipe.HSet(ctx, key, "_updatedAt", time.Now().UnixMilli())
			return nil
		})
		return err
	}, key)

	if err == redis.TxFailedErr {
		return nil
	}
	if err != nil {
		return err
	}

	s.publishCartEvent(ctx, tableID, "item_removed", map[string]interface{}{
		"dishId":    dishID,
		"removedBy": userID,
	})

	return nil
}

func (s *CartService) ClearCart(ctx context.Context, tableID string, userID string) error {
	key := s.cartKey(tableID)

	if err := s.rdb.Del(ctx, key).Err(); err != nil {
		return err
	}

	s.publishCartEvent(ctx, tableID, "cart_cleared", map[string]interface{}{
		"clearedBy": userID,
	})

	return nil
}

func (s *CartService) GetCart(ctx context.Context, tableID string) (*model.CartResponse, error) {
	key := s.cartKey(tableID)
	result, err := s.rdb.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	resp := &model.CartResponse{
		TableID: tableID,
		Items:   []model.CartItem{},
	}

	for field, val := range result {
		if field == "_updatedAt" {
			continue
		}
		var item model.CartItem
		if err := json.Unmarshal([]byte(val), &item); err != nil {
			zap.L().Warn("unmarshal cart item failed", zap.String("field", field), zap.String("value", val))
			continue
		}
		if item.Quantity <= 0 {
			zap.L().Warn("found invalid cart item, removing", zap.Uint("dishId", item.DishID), zap.Int("quantity", item.Quantity))
			s.rdb.HDel(ctx, key, field)
			continue
		}
		resp.Items = append(resp.Items, item)
	}

	return resp, nil
}

func (s *CartService) publishCartEvent(ctx context.Context, tableID, eventType string, data map[string]interface{}) {
	msg := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": time.Now().UnixMilli(),
	}
	payload, _ := json.Marshal(msg)
	channel := "table:" + tableID
	if err := s.rdb.Publish(ctx, channel, string(payload)).Err(); err != nil {
		zap.L().Error("publish cart event failed", zap.String("channel", channel), zap.Error(err))
	}
}

func (s *CartService) GetAllItemsForOrder(ctx context.Context, tableID string) ([]model.CartItem, error) {
	cart, err := s.GetCart(ctx, tableID)
	if err != nil {
		return nil, err
	}

	validItems := make([]model.CartItem, 0, len(cart.Items))
	for _, item := range cart.Items {
		if item.Quantity <= 0 {
			zap.L().Error("skipping invalid item in order", zap.Uint("dishId", item.DishID), zap.Int("qty", item.Quantity))
			continue
		}
		if item.Quantity > 99 {
			item.Quantity = 99
		}
		if item.Price < 0 {
			item.Price = math.Abs(item.Price)
		}
		validItems = append(validItems, item)
	}

	return validItems, nil
}

func (s *CartService) ParseDishID(field string) (uint, error) {
	suffix := field
	if len(field) > 5 && field[:5] == "item:" {
		suffix = field[5:]
	}
	id, err := strconv.ParseUint(suffix, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}
