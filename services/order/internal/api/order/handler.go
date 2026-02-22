package order

import (
	"awesomeProject/services/order/internal/model"
	"context"
	"log/slog"
)

type OrderService interface {
	CreateOrder(ctx context.Context, req model.CreateOrderRequest)
}
type Handler struct {
	orderService OrderService
	log          *slog.Logger
}

func NewHandler(orderService OrderService) *Handler {
	return &Handler{
		orderService: orderService,
	}
}

func (h Handler) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (model.CreatedOrder, error) {
	createdOrder, err := h.orderService.CreateOrder(ctx, req)
	if err != nil {
		h.log.Error("handler.CreateOrder", "err", err, "client_id", req.ClientID)
	}

	h.log.Info("handler.CreateOrder", "createdOrder", createdOrder)

	return createdOrder, nil
}
