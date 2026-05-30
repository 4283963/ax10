package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Order struct {
	ID            string          `gorm:"column:id;type:varchar(32);primaryKey" json:"id"`
	TableID       string          `gorm:"column:table_id;type:varchar(32);not null;index" json:"tableId"`
	TableNo       string          `gorm:"column:table_no;type:varchar(20)" json:"tableNo"`
	RoomName      string          `gorm:"column:room_name;type:varchar(50)" json:"roomName"`
	TotalAmount   decimal.Decimal `gorm:"column:total_amount;type:decimal(10,2);not null" json:"totalAmount"`
	Status        string          `gorm:"column:status;type:varchar(20);default:pending" json:"status"`
	CustomerCount int             `gorm:"column:customer_count;default:1" json:"customerCount"`
	Remark        string          `gorm:"column:remark;type:varchar(500)" json:"remark"`
	SubmittedBy   string          `gorm:"column:submitted_by;type:varchar(100)" json:"submittedBy"`
	CreatedAt     time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt     time.Time       `gorm:"column:updated_at" json:"updatedAt"`
	Items         []OrderItem     `gorm:"foreignKey:OrderID" json:"items"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderItem struct {
	ID        uint            `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	OrderID   string          `gorm:"column:order_id;type:varchar(32);not null;index" json:"orderId"`
	DishID    uint            `gorm:"column:dish_id;not null" json:"dishId"`
	DishName  string          `gorm:"column:dish_name;type:varchar(100);not null" json:"dishName"`
	Price     decimal.Decimal `gorm:"column:price;type:decimal(10,2);not null" json:"price"`
	Quantity  int             `gorm:"column:quantity;not null" json:"quantity"`
	Subtotal  decimal.Decimal `gorm:"column:subtotal;type:decimal(10,2);not null" json:"subtotal"`
	AddedBy   string          `gorm:"column:added_by;type:varchar(100)" json:"addedBy"`
	CreatedAt time.Time       `gorm:"column:created_at" json:"createdAt"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
