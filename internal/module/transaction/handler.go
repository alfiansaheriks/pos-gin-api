package transaction

import (
	"pos-gin-api/internal/shared"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Bad Request", err.Error())
		return
	}

	trx, err := h.service.Create(req)
	if err != nil {
		shared.SendBadRequest(c, "Bad Request", err.Error())
		return
	}

	shared.SendCreated(c, "Transaction created successfully", ToTransactionResponse(trx))
}
