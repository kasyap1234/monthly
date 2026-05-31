package models




type OrderPayload struct {
	TransactionType string  `json:"transactionType"`
	ExchangeSegment string  `json:"exchangeSegment"`
	ProductType     string  `json:"productType"`
	OrderType       string  `json:"orderType"`
	Validity        string  `json:"validity"`
	SecurityID      string  `json:"securityId"`
	Quantity        int     `json:"quantity"`
	Price           float64 `json:"price"`
	TriggerPrice    float64 `json:"triggerPrice" ,omitempty`
}



type OrderResponse struct {
	OrderID     string `json:"orderId"`
	OrderStatus string `json:"orderStatus"`
}


type DhanOrderBookResponse struct {
	DhanClientID        string  `json:"dhanClientId"`
	OrderID             string  `json:"orderId"`
	ExchangeOrderID     string  `json:"exchangeOrderId"`
	CorrelationID       string  `json:"correlationId"`
	OrderStatus         string  `json:"orderStatus"`
	TransactionType     string  `json:"transactionType"`
	ExchangeSegment     string  `json:"exchangeSegment"`
	ProductType         string  `json:"productType"`
	OrderType           string  `json:"orderType"`
	Validity            string  `json:"validity"`
	TradingSymbol       string  `json:"tradingSymbol"`
	SecurityID          string  `json:"securityId"`
	Quantity            int     `json:"quantity"`
	DisclosedQuantity   int     `json:"disclosedQuantity"`
	Price               float64 `json:"price"`
	TriggerPrice        float64 `json:"triggerPrice"`
	AfterMarketOrder    bool    `json:"afterMarketOrder"`
	BOProfitValue       float64 `json:"boProfitValue"`
	BOStopLossValue     float64 `json:"boStopLossValue"`
	LegName             string  `json:"legName"`
	CreateTime          string  `json:"createTime"`
	UpdateTime          string  `json:"updateTime"`
	ExchangeTime        string  `json:"exchangeTime"`
	DrvExpiryDate       string  `json:"drvExpiryDate"`
	DrvOptionType       string  `json:"drvOptionType"`
	DrvStrikePrice      float64 `json:"drvStrikePrice"`
	OMSErrorCode        string  `json:"omsErrorCode"`
	OMSErrorDescription string  `json:"omsErrorDescription"`
	AlgoID              string  `json:"algoId"`
	RemainingQuantity   int     `json:"remainingQuantity"`
	AverageTradedPrice  float64 `json:"averageTradedPrice"`
	FilledQty           int     `json:"filledQty"`
}

type OrderBookResponse struct {
	OrderID string `json:"orderId"`
	OrderStatus string `json:"orderStatus"`
	TradingSymbol string `json:"tradingSymbol"`
	Quantity int `json:"quantity"`
	FilledQty int `json:"FilledQty"`
	Price float64 `json:"price"`
}


