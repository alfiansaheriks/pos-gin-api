package products

import (
	"pos-gin-api/internal/shared"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request payload", err.Error())
		return
	}

	prd, err := h.service.Create(req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create product", err.Error())
		return
	}

	shared.SendCreated(c, "Product created successfully", ToProductResponse(prd))
}

func (h *Handler) GetAll(c *gin.Context) {
	prds, err := h.service.GetAll()
	if err != nil {
		shared.SendInternalServerError(c, "Failed to fetch products", err.Error())
		return
	}

	shared.SendOK(c, "Products fetched successfully", ToProductResponses(prds))
}

func (h *Handler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	prd, err := h.service.GetByID(uint(id))
	if err != nil {
		shared.SendNotFound(c, "Product not found", err.Error())
		return
	}

	shared.SendOK(c, "Product fetched successfully", ToProductResponse(prd))
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	var req UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request payload", err.Error())
		return
	}

	prd, err := h.service.Update(uint(id), req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to update product", err.Error())
		return
	}

	shared.SendOK(c, "Product updated successfully", ToProductResponse(prd))
}

func (h *Handler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	if err := h.service.Delete(uint(id)); err != nil {
		shared.SendInternalServerError(c, "Failed to delete product", err.Error())
		return
	}

	shared.SendOK(c, "Product deleted successfully", nil)
}
