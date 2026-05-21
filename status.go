package ecocash

import "strings"

// OperationStatus is the client-level status classification for an EcoCash
// transaction operation.
type OperationStatus string

const (
	StatusSuccess OperationStatus = "success"
	StatusPending OperationStatus = "pending"
	StatusFailed  OperationStatus = "failed"
	StatusUnknown OperationStatus = "unknown"
)

// OperationStatus classifies the EcoCash response into success, pending,
// failed, or unknown.
func (r TransactionResponse) OperationStatus() OperationStatus {
	status := strings.ToUpper(strings.TrimSpace(r.TransactionOperationStatus))
	switch status {
	case "CHARGED", "COMPLETED", "SUCCESS", "SUCCEEDED":
		return StatusSuccess
	case "PENDING", "PENDING SUBSCRIBER VALIDATION", "PENDING_SUBSCRIBER_VALIDATION":
		return StatusPending
	case "FAILED", "DECLINED", "REVERSED", "TRANSACTION REVERSED":
		return StatusFailed
	}
	if r.ResponseCode == "000" {
		return StatusSuccess
	}
	if r.ResponseCode == "001" {
		return StatusPending
	}
	if strings.TrimSpace(r.ResponseCode) != "" {
		return StatusFailed
	}
	return StatusUnknown
}

// IsSuccess reports whether EcoCash accepted and completed the operation.
func (r TransactionResponse) IsSuccess() bool {
	return r.OperationStatus() == StatusSuccess
}

// IsPending reports whether EcoCash accepted the request but still needs
// subscriber validation or later status enquiry.
func (r TransactionResponse) IsPending() bool {
	return r.OperationStatus() == StatusPending
}

// IsFailed reports whether EcoCash rejected or failed the operation.
func (r TransactionResponse) IsFailed() bool {
	return r.OperationStatus() == StatusFailed
}
