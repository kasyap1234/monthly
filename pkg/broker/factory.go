package broker

import (
	"fmt"
	"os"
	"strings"
)

const (
	BrokerDhan    = "dhan"
	BrokerZerodha = "zerodha"
)

func New(name string) (Broker, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case BrokerDhan:
		token := GenerateAccessToken()
		if token == "" {
			return nil, fmt.Errorf("dhan: failed to generate access token")
		}
		return NewDhanClient(token), nil
	case BrokerZerodha:
		apiKey := os.Getenv("ZERODHA_API_KEY")
		apiSecret := os.Getenv("ZERODHA_API_SECRET")
		if apiKey == "" || apiSecret == "" {
			return nil, fmt.Errorf("zerodha: ZERODHA_API_KEY and ZERODHA_API_SECRET must be set")
		}
		kc := NewZerodhaClient(apiKey, apiSecret)
		if kc == nil {
			return nil, fmt.Errorf("zerodha: failed to create client")
		}
		return &ZerodhaClient{kc: kc}, nil
	default:
		return nil, fmt.Errorf("unknown broker %q (use %q or %q)", name, BrokerDhan, BrokerZerodha)
	}
}
