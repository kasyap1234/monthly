package broker

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"monthly/pkg/helpers"
	"monthly/pkg/models"
	"net/http"
	"os"
	"time"

	"github.com/pquerna/otp/totp"
)

type DhanClient struct {
	AccessToken string
	BaseURL     string
}

func NewDhanClient(accessToken string) *DhanClient {
	return &DhanClient{
		AccessToken: accessToken,
	}
}

func generateLive2FACode() string {

	totpSecret := os.Getenv("DHAN_TOTP_SECRET")
	live2FACode, err := totp.GenerateCode(totpSecret, time.Now())
	if err != nil {
		fmt.Println("Error : %w", err)
		return ""
	}
	return live2FACode
}

func GenerateAccessToken() string {
	clientID := os.Getenv("DHAN_CLIENT_ID")
	pin := os.Getenv("DHAN_LOGIN_PIN")
	totpCode := generateLive2FACode()

	authURL := fmt.Sprintf("https://auth.dhan.co/app/generateAccessToken?dhanClientId=%s&pin=%s&totp=%s", clientID, pin, totpCode)
	client := &http.Client{}
	req, err := http.NewRequest("POST", authURL, nil)
	if err != nil {
		fmt.Println("Error : %w", err)
		return ""
	}
	req.Header.Add("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error : %w", err)
		return ""
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error : %w", err)
		return ""
	}

	var response map[string]any
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error : %w", err)
	}
	return response["accessToken"].(string)

}

func (c *DhanClient) PlaceOrder(orderPaylod models.OrderPayload) (models.OrderResponse, error) {
	orderUrl := "https://api.dhan.co/v2/orders"
	client := &http.Client{}
	payload, err := json.Marshal(orderPaylod)
	if err != nil {
		fmt.Println("Error : %w", err)
		return models.OrderResponse{}, err
	}
	req, err := http.NewRequest("POST", orderUrl, bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println("Error : %w", err)
		return models.OrderResponse{}, err
	}
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", "Bearer "+c.AccessToken)
	req.Header.Add("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("Error : %w", err)
		return models.OrderResponse{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println("Error : %w", err)
		return models.OrderResponse{}, err
	}
	var response models.OrderResponse
	err = json.Unmarshal(body, &response)
	if err != nil {
		fmt.Println("Error : %w", err)
		return models.OrderResponse{}, err
	}
	return response, nil
}

func (c *DhanClient) GetOrderBook() (models.OrderBookResponse, error) {
	url := c.BaseURL + "/orders"
	client := http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return models.OrderBookResponse{}, err
	}
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Authorization", "Bearer "+c.AccessToken)
	res, err := client.Do(req)
	if err != nil {
		return models.OrderBookResponse{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return models.OrderBookResponse{}, err
	}
	var response models.DhanOrderBookResponse
	err = json.Unmarshal(body, &response)
	orderResponse := helpers.ToOrderResponse(response)
	if err != nil {
		return models.OrderBookResponse{}, err
	}
	return orderResponse, nil

}
