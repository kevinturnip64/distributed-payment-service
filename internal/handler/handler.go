package handler

import "distributed-payment-service/internal/service"

type Handler struct {
	Service *service.PaymentService
}

func NewHandler(service *service.PaymentService) *Handler {
	return &Handler{
		Service: service,
	}
}
