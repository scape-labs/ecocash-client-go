package ecocash

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"resty.dev/v3"
)

// ClientAPI is the interface payment processors should depend on. The context
// aware methods support cancellation and request deadlines.
type ClientAPI interface {
	ChargeWithContext(context.Context, ChargeSubscriberRequest) (*TransactionResponse, error)
	RefundWithContext(context.Context, SimpleRefund) (*TransactionResponse, error)
	QueryTransactionWithContext(context.Context, string, string) (*TransactionResponse, error)
}

// Client represents an EcoCash API client.
type Client struct {
	client *resty.Client
	config ClientConfig
}

// NewClient creates a new EcoCash client with the provided configuration.
func NewClient(config ClientConfig) *Client {
	config = config.withDefaults()

	var client *resty.Client
	if config.HTTPClient != nil {
		client = resty.NewWithClient(config.HTTPClient)
	} else {
		client = resty.New()
	}
	client.SetBasicAuth(config.Username, config.Password)
	client.SetDisableWarn(config.DisableHttpWarnings)
	client.SetResponseBodyUnlimitedReads(true)
	if config.Timeout > 0 {
		client.SetTimeout(config.Timeout)
	}
	if config.RetryCount > 0 {
		client.SetRetryCount(config.RetryCount)
		if config.RetryWaitTime > 0 {
			client.SetRetryWaitTime(config.RetryWaitTime)
		}
		if config.RetryMaxWaitTime > 0 {
			client.SetRetryMaxWaitTime(config.RetryMaxWaitTime)
		}
	}

	return &Client{
		client: client,
		config: config,
	}
}

// Charge initiates a payment request with simplified parameters.
func (c *Client) Charge(request ChargeSubscriberRequest) (*TransactionResponse, error) {
	return c.ChargeWithContext(context.Background(), request)
}

// ChargeWithContext initiates a payment request with context cancellation.
func (c *Client) ChargeWithContext(ctx context.Context, request ChargeSubscriberRequest) (*TransactionResponse, error) {
	req, err := c.chargeRequest(request)
	if err != nil {
		return nil, err
	}

	var response TransactionResponse
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&response).
		SetDebug(c.config.TraceRequests).
		Post(c.urlFor(c.config.ChargePath))

	if err != nil {
		return nil, &APIError{Op: "charge", Kind: ErrorKindNetwork, Err: err}
	}

	if resp.IsError() {
		return nil, httpError("charge", resp)
	}

	if response.IsFailed() {
		return &response, providerError("charge", &response)
	}

	return &response, nil
}

func (c *Client) chargeRequest(request ChargeSubscriberRequest) (*chargeRequest, error) {
	if err := c.config.validate(); err != nil {
		return nil, err
	}
	if err := validateReference("ReferenceCode", request.ReferenceCode); err != nil {
		return nil, err
	}
	phone, err := normalizePhoneNumber(request.PhoneNumber)
	if err != nil {
		return nil, err
	}
	currency, err := normalizeCurrency(request.Currency)
	if err != nil {
		return nil, err
	}
	amount, err := resolveAmount(request.AmountMinor, request.Amount)
	if err != nil {
		return nil, err
	}
	notifyURL := request.notifyURL(c.config.NotifyURL)

	req := &chargeRequest{
		ClientCorrelator:           request.ReferenceCode,
		NotifyURL:                  notifyURL,
		ReferenceCode:              request.ReferenceCode,
		TranType:                   transactionType,
		EndUserID:                  phone,
		Remarks:                    request.Description,
		TransactionOperationStatus: chargedStatus,
		PaymentAmount:              createBasePaymentAmount(amount, currency, request.Description),
		MerchantCode:               c.config.MerchantCode,
		MerchantPin:                c.config.MerchantPin,
		MerchantNumber:             c.config.MerchantNumber,
		CurrencyCode:               currency,
		CountryCode:                c.config.CountryCode,
		TerminalID:                 c.config.TerminalID,
		Location:                   c.config.Location,
		SuperMerchantName:          c.config.SuperMerchantName,
		MerchantName:               c.config.MerchantName,
	}
	return req, nil
}

// createBasePaymentAmount creates a base payment amount structure.
func createBasePaymentAmount(amount float64, currency, description string) PaymentAmount {
	return PaymentAmount{
		ChargingInformation: struct {
			Amount      float64 `json:"amount"`
			Currency    string  `json:"currency"`
			Description string  `json:"description"`
		}{
			Amount:      amount,
			Currency:    currency,
			Description: description,
		},
		ChargeMetaData: struct {
			Channel              string `json:"channel"`
			PurchaseCategoryCode string `json:"purchaseCategoryCode"`
			OnBehalfOf           string `json:"onBeHalfOf"`
		}{
			Channel:              "WEB",
			PurchaseCategoryCode: "Online Payment",
			OnBehalfOf:           "Online Payment",
		},
	}
}

// Refund initiates a refund request with simplified parameters.
func (c *Client) Refund(refund SimpleRefund) (*TransactionResponse, error) {
	return c.RefundWithContext(context.Background(), refund)
}

