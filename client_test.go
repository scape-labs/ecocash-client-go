package ecocash

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testConfig(baseURL string) ClientConfig {
	return ClientConfig{
		BaseURL:             baseURL,
		Username:            "test-user",
		Password:            "test-pass",
		MerchantCode:        "TEST123",
		MerchantPin:         "1234",
		MerchantNumber:      "263123456789",
		MerchantName:        "Test Business",
		SuperMerchantName:   "Test Super Merchant",
		TerminalID:          "TERM001",
		Location:            "Harare",
		CountryCode:         "ZW",
		NotifyURL:           "https://example.com/webhook",
		TraceRequests:       false,
		DisableHttpWarnings: true,
	}
}

func TestNewClient(t *testing.T) {
	config := testConfig("https://api.ecocash.co.zw")

	client := NewClient(config)

	if client == nil {
		t.Fatal("NewClient returned nil")
	}

	if client.config.Username != config.Username {
		t.Errorf("Expected username %s, got %s", config.Username, client.config.Username)
	}

	if client.config.MerchantCode != config.MerchantCode {
		t.Errorf("Expected merchant code %s, got %s", config.MerchantCode, client.config.MerchantCode)
	}
}

func TestChargeWithContextSendsChargeRequest(t *testing.T) {
	var got chargeRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/payment/v1/transactions/amount" {
			t.Errorf("path = %s", r.URL.Path)
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "test-user" || pass != "test-pass" {
			t.Errorf("basic auth = %q/%q ok=%v", user, pass, ok)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{
			"clientCorrelator":"REF-123",
			"transactionOperationStatus":"CHARGED",
			"responseCode":"000",
			"serverReferenceCode":"SRV-123",
			"ecocashReference":"ECO-123"
		}`))
	}))
	defer server.Close()

	client := NewClient(testConfig(server.URL))
	resp, err := client.ChargeWithContext(context.Background(), ChargeSubscriberRequest{
		ReferenceCode: "REF-123",
		PhoneNumber:   "+263 77 123 4567",
		AmountMinor:   1050,
		Currency:      "usd",
		Description:   "Product purchase",
		NotifyURL:     "https://merchant.example/webhook",
	})
	if err != nil {
		t.Fatalf("ChargeWithContext: %v", err)
	}
	if !resp.IsSuccess() {
		t.Fatalf("response status = %s, want success", resp.OperationStatus())
	}
	if got.EndUserID != "263771234567" {
		t.Errorf("EndUserID = %q", got.EndUserID)
	}
	if got.NotifyURL != "https://merchant.example/webhook" {
		t.Errorf("NotifyURL = %q", got.NotifyURL)
	}
	if got.CurrencyCode != "USD" || got.PaymentAmount.ChargingInformation.Currency != "USD" {
		t.Errorf("currency not normalized: request=%q payment=%q", got.CurrencyCode, got.PaymentAmount.ChargingInformation.Currency)
	}
	if got.PaymentAmount.ChargingInformation.Amount != 10.50 {
		t.Errorf("amount = %v", got.PaymentAmount.ChargingInformation.Amount)
	}
}

func TestChargeReturnsProviderErrorForFailedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{
			"transactionOperationStatus":"FAILED",
			"responseCode":"E505",
			"serverReferenceCode":"SRV-FAIL"
		}`))
	}))
	defer server.Close()

	client := NewClient(testConfig(server.URL))
	resp, err := client.ChargeWithContext(context.Background(), ChargeSubscriberRequest{
		ReferenceCode: "REF-FAIL",
		PhoneNumber:   "0771234567",
		AmountMinor:   100,
		Currency:      "USD",
	})
	if resp == nil {
		t.Fatal("response is nil")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	if apiErr.Kind != ErrorKindProvider {
		t.Errorf("Kind = %q", apiErr.Kind)
	}
	if apiErr.ResponseCode != "E505" {
		t.Errorf("ResponseCode = %q", apiErr.ResponseCode)
	}
}

func TestChargeReturnsHTTPErrorWithBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewClient(testConfig(server.URL))
	_, err := client.ChargeWithContext(context.Background(), ChargeSubscriberRequest{
		ReferenceCode: "REF-HTTP",
		PhoneNumber:   "263771234567",
		AmountMinor:   100,
		Currency:      "USD",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	if apiErr.Kind != ErrorKindHTTP || apiErr.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("apiErr = %+v", apiErr)
	}
	if len(apiErr.Body) == 0 {
		t.Fatal("expected captured error body")
	}
}

