package dto

type CreateOrderRequest struct {
	ProductID string `json:"productId" binding:"required"`
}

type CreateOrderResponse struct {
	OrderID string `json:"orderId"`
	Status  string `json:"status"`
}