// RefundWithContext initiates a refund request with context cancellation.
func (c *Client) RefundWithContext(ctx context.Context, refund SimpleRefund) (*TransactionResponse, error) {
	req, err := c.refundRequest(refund)
	if err != nil {
		return nil, err
	}

	var response TransactionResponse
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&response).
		SetDebug(c.config.TraceRequests).
		Post(c.urlFor(c.config.RefundPath))

	if err != nil {
		return nil, &APIError{Op: "refund", Kind: ErrorKindNetwork, Err: err}
	}

	if resp.IsError() {
		return nil, httpError("refund", resp)
	}

	if response.IsFailed() {
		return &response, providerError("refund", &response)
	}

	return &response, nil
}

func (c *Client) refundRequest(refund SimpleRefund) (*chargeRequest, error) {
	if err := c.config.validate(); err != nil {
		return nil, err
	}
	if err := validateReference("ReferenceCode", refund.ReferenceCode); err != nil {
		return nil, err
	}
	if err := validateOriginalReference(refund.OriginalEcocashReference); err != nil {
		return nil, err
	}
	phone, err := normalizePhoneNumber(refund.PhoneNumber)
	if err != nil {
		return nil, err
	}
	currency, err := normalizeCurrency(refund.Currency)
	if err != nil {
		return nil, err
	}
	amount, err := resolveAmount(refund.AmountMinor, refund.Amount)
	if err != nil {
		return nil, err
	}

	return &chargeRequest{
		ClientCorrelator:         refund.ReferenceCode,
		ReferenceCode:            refund.ReferenceCode,
		EndUserID:                phone,
		TranType:                 "REF",
		Remarks:                  refund.Description,
		PaymentAmount:            createBasePaymentAmount(amount, currency, refund.Description),
		MerchantCode:             c.config.MerchantCode,
		MerchantPin:              c.config.MerchantPin,
		MerchantNumber:           c.config.MerchantNumber,
		CurrencyCode:             currency,
		CountryCode:              c.config.CountryCode,
		TerminalID:               c.config.TerminalID,
		Location:                 c.config.Location,
		SuperMerchantName:        c.config.SuperMerchantName,
		MerchantName:             c.config.MerchantName,
		OriginalEcocashReference: refund.OriginalEcocashReference,
	}, nil
}

// QueryTransaction queries the status of a transaction.
func (c *Client) QueryTransaction(phoneNumber, referenceCode string) (*TransactionResponse, error) {
	return c.QueryTransactionWithContext(context.Background(), phoneNumber, referenceCode)
}

// QueryTransactionWithContext queries the status of a transaction with context
// cancellation.
func (c *Client) QueryTransactionWithContext(ctx context.Context, phoneNumber, referenceCode string) (*TransactionResponse, error) {
	if err := c.config.validate(); err != nil {
		return nil, err
	}
	if err := validateReference("ReferenceCode", referenceCode); err != nil {
		return nil, err
	}
	phone, err := normalizePhoneNumber(phoneNumber)
	if err != nil {
		return nil, err
	}

	var response TransactionResponse
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&response).
		SetDebug(c.config.TraceRequests).
		Get(c.queryURL(phone, referenceCode))

	if err != nil {
		return nil, &APIError{Op: "query_transaction", Kind: ErrorKindNetwork, Err: err}
	}

	if resp.IsError() {
		return nil, httpError("query_transaction", resp)
	}

	if response.IsFailed() {
		return &response, providerError("query_transaction", &response)
	}

	return &response, nil
}

func (c *Client) urlFor(path string) string {
	if path == "" {
		return c.config.BaseURL
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return path
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return c.config.BaseURL + path
}

func (c *Client) queryURL(phoneNumber, referenceCode string) string {
	path := c.config.QueryTransactionPath
	path = strings.ReplaceAll(path, "{phone}", url.PathEscape(phoneNumber))
	path = strings.ReplaceAll(path, "{reference}", url.PathEscape(referenceCode))
	return c.urlFor(path)
}

func (r ChargeSubscriberRequest) notifyURL(fallback string) string {
	switch {
	case r.NotifyURL != "":
		return r.NotifyURL
	case r.WebhookURL != "":
		return r.WebhookURL
	case r.WebhookUrl != "":
		return r.WebhookUrl
	default:
		return fallback
	}
}

func httpError(op string, resp *resty.Response) error {
	return &APIError{
		Op:         op,
		Kind:       ErrorKindHTTP,
		StatusCode: resp.StatusCode(),
		Message:    fmt.Sprintf("ecocash request failed with status code %d", resp.StatusCode()),
		Body:       append([]byte(nil), resp.Bytes()...),
	}
}

func providerError(op string, response *TransactionResponse) error {
	return &APIError{
		Op:           op,
		Kind:         ErrorKindProvider,
		ResponseCode: response.ResponseCode,
		Message:      formatProviderMessage(response),
	}
}
