package contracts

import (
	"time"
)

// FraudAlertType represents types of fraud alerts
type FraudAlertType string

const (
	AlertTypeDuplicateDocument  FraudAlertType = "duplicate_document"
	AlertTypeDuplicateImageHash FraudAlertType = "duplicate_image_hash"
	AlertTypeDuplicateFace      FraudAlertType = "duplicate_face"
	AlertTypeSpoofDetected      FraudAlertType = "spoof_detected"
	AlertTypeDocumentTampered   FraudAlertType = "document_tampered"
	AlertTypeSuspiciousActivity FraudAlertType = "suspicious_activity"
)

// AlertSeverity represents the severity of a fraud alert
type AlertSeverity string

const (
	SeverityLow      AlertSeverity = "low"
	SeverityMedium   AlertSeverity = "medium"
	SeverityHigh     AlertSeverity = "high"
	SeverityCritical AlertSeverity = "critical"
)

// AlertStatus represents the status of a fraud alert
type AlertStatus string

const (
	AlertStatusOpen      AlertStatus = "open"
	AlertStatusReviewed  AlertStatus = "reviewed"
	AlertStatusResolved  AlertStatus = "resolved"
	AlertStatusDismissed AlertStatus = "dismissed"
)

// FraudAlertResponse is the API response for a fraud alert
type FraudAlertResponse struct {
	ID                    string         `json:"id"`
	TenantID              string         `json:"tenantId"`
	VerificationID        string         `json:"verificationId"`
	ExternalID            string         `json:"externalId,omitempty"`
	AlertType             FraudAlertType `json:"alertType"`
	Severity              AlertSeverity  `json:"severity"`
	Description           string         `json:"description"`
	Details               map[string]any `json:"details,omitempty"`
	MatchedVerificationID *string        `json:"matchedVerificationId,omitempty"`
	MatchedExternalID     *string        `json:"matchedExternalId,omitempty"`
	Status                AlertStatus    `json:"status"`
	ResolvedBy            *string        `json:"resolvedBy,omitempty"`
	ResolvedAt            *time.Time     `json:"resolvedAt,omitempty"`
	ResolutionNote        *string        `json:"resolutionNote,omitempty"`
	CreatedAt             time.Time      `json:"createdAt"`
	UpdatedAt             time.Time      `json:"updatedAt"`
}

// ResolveFraudAlertRequest is the request to resolve a fraud alert
type ResolveFraudAlertRequest struct {
	Status AlertStatus `json:"status"`
	Notes  string      `json:"notes,omitempty"`
}

// ListFraudAlertsResponse is the response for listing fraud alerts
type ListFraudAlertsResponse struct {
	Alerts []FraudAlertResponse `json:"alerts"`
	Total  int                  `json:"total"`
}
