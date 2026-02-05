package inventory

type InventoryResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	Stock     int  `json:"stock"`
}
