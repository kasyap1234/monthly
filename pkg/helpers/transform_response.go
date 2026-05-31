package helpers

import "monthly/pkg/models"

func ToOrderResponse(dto models.DhanOrderBookResponse) models.OrderBookResponse {
	return models.OrderBookResponse{
		OrderID:       dto.OrderID,
		OrderStatus:   dto.OrderStatus,
		TradingSymbol: dto.TradingSymbol,
		Quantity:      dto.Quantity,
		FilledQty:     dto.FilledQty,
		Price:         dto.Price,
	}
}
