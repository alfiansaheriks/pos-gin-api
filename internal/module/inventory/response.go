package inventory

import "pos-gin-api/internal/models"

type InventoryResponse struct {
	ID        uint `json:"id"`
	ProductID uint `json:"product_id"`
	Stock     int  `json:"stock"`
}

func ToInventoryResponse(inv *models.Inventory) InventoryResponse {
	return InventoryResponse{
		ID:        inv.ID,
		ProductID: inv.ProductID,
		Stock:     inv.Stock,
	}
}

func ToInventoriesResponse(inventories []models.Inventory) []InventoryResponse {
	responses := make([]InventoryResponse, len(inventories))
	for i, inventory := range inventories {
		responses[i] = ToInventoryResponse(&inventory)
	}
	return responses
}
