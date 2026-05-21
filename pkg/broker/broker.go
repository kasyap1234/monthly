package broker

// broker agnostic interface for placing orders , checking balances , placing trades etc like zerodha, dhan , upstox etc . 

type Broker interface {
	PlaceOrder()error 
	CheckBalance()error 
	PlaceTrade()error 
}