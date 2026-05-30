package model

import "time"

type DishCategory struct {
	ID        uint      `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"column:name;type:varchar(50);not null" json:"name"`
	Sort      int       `gorm:"column:sort;default:0" json:"sort"`
	Icon      string    `gorm:"column:icon;type:varchar(255)" json:"icon"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (DishCategory) TableName() string {
	return "dish_categories"
}
