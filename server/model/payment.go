package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

type OrderStatus string

const (
	OrderStatusPending      OrderStatus = "pending"
	OrderStatusConfirmed    OrderStatus = "confirmed"
	OrderStatusPreparing    OrderStatus = "preparing"
	OrderStatusServed       OrderStatus = "served"
	OrderStatusSplitPaying  OrderStatus = "split_paying"
	OrderStatusPaid         OrderStatus = "paid"
	OrderStatusCompleted    OrderStatus = "completed"
	OrderStatusCancelled    OrderStatus = "cancelled"
)

type Payment struct {
	ID            string          `gorm:"column:id;type:varchar(32);primaryKey" json:"id"`
	OrderID       string          `gorm:"column:order_id;type:varchar(32);not null;index" json:"orderId"`
	TableID       string          `gorm:"column:table_id;type:varchar(32);not null;index" json:"tableId"`
	UserID        string          `gorm:"column:user_id;type:varchar(64);not null;index" json:"userId"`
	UserName      string          `gorm:"column:user_name;type:varchar(100)" json:"userName"`
	Amount        decimal.Decimal `gorm:"column:amount;type:decimal(10,2);not null" json:"amount"`
	Status        PaymentStatus   `gorm:"column:status;type:varchar(20);default:pending" json:"status"`
	PayMethod     string          `gorm:"column:pay_method;type:varchar(20)" json:"payMethod"`
	PayTime       *time.Time      `gorm:"column:pay_time" json:"payTime"`
	TransactionID string          `gorm:"column:transaction_id;type:varchar(100)" json:"transactionId"`
	CreatedAt     time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt     time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (Payment) TableName() string {
	return "payments"
}

type SplitPayInfo struct {
	OrderID       string  `json:"orderId"`
	TableID       string  `json:"tableId"`
	TotalAmount   float64 `json:"totalAmount"`
	PersonCount   int     `json:"personCount"`
	PerPerson     float64 `json:"perPerson"`
	Remainder     float64 `json:"remainder"`
	Payments      []*Payment `json:"payments"`
}
