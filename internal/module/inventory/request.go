package inventory

type CreateInventoryRequest struct {
	ProductID uint `json:"product_id"`
	Stock     int  `json:"stock"`
}

type UpdateStockRequest struct {
	Stock int `json:"stock"`
}
