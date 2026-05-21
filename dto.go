package ecocash

type chargeRequest struct {
	ClientCorrelator           string        `json:"clientCorrelator"`
	NotifyURL                  string        `json:"notifyUrl"`
	ReferenceCode              string        `json:"referenceCode"`
	TranType                   string        `json:"tranType"`
	EndUserID                  string        `json:"endUserId"`
	Remarks                    string        `json:"remarks"`
	TransactionOperationStatus string        `json:"transactionOperationStatus"`
	PaymentAmount              paymentAmount `json:"paymentAmount"`
	MerchantCode               string        `json:"merchantCode"`
	MerchantPin                string        `json:"merchantPin"`
	MerchantNumber             string        `json:"merchantNumber"`
	CurrencyCode               string        `json:"currencyCode"`
	CountryCode                string        `json:"countryCode"`
	TerminalID                 string        `json:"terminalID"`
	Location                   string        `json:"location"`
	SuperMerchantName          string        `json:"superMerchantName"`
	MerchantName               string        `json:"merchantName"`
	OriginalEcocashReference   string        `json:"originalEcocashReference,omitempty"`
}

// ChargeSubscriberRequest represents the simplified payment request.
type ChargeSubscriberRequest struct {
	ReferenceCode string // Your unique reference for this transaction
	PhoneNumber   string // Customer's phone number
	// AmountMinor is the amount in minor units, e.g. cents. Prefer this field
	// for production callers to avoid float rounding at application edges.
	AmountMinor int64
	Amount      float64 // Deprecated: use AmountMinor for new integrations.
	Currency    string  // "USD" or "ZWG"
	Description string  // Optional description
	// NotifyURL overrides ClientConfig.NotifyURL for this payment.
	NotifyURL string
	// WebhookURL is accepted as a caller-friendly alias for NotifyURL.
	WebhookURL string
	// WebhookUrl is kept for compatibility with earlier local consumers.
	WebhookUrl string
}

// SimpleRefund represents the simplified refund request.
type SimpleRefund struct {
	ReferenceCode string // Your unique reference for this refund
	PhoneNumber   string // Customer's phone number
	AmountMinor   int64
	Amount        float64 // Deprecated: use AmountMinor for new integrations.
	Currency      string  // "USD" or "ZWG"
	// OriginalEcocashReference is the EcoCash reference from the original
	// transaction. It is required for refunds.
	OriginalEcocashReference string
	Description              string // Optional description
}

// PaymentAmount is the amount payload returned by EcoCash and sent on charge
// and refund requests.
type PaymentAmount struct {
	ChargingInformation struct {
		Amount      float64 `json:"amount"`
		Currency    string  `json:"currency"`
		Description string  `json:"description"`
	} `json:"charginginformation"`
	ChargeMetaData struct {
		Channel              string `json:"channel"`
		PurchaseCategoryCode string `json:"purchaseCategoryCode"`
		OnBehalfOf           string `json:"onBeHalfOf"`
	} `json:"chargeMetaData"`
}

// paymentAmount preserves the old unexported name for internal code.
type paymentAmount = PaymentAmount

// TransactionResponse represents the API response for all operations.
type TransactionResponse struct {
	ClientCorrelator           string        `json:"clientCorrelator"`
	EndTime                    int64         `json:"endTime"`
	StartTime                  int64         `json:"startTime"`
	ServerReferenceCode        string        `json:"serverReferenceCode"`
	TransactionOperationStatus string        `json:"transactionOperationStatus"`
	ResponseCode               string        `json:"responseCode"`
	EcocashReference           string        `json:"ecocashReference"`
	PaymentAmount              PaymentAmount `json:"paymentAmount"`
}
