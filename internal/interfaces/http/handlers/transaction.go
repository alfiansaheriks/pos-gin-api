package handlers

import (
	"pos-gin-api/internal/application/usecases"
	"pos-gin-api/internal/interfaces/http/dto"
	"pos-gin-api/internal/shared"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	useCase *usecases.TransactionUseCase
}

func NewTransactionHandler(useCase *usecases.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{useCase: useCase}
}

func (h *TransactionHandler) Create(c *gin.Context) {
	var req dto.CreateTransactionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		shared.SendBadRequest(c, "Invalid request", err.Error())
		return
	}

	transaction, err := h.useCase.CreateTransaction(req)
	if err != nil {
		shared.SendInternalServerError(c, "Failed to create transaction", err.Error())
		return
	}

	shared.SendCreated(c, "Transaction created successfully", dto.ToTransactionResponse(transaction))
}
