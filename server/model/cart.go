package model

type CartItem struct {
	DishID   uint    `json:"dishId"`
	DishName string  `json:"dishName"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
	AddedBy  string  `json:"addedBy"`
	AddedAt  int64   `json:"addedAt"`
}

type CartResponse struct {
	TableID string     `json:"tableId"`
	Items   []CartItem `json:"items"`
}
