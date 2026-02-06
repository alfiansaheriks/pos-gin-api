package inventory

import (
	"pos-gin-api/internal/shared"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) CreateInventory(c *gin.Context) {
	var req CreateInventoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request payload", err.Error())
		return
	}

	inv, err := h.service.Create(req)
	if err != nil {
		shared.SendBadRequest(c, "Failed to create inventory", err.Error())
		return
	}

	shared.SendCreated(c, "Inventory created successfully", ToInventoryResponse(inv))
}

func (h *Handler) UpdateStock(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("product_id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid product ID", err.Error())
		return
	}

	var req UpdateStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request payload", err.Error())
		return
	}

	inv, err := h.service.UpdateStock(uint(productID), req)
	if err != nil {
		shared.SendNotFound(c, "Inventory not found", err.Error())
		return
	}

	shared.SendOK(c, "Stock updated successfully", ToInventoryResponse(inv))
}

func (h *Handler) GetByProductID(c *gin.Context) {
	productID, err := strconv.Atoi(c.Param("product_id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid product ID", err.Error())
		return
	}

	inv, err := h.service.FindByProductID(uint(productID))
	if err != nil {
		shared.SendNotFound(c, "Inventory not found", err.Error())
		return
	}

	shared.SendOK(c, "Inventory fetched successfully", ToInventoryResponse(inv))
}
