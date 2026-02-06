package category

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
	var req CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	category, err := h.service.Create(req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create category", err.Error())
		return
	}

	shared.SendCreated(c, "Category created successfully", ToCategoryResponse(category))
}

func (h *Handler) GetAll(c *gin.Context) {
	categories, err := h.service.GetAll()
	if err != nil {
		shared.SendInternalServerError(c, "Failed to fetch categories", err.Error())
		return
	}

	shared.SendOK(c, "Categories fetched successfully", ToCategoryResponses(categories))
}

func (h *Handler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		shared.SendBadRequest(c, "Invalid ID", err.Error())
		return
	}

	var req UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	category, err := h.service.Update(uint(id), req)
	if err != nil {
		shared.SendNotFound(c, "Category not found", err.Error())
		return
	}

	shared.SendOK(c, "Category updated successfully", ToCategoryResponse(category))
}
