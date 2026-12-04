package main

import (
	"log"
	"net/http"

	"github.com/prajat/go-grpc/services/orders/service"
)

type httpServer struct {
	addr string
}

func NewHttpServer(addr string) *httpServer {
	return &httpServer{addr: addr}
}

func (s httpServer) Run() error {
	router := http.NewServeMux()

	orderService := service.NewOrderService()

	log.Println("Starting http server on", s.addr)

	return http.ListenAndServe(s.addr, router)
}
