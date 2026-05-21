package ecocash

import (
	"fmt"
	"strings"
	"unicode"
)

func normalizePhoneNumber(phone string) (string, error) {
	var b strings.Builder
	for _, r := range strings.TrimSpace(phone) {
		switch {
		case unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '+' || r == ' ' || r == '-' || r == '(' || r == ')':
			continue
		default:
			return "", &ValidationError{Field: "PhoneNumber", Message: "must contain digits only"}
		}
	}
	normalized := b.String()
	if strings.HasPrefix(normalized, "0") && len(normalized) == 10 {
		normalized = "263" + normalized[1:]
	}
	if !strings.HasPrefix(normalized, "263") || len(normalized) != 12 {
		return "", &ValidationError{Field: "PhoneNumber", Message: "must be a Zimbabwe EcoCash number in 263xxxxxxxxx format"}
	}
	return normalized, nil
}

func normalizeCurrency(currency string) (string, error) {
	currency = strings.ToUpper(strings.TrimSpace(currency))
	switch currency {
	case "USD", "ZWG":
		return currency, nil
	default:
		return "", &ValidationError{Field: "Currency", Message: "must be USD or ZWG"}
	}
}

func resolveAmount(amountMinor int64, amount float64) (float64, error) {
	if amountMinor > 0 {
		return float64(amountMinor) / 100, nil
	}
	if amount > 0 {
		return amount, nil
	}
	return 0, &ValidationError{Field: "Amount", Message: "must be greater than zero"}
}

func validateReference(field, value string) error {
	if strings.TrimSpace(value) == "" {
		return &ValidationError{Field: field, Message: "is required"}
	}
	return nil
}

func validateContextOp(op string, err error) error {
	if err == nil {
		return nil
	}
	return &APIError{Op: op, Kind: ErrorKindNetwork, Err: err}
}

func missingField(field string) error {
	return &ValidationError{Field: field, Message: "is required"}
}

func validateOriginalReference(value string) error {
	if strings.TrimSpace(value) == "" {
		return missingField("OriginalEcocashReference")
	}
	return nil
}

func formatProviderMessage(resp *TransactionResponse) string {
	if resp == nil {
		return "provider returned failure"
	}
	status := strings.TrimSpace(resp.TransactionOperationStatus)
	if status == "" {
		status = string(resp.OperationStatus())
	}
	if resp.ResponseCode == "" {
		return fmt.Sprintf("provider status %s", status)
	}
	return fmt.Sprintf("provider status %s", status)
}
