package httptransport

import (
	"context"
	"net/http"
	"time"

	"order-services/internal/dto"
	"order-services/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc service.OrderService
}

func NewHandler(s service.OrderService) *Handler {
	return &Handler{svc: s}
}

func (h *Handler) Register(r *gin.Engine) {
	r.POST("/orders", h.createOrder)
	r.GET("/orders/product/:id", h.getOrdersByProduct)
	r.POST("/")
}

func (h *Handler) createOrder(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()
	id, err := h.svc.CreateOrder(ctx, req.ProductID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"orderId": id, "status": "PENDING"})
}

func (h *Handler) getOrdersByProduct(c *gin.Context) {
	pid := c.Param("id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()
	list, err := h.svc.GetOrdersByProduct(ctx, pid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}
