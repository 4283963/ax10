package model

import "time"

type Table struct {
	ID        string    `gorm:"column:id;type:varchar(32);primaryKey" json:"id"`
	TableNo   string    `gorm:"column:table_no;type:varchar(20);not null" json:"tableNo"`
	RoomName  string    `gorm:"column:room_name;type:varchar(50)" json:"roomName"`
	SeatCount int       `gorm:"column:seat_count;default:4" json:"seatCount"`
	Status    string    `gorm:"column:status;type:varchar(20);default:idle" json:"status"`
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

func (Table) TableName() string {
	return "tables"
}
