package ecocash

import (
	"net/http"
	"strings"
	"time"
)

const (
	defaultCountryCode          = "ZW"
	defaultChargePath           = "/payment/v1/transactions/amount"
	defaultRefundPath           = "/payment/v1/transactions/refund"
	defaultQueryTransactionPath = "/payment/v1/{phone}/transactions/amount/{reference}"
)

// ClientConfig holds the configuration for the EcoCash client.
type ClientConfig struct {
	BaseURL             string
	Username            string
	Password            string
	MerchantCode        string
	MerchantPin         string
	MerchantNumber      string
	MerchantName        string
	SuperMerchantName   string
	TerminalID          string
	Location            string
	CountryCode         string // Usually "ZW"
	NotifyURL           string
	TraceRequests       bool
	DisableHttpWarnings bool

	// Optional HTTP controls. HTTPClient is useful for tests and for callers
	// that need custom transports, proxies, or TLS settings.
	HTTPClient       *http.Client
	Timeout          time.Duration
	RetryCount       int
	RetryWaitTime    time.Duration
	RetryMaxWaitTime time.Duration

	// Optional API path overrides for sandbox/preprod deployments.
	ChargePath           string
	RefundPath           string
	QueryTransactionPath string
}

func (c ClientConfig) withDefaults() ClientConfig {
	if c.CountryCode == "" {
		c.CountryCode = defaultCountryCode
	}
	if c.ChargePath == "" {
		c.ChargePath = defaultChargePath
	}
	if c.RefundPath == "" {
		c.RefundPath = defaultRefundPath
	}
	if c.QueryTransactionPath == "" {
		c.QueryTransactionPath = defaultQueryTransactionPath
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	return c
}

func (c ClientConfig) validate() error {
	required := map[string]string{
		"BaseURL":           c.BaseURL,
		"Username":          c.Username,
		"Password":          c.Password,
		"MerchantCode":      c.MerchantCode,
		"MerchantPin":       c.MerchantPin,
		"MerchantNumber":    c.MerchantNumber,
		"MerchantName":      c.MerchantName,
		"SuperMerchantName": c.SuperMerchantName,
		"TerminalID":        c.TerminalID,
		"Location":          c.Location,
		"CountryCode":       c.CountryCode,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return &ValidationError{Field: field, Message: "is required"}
		}
	}
	return nil
}
