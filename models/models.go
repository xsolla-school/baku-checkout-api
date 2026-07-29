package models

// Define your domain models here:
// - Item: ID (int), Name (string), Description (string), Price (int, in cents), Stock (int)
// - LineItem: ItemID (int), Quantity (int), Price (int)
// - Order: ID (int), UserID (int), Items ([]LineItem), Total (int), Status (string)

type OrderStatus string

type ItemCategory string

const (
	OrderStatusPaid   OrderStatus = "paid"
	OrderStatusFailed OrderStatus = "failed"
)

const (
	ItemCategoryElectronics ItemCategory = "electronics"
	ItemCategoryClothes     ItemCategory = "clothes"
	ItemCategoryFood        ItemCategory = "food"
)

type Item struct {
	ID          int          `json:"id"`
	Name        string       `json:"name"`
	Category    ItemCategory `json:"category"`
	Description string       `json:"description"`
	Price       int          `json:"price"`
	StockSize   int          `json:"stock_size"`
}
type LineItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}
type Order struct {
	ID         int         `json:"id"`
	UserID     int         `json:"user_id"`
	Items      []LineItem  `json:"line_items"`
	TotalPrice int         `json:"total_price"`
	Status     OrderStatus `json:"status"`
}
