package broker

import (
	"fmt"

	"monthly/pkg/models"

	kiteconnect "github.com/zerodha/gokiteconnect/v4"
)

type ZerodhaClient struct {
	kc *kiteconnect.Client
}

func NewZerodhaClient(apiKey string, apiSecret string) *kiteconnect.Client {

	kc := kiteconnect.New(apiKey)
	fmt.Println(kc.GetLoginURL())
	requestToken := "request_token_obtained"
	data, err := kc.GenerateSession(requestToken, apiSecret)
	if err != nil {
		fmt.Println("Errror : %w", err)
		return nil
	}
	kc.SetAccessToken(data.AccessToken)
	return kc
}

func (zc *ZerodhaClient) GetUserMargins() (kiteconnect.AllMargins, error) {
	margins, err := zc.kc.GetUserMargins()

	if err != nil {
		fmt.Println("Error : %w", err)
		return kiteconnect.AllMargins{}, err
	}

	fmt.Println("Margins : %w", margins)
	return margins, nil
}

func (zc *ZerodhaClient) GetHoldings() (kiteconnect.Holdings, error) {
	holdings, err := zc.kc.GetHoldings()
	if err != nil {
		return kiteconnect.Holdings{}, err
	}
	fmt.Println("Holdings : %w", holdings)
	return holdings, nil
}

func (zc *ZerodhaClient) GetPositions() (kiteconnect.Positions, error) {
	positions, err := zc.kc.GetPositions()
	if err != nil {
		return kiteconnect.Positions{}, err
	}
	fmt.Println("Positions : %w", positions)
	return positions, nil
}

func (zc *ZerodhaClient) PlaceOrder(orderPayload models.OrderPayload) (models.OrderResponse, error) {
	_ = orderPayload
	return models.OrderResponse{}, fmt.Errorf("zerodha: PlaceOrder not implemented")
}
