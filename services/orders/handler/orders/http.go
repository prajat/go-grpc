package handler

import (
	"net/http"

	"github.com/prajat/go-grpc/services/common/genproto/orders"
	"github.com/prajat/go-grpc/services/common/util"
	"github.com/prajat/go-grpc/services/orders/types"
)

type OrdersHttpHandler struct {
	ordersService types.OrderService
}

func NewHttpOrdersHandler(orderService types.OrderService) *OrdersHttpHandler {
	return &OrdersHttpHandler{
		ordersService: orderService,
	}
}

func (h *OrdersHttpHandler) RegisterRouter(router *http.ServeMux) {
	router.HandleFunc("POST /orders", h.CreateOrder)
}

func (h *OrdersHttpHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var req orders.CreateOrderRequest
	if err := util.ParseJSON(r, &req); err != nil {
		util.WriteError(w, http.StatusBadRequest, err)
		return
	}

	order := &orders.Order{
		OrderID:    42,
		CustomerID: req.GetCustomerID(),
		ProductID:  req.GetProductID(),
		Quantity:   req.GetQuantity(),
	}

	if err := h.ordersService.CreateOrder(r.Context(), order); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	res := &orders.CreateOrderResponse{Status: "success"}
	if err := util.WriteJSON(w, http.StatusOK, res); err != nil {
		util.WriteError(w, http.StatusInternalServerError, err)
		return
	}
}
