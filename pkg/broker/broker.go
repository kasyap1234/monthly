package broker

import "monthly/pkg/models"

// broker agnostic interface for placing orders , checking balances , placing trades etc like zerodha, dhan , upstox etc .

type Broker interface {
	PlaceOrder(orderPayload models.OrderPayload) (models.OrderResponse, error)
}

type OrderStatus interface {
	GetOrderBook() (models.OrderBookResponse, error)
}
