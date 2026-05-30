package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"ordering-system/model"
	"ordering-system/repository"
	"ordering-system/ws"

	"github.com/go-redis/redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type PaymentService struct {
	paymentRepo *repository.PaymentRepo
	orderRepo   *repository.OrderRepo
	hub         *ws.Hub
	rdb         *redis.Client
}

func NewPaymentService(paymentRepo *repository.PaymentRepo, orderRepo *repository.OrderRepo, hub *ws.Hub, rdb *redis.Client) *PaymentService {
	return &PaymentService{
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
		hub:         hub,
		rdb:         rdb,
	}
}

func (s *PaymentService) generatePaymentID() string {
	now := time.Now()
	return fmt.Sprintf("PAY%s%04d", now.Format("20060102150405"), now.Nanosecond()/100000)
}

func (s *PaymentService) SplitBill(ctx context.Context, orderID, tableID, initiatorUserID string) (*model.SplitPayInfo, error) {
	lockKey := fmt.Sprintf("lock:split:%s", orderID)
	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 5*time.Second).Result()
	if err != nil {
		return nil, fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("split is in progress, please wait")
	}
	defer s.rdb.Del(ctx, lockKey)

	existing, err := s.paymentRepo.GetByOrderID(orderID)
	if err == nil && len(existing) > 0 {
		return nil, fmt.Errorf("order already split")
	}

	order, err := s.orderRepo.GetByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	if order.TableID != tableID {
		return nil, fmt.Errorf("order does not belong to this table")
	}

	onlineUsers, err := s.hub.GetOnlineUsers(ctx, tableID)
	if err != nil {
		return nil, fmt.Errorf("get online users failed: %w", err)
	}
	if len(onlineUsers) == 0 {
		return nil, fmt.Errorf("no online users")
	}

	totalAmount := order.TotalAmount.InexactFloat64()
	personCount := len(onlineUsers)
	perPerson := math.Floor(totalAmount*100/float64(personCount)) / 100
	remainder := math.Round((totalAmount - perPerson*float64(personCount)) * 100) / 100

	var payments []*model.Payment
	now := time.Now()

	for i, user := range onlineUsers {
		amount := perPerson
		if i == 0 && remainder > 0 {
			amount = math.Round((perPerson + remainder) * 100) / 100
		}

		payment := &model.Payment{
			ID:        s.generatePaymentID(),
			OrderID:   orderID,
			TableID:   tableID,
			UserID:    user.UserID,
			UserName:  user.UserName,
			Amount:    decimal.NewFromFloat(amount),
			Status:    model.PaymentStatusPending,
			CreatedAt: now,
			UpdatedAt: now,
		}
		payments = append(payments, payment)
	}

	if err := s.paymentRepo.CreateBatch(payments); err != nil {
		return nil, fmt.Errorf("create payments failed: %w", err)
	}

	if err := s.orderRepo.UpdateStatus(orderID, string(model.OrderStatusSplitPaying)); err != nil {
		zap.L().Warn("update order status failed", zap.Error(err))
	}

	for _, payment := range payments {
		payLink := fmt.Sprintf("/pay/%s", payment.ID)
		msgData := map[string]interface{}{
			"orderId":     orderID,
			"paymentId":   payment.ID,
			"amount":      payment.Amount.InexactFloat64(),
			"totalAmount": totalAmount,
			"personCount": personCount,
			"payLink":     payLink,
			"initiator":   initiatorUserID,
		}

		if err := s.hub.SendToUser(ctx, tableID, payment.UserID, "split_pay_request", msgData); err != nil {
			zap.L().Warn("send payment request failed", zap.String("userId", payment.UserID), zap.Error(err))
		}
	}

	s.hub.BroadcastToTable(ctx, tableID, "order_status_updated", map[string]interface{}{
		"orderId": orderID,
		"status":  model.OrderStatusSplitPaying,
	})

	return &model.SplitPayInfo{
		OrderID:     orderID,
		TableID:     tableID,
		TotalAmount: totalAmount,
		PersonCount: personCount,
		PerPerson:   perPerson,
		Remainder:   remainder,
		Payments:    payments,
	}, nil
}

func (s *PaymentService) GetPayment(ctx context.Context, paymentID string) (*model.Payment, error) {
	return s.paymentRepo.GetByID(paymentID)
}

func (s *PaymentService) ProcessPayment(ctx context.Context, paymentID string, payMethod string, transactionID string) (*model.Payment, error) {
	lockKey := fmt.Sprintf("lock:pay:%s", paymentID)
	locked, err := s.rdb.SetNX(ctx, lockKey, "1", 5*time.Second).Result()
	if err != nil {
		return nil, fmt.Errorf("acquire lock failed: %w", err)
	}
	if !locked {
		return nil, fmt.Errorf("payment is being processed, please wait")
	}
	defer s.rdb.Del(ctx, lockKey)

	payment, err := s.paymentRepo.GetByID(paymentID)
	if err != nil {
		return nil, fmt.Errorf("payment not found: %w", err)
	}

	if payment.Status == model.PaymentStatusPaid {
		return payment, nil
	}

	if payment.Status != model.PaymentStatusPending {
		return nil, fmt.Errorf("payment is not pending")
	}

	if err := s.paymentRepo.UpdateStatus(paymentID, model.PaymentStatusPaid, payMethod, transactionID); err != nil {
		return nil, fmt.Errorf("update payment status failed: %w", err)
	}

	paidCount, err := s.paymentRepo.CountPaidByOrderID(payment.OrderID)
	if err != nil {
		zap.L().Warn("count paid failed", zap.Error(err))
	}
	totalCount, err := s.paymentRepo.CountByOrderID(payment.OrderID)
	if err != nil {
		zap.L().Warn("count total failed", zap.Error(err))
	}

	paidPayload, _ := json.Marshal(map[string]interface{}{
		"paymentId":   paymentID,
		"orderId":     payment.OrderID,
		"userId":      payment.UserID,
		"userName":    payment.UserName,
		"amount":      payment.Amount.InexactFloat64(),
		"paidCount":   paidCount,
		"totalCount":  totalCount,
		"allPaid":     paidCount >= totalCount,
		"timestamp":   time.Now().UnixMilli(),
	})
	s.rdb.Publish(ctx, "table:"+payment.TableID, string(paidPayload))

	if paidCount >= totalCount {
		if err := s.orderRepo.UpdateStatus(payment.OrderID, string(model.OrderStatusPaid)); err != nil {
			zap.L().Warn("update order status to paid failed", zap.Error(err))
		}

		go func() {
			time.Sleep(200 * time.Millisecond)
			if err := s.orderRepo.UpdateStatus(payment.OrderID, string(model.OrderStatusCompleted)); err != nil {
				zap.L().Warn("update order status to completed failed", zap.Error(err))
			}

			statusPayload, _ := json.Marshal(map[string]interface{}{
				"orderId": payment.OrderID,
				"status":  model.OrderStatusCompleted,
			})
			s.rdb.Publish(context.Background(), "table:"+payment.TableID, string(statusPayload))
		}()
	}

	updatedPayment, _ := s.paymentRepo.GetByID(paymentID)
	return updatedPayment, nil
}

func (s *PaymentService) GetPaymentByOrderAndUser(ctx context.Context, orderID, userID string) (*model.Payment, error) {
	return s.paymentRepo.GetByOrderIDAndUser(orderID, userID)
}

func (s *PaymentService) GetPaymentsByOrder(ctx context.Context, orderID string) ([]*model.Payment, error) {
	return s.paymentRepo.GetByOrderID(orderID)
}
