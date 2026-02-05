package inventory

func ToInventoryResponse(inventory *Inventory) InventoryResponse {
	return InventoryResponse{
		ID:        inventory.ID,
		ProductID: inventory.ProductID,
		Stock:     inventory.Stock,
	}
}

func ToInventoriesResponse(inventories []Inventory) []InventoryResponse {
	res := make([]InventoryResponse, 0, len(inventories))
	for _, i := range inventories {
		res = append(res, ToInventoryResponse(&i))
	}
	return res
}
