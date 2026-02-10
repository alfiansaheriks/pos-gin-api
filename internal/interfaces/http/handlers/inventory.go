package handlers

import (
	"strconv"

	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/interfaces/http/dto"
	"pos-gin-api/internal/shared"

	"github.com/gin-gonic/gin"
)

type InventoryHandler struct {
	useCase *usecases.InventoryUseCase
}

func NewInventoryHandler(useCase *usecases.InventoryUseCase) *InventoryHandler {
	return &InventoryHandler{useCase: useCase}
}

func (h *InventoryHandler) CreateInventory(c *gin.Context) {
	var req dto.CreateInventoryRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	inventory, err := h.useCase.CreateInventory(req.ProductID, req.Stock)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create inventory", err.Error())
		return
	}

	shared.SendCreated(c, "Inventory created successfully", dto.ToInventoryResponse(inventory))
}

func (h *InventoryHandler) GetByProductID(c *gin.Context) {
	idParam := c.Param("productId")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid product ID", err.Error())
		return
	}

	inventory, err := h.useCase.GetByProductID(uint(id))
	if err != nil {
		shared.SendNotFound(c, "Inventory not found", err.Error())
		return
	}

	shared.SendOK(c, "Inventory fetched successfully", dto.ToInventoryResponse(inventory))
}

func (h *InventoryHandler) UpdateStock(c *gin.Context) {
	productIdParam := c.Param("product_id")
	productID, err := strconv.ParseUint(productIdParam, 10, 32)
	if err != nil {
		shared.SendBadRequest(c, "Invalid product ID", err.Error())
		return
	}

	var req dto.UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	inventory, err := h.useCase.UpdateStock(uint(productID), req.Stock)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to update stock", err.Error())
		return
	}

	shared.SendOK(c, "Stock updated successfully", dto.ToInventoryResponse(inventory))
}
