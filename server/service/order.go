package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"ordering-system/model"
	"ordering-system/repository"

	"github.com/go-redis/redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type OrderService struct {
	repo      *repository.OrderRepo
	tableRepo *repository.TableRepo
	cartSvc   *CartService
	rdb       *redis.Client
}

func NewOrderService(repo *repository.OrderRepo, tableRepo *repository.TableRepo, cartSvc *CartService, rdb *redis.Client) *OrderService {
	return &OrderService{repo: repo, tableRepo: tableRepo, cartSvc: cartSvc, rdb: rdb}
}

func (s *OrderService) SubmitOrder(ctx context.Context, tableID, submittedBy string, customerCount int, remark string) (*model.Order, error) {
	lockKey := fmt.Sprintf("lock:order:%s", tableID)
	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 10*time.Second).Result()
	if err != nil {
		return nil, fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("order is being submitted, please wait")
	}
	defer s.rdb.Del(ctx, lockKey)

	table, err := s.tableRepo.GetByID(tableID)
	if err != nil {
		return nil, fmt.Errorf("table not found: %w", err)
	}

	cartItems, err := s.cartSvc.GetAllItemsForOrder(ctx, tableID)
	if err != nil {
		return nil, fmt.Errorf("get cart failed: %w", err)
	}
	if len(cartItems) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	orderID := s.generateOrderID()
	totalAmount := decimal.Zero
	var orderItems []model.OrderItem

	for _, item := range cartItems {
		if item.Quantity <= 0 {
			zap.L().Error("skipping item with non-positive quantity", zap.Uint("dishId", item.DishID), zap.Int("qty", item.Quantity))
			continue
		}

		price := item.Price
		if price < 0 {
			zap.L().Error("found negative price, correcting", zap.Uint("dishId", item.DishID), zap.Float64("price", price))
			price = math.Abs(price)
		}

		qty := item.Quantity
		if qty > 99 {
			qty = 99
		}
		if qty < 1 {
			qty = 1
		}

		priceDec := decimal.NewFromFloat(price)
		qtyDec := decimal.NewFromInt(int64(qty))
		subtotal := priceDec.Mul(qtyDec)

		if subtotal.LessThan(decimal.Zero) {
			zap.L().Error("subtotal is negative, correcting", zap.Uint("dishId", item.DishID))
			subtotal = subtotal.Abs()
		}

		totalAmount = totalAmount.Add(subtotal)

		orderItems = append(orderItems, model.OrderItem{
			OrderID:  orderID,
			DishID:   item.DishID,
			DishName: item.DishName,
			Price:    priceDec,
			Quantity: qty,
			Subtotal: subtotal,
			AddedBy:  item.AddedBy,
		})
	}

	if len(orderItems) == 0 {
		return nil, fmt.Errorf("no valid items in cart")
	}

	if totalAmount.LessThan(decimal.Zero) {
		zap.L().Error("total amount is negative, correcting", zap.String("tableId", tableID))
		totalAmount = totalAmount.Abs()
	}

	order := &model.Order{
		ID:            orderID,
		TableID:       tableID,
		TableNo:       table.TableNo,
		RoomName:      table.RoomName,
		TotalAmount:   totalAmount,
		Status:        "pending",
		CustomerCount: customerCount,
		Remark:        remark,
		SubmittedBy:   submittedBy,
		Items:         orderItems,
	}

	if err := s.repo.Create(order, orderItems); err != nil {
		return nil, fmt.Errorf("create order failed: %w", err)
	}

	if err := s.cartSvc.ClearCart(ctx, tableID, submittedBy); err != nil {
		zap.L().Error("clear cart after order failed", zap.Error(err))
	}

	if err := s.tableRepo.UpdateStatus(tableID, "ordering"); err != nil {
		zap.L().Error("update table status failed", zap.Error(err))
	}

	s.publishOrderEvent(ctx, tableID, "order_submitted", map[string]interface{}{
		"orderId": orderID,
		"tableId": tableID,
	})

	created, err := s.repo.GetByID(orderID)
	if err != nil {
		return order, nil
	}
	return created, nil
}

func (s *OrderService) GetOrder(orderID string) (*model.Order, error) {
	return s.repo.GetByID(orderID)
}

func (s *OrderService) generateOrderID() string {
	now := time.Now()
	return fmt.Sprintf("ORD%s%04d", now.Format("20060102150405"), now.Nanosecond()/100000)
}

func (s *OrderService) publishOrderEvent(ctx context.Context, tableID, eventType string, data map[string]interface{}) {
	msg := map[string]interface{}{
		"type":      eventType,
		"data":      data,
		"timestamp": time.Now().UnixMilli(),
	}
	payload, _ := json.Marshal(msg)
	channel := "table:" + tableID
	if err := s.rdb.Publish(ctx, channel, string(payload)).Err(); err != nil {
		zap.L().Error("publish order event failed", zap.String("channel", channel), zap.Error(err))
	}
}
