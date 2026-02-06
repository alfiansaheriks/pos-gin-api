package shared

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type ResponseData struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

func SendSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, ResponseData{
		Status:  "success",
		Message: message,
		Data:    data,
	})
}

func SendError(c *gin.Context, statusCode int, message string, errors interface{}) {
	c.JSON(statusCode, ResponseData{
		Status:  "error",
		Message: message,
		Errors:  errors,
	})
}

func SendCreated(c *gin.Context, message string, data interface{}) {
	SendSuccess(c, http.StatusCreated, message, data)
}

func SendOK(c *gin.Context, message string, data interface{}) {
	SendSuccess(c, http.StatusOK, message, data)
}

func SendBadRequest(c *gin.Context, message string, errors interface{}) {
	SendError(c, http.StatusBadRequest, message, errors)
}

func SendNotFound(c *gin.Context, message string, errors interface{}) {
	SendError(c, http.StatusNotFound, message, errors)
}

func SendInternalServerError(c *gin.Context, message string, errors interface{}) {
	SendError(c, http.StatusInternalServerError, message, errors)
}

func SuccessResponse(message string, data interface{}, pagination interface{}) ResponseData {
	return ResponseData{
		Status:  "success",
		Message: message,
		Data:    data,
	}
}

func ErrorResponse(message string, errors interface{}) ResponseData {
	return ResponseData{
		Status:  "error",
		Message: message,
		Errors:  errors,
	}
}
