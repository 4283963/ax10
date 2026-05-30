package model

import (
	"time"

	"github.com/shopspring/decimal"
)

type Dish struct {
	ID          uint            `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	CategoryID  uint            `gorm:"column:category_id;not null;index" json:"categoryId"`
	Name        string          `gorm:"column:name;type:varchar(100);not null" json:"name"`
	Description string          `gorm:"column:description;type:varchar(500)" json:"description"`
	Price       decimal.Decimal `gorm:"column:price;type:decimal(10,2);not null" json:"price"`
	Image       string          `gorm:"column:image;type:varchar(500)" json:"image"`
	Sales       int             `gorm:"column:sales;default:0" json:"sales"`
	Status      string          `gorm:"column:status;type:varchar(20);default:on" json:"status"`
	SpicyLevel  int             `gorm:"column:spicy_level;default:0" json:"spicyLevel"`
	Tags        string          `gorm:"column:tags;type:varchar(255)" json:"tags"`
	CreatedAt   time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt   time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

func (Dish) TableName() string {
	return "dishes"
}
