package handler

import (
	"context"

	"github.com/prajat/go-grpc/services/common/genproto/orders"
	"github.com/prajat/go-grpc/services/orders/types"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OrdersGrpcHandler struct {
	ordersService types.OrderService // service injection
	orders.UnimplementedOrderServiceServer
}

func NewOrdersGrpcHandler() *OrdersGrpcHandler {
	return &OrdersGrpcHandler{}
}

func NewGrpcOrdersService() {
	gRPCHanlder := &OrdersGrpcHandler{}

	// register the orderServicesserver
}

func (h *OrdersGrpcHandler) CreateOrder(context.Context, *CreateOrderRequest) (*CreateOrderResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method CreateOrder not implemented")
}
