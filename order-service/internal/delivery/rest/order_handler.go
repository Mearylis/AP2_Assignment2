package rest

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"order_service/internal/usecase"
)

type OrderHandler struct {
	orderUC usecase.OrderUseCase
}

func NewOrderHandler(router *gin.Engine, orderUC usecase.OrderUseCase) {
	handler := &OrderHandler{
		orderUC: orderUC,
	}

	r := router.Group("/orders")
	{
		r.POST("", handler.CreateOrder)
	}
}

type createOrderRequest struct {
	CustomerID string `json:"customer_id" binding:"required"`
	ItemName   string `json:"item_name" binding:"required"`
	Amount     int64  `json:"amount" binding:"required"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	order, err := h.orderUC.CreateOrder(c.Request.Context(), req.CustomerID, req.ItemName, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Order created", "order": order})
}