func TestRefundSendsOriginalEcocashReference(t *testing.T) {
	var got chargeRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/payment/v1/transactions/refund" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"transactionOperationStatus":"COMPLETED","responseCode":"000"}`))
	}))
	defer server.Close()

	client := NewClient(testConfig(server.URL))
	_, err := client.RefundWithContext(context.Background(), SimpleRefund{
		ReferenceCode:            "REFUND-123",
		PhoneNumber:              "0771234567",
		AmountMinor:              1505,
		Currency:                 "ZWG",
		OriginalEcocashReference: "ECO-ORIGINAL",
		Description:              "Customer refund",
	})
	if err != nil {
		t.Fatalf("RefundWithContext: %v", err)
	}
	if got.OriginalEcocashReference != "ECO-ORIGINAL" {
		t.Errorf("OriginalEcocashReference = %q", got.OriginalEcocashReference)
	}
	if got.PaymentAmount.ChargingInformation.Amount != 15.05 {
		t.Errorf("amount = %v", got.PaymentAmount.ChargingInformation.Amount)
	}
}

func TestQueryTransactionBuildsPathAndSupportsPending(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{
			"transactionOperationStatus":"PENDING SUBSCRIBER VALIDATION",
			"responseCode":"001"
		}`))
	}))
	defer server.Close()

	client := NewClient(testConfig(server.URL))
	resp, err := client.QueryTransactionWithContext(context.Background(), "0771234567", "REF-QUERY")
	if err != nil {
		t.Fatalf("QueryTransactionWithContext: %v", err)
	}
	if gotPath != "/payment/v1/263771234567/transactions/amount/REF-QUERY" {
		t.Errorf("path = %q", gotPath)
	}
	if !resp.IsPending() {
		t.Errorf("status = %s, want pending", resp.OperationStatus())
	}
}

func TestContextCancellationIsReturnedAsNetworkError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"transactionOperationStatus":"CHARGED","responseCode":"000"}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewClient(testConfig(server.URL))
	_, err := client.ChargeWithContext(ctx, ChargeSubscriberRequest{
		ReferenceCode: "REF-CANCEL",
		PhoneNumber:   "0771234567",
		AmountMinor:   100,
		Currency:      "USD",
	})

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T %v, want *APIError", err, err)
	}
	if apiErr.Kind != ErrorKindNetwork {
		t.Errorf("Kind = %q", apiErr.Kind)
	}
	if !errors.Is(apiErr.Err, context.Canceled) {
		t.Errorf("wrapped err = %v, want context.Canceled", apiErr.Err)
	}
}

func TestValidationPreventsBadChargeRequest(t *testing.T) {
	client := NewClient(testConfig("https://api.ecocash.co.zw"))
	_, err := client.ChargeWithContext(context.Background(), ChargeSubscriberRequest{
		ReferenceCode: "REF-BAD",
		PhoneNumber:   "not-a-phone",
		AmountMinor:   100,
		Currency:      "USD",
	})

	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("err = %T %v, want *ValidationError", err, err)
	}
	if validationErr.Field != "PhoneNumber" {
		t.Errorf("Field = %q", validationErr.Field)
	}
}

func TestCreateBasePaymentAmount(t *testing.T) {
	amount := 25.50
	currency := "USD"
	description := "Test payment"

	payment := createBasePaymentAmount(amount, currency, description)

	if payment.ChargingInformation.Amount != amount {
		t.Errorf("Expected amount %f, got %f", amount, payment.ChargingInformation.Amount)
	}

	if payment.ChargingInformation.Currency != currency {
		t.Errorf("Expected currency %s, got %s", currency, payment.ChargingInformation.Currency)
	}

	if payment.ChargingInformation.Description != description {
		t.Errorf("Expected description %s, got %s", description, payment.ChargingInformation.Description)
	}

	if payment.ChargeMetaData.Channel != "WEB" {
		t.Errorf("Expected channel WEB, got %s", payment.ChargeMetaData.Channel)
	}

	if payment.ChargeMetaData.PurchaseCategoryCode != "Online Payment" {
		t.Errorf("Expected purchase category code 'Online Payment', got %s", payment.ChargeMetaData.PurchaseCategoryCode)
	}

	if payment.ChargeMetaData.OnBehalfOf != "Online Payment" {
		t.Errorf("Expected on behalf of 'Online Payment', got %s", payment.ChargeMetaData.OnBehalfOf)
	}
}
