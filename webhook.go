package contracts

import (
	"time"
)

// WebhookEventType represents the type of webhook event
type WebhookEventType string

const (
	EventVerificationCreated   WebhookEventType = "verification.created"
	EventVerificationCompleted WebhookEventType = "verification.completed"
	EventVerificationVerified  WebhookEventType = "verification.verified"
	EventVerificationRejected  WebhookEventType = "verification.rejected"
	EventVerificationExpired   WebhookEventType = "verification.expired"
	EventDocumentUploaded      WebhookEventType = "document.uploaded"
	EventDocumentVerified      WebhookEventType = "document.verified"
	EventLivenessCompleted     WebhookEventType = "liveness.completed"
	EventFraudAlertCreated     WebhookEventType = "fraud_alert.created"
)

// WebhookDeliveryStatus represents the delivery status
type WebhookDeliveryStatus string

const (
	DeliveryPending   WebhookDeliveryStatus = "pending"
	DeliveryAttempted WebhookDeliveryStatus = "attempted"
	DeliverySuccess   WebhookDeliveryStatus = "success"
	DeliveryFailed    WebhookDeliveryStatus = "failed"
)

// WebhookPayload is the payload sent to webhook endpoints
type WebhookPayload struct {
	ID           string         `json:"id"`
	EventType    string         `json:"eventType"`
	ResourceType string         `json:"resourceType"`
	ResourceID   string         `json:"resourceId"`
	TenantID     string         `json:"tenantId"`
	Timestamp    time.Time      `json:"timestamp"`
	Data         map[string]any `json:"data"`
}

// WebhookEventResponse is the API response for a webhook event
type WebhookEventResponse struct {
	ID            string                `json:"id"`
	TenantID      string                `json:"tenantId"`
	EventType     WebhookEventType      `json:"eventType"`
	ResourceType  string                `json:"resourceType"`
	ResourceID    string                `json:"resourceId"`
	Status        WebhookDeliveryStatus `json:"status"`
	AttemptCount  int                   `json:"attemptCount"`
	LastAttemptAt *time.Time            `json:"lastAttemptAt,omitempty"`
	DeliveredAt   *time.Time            `json:"deliveredAt,omitempty"`
	LastError     *string               `json:"lastError,omitempty"`
	CreatedAt     time.Time             `json:"createdAt"`
}

// WebhookDeliveryAttemptResponse is the API response for a delivery attempt
type WebhookDeliveryAttemptResponse struct {
	ID            string     `json:"id"`
	EventID       string     `json:"eventId"`
	AttemptNumber int        `json:"attemptNumber"`
	ResponseCode  *int       `json:"responseCode,omitempty"`
	Error         *string    `json:"error,omitempty"`
	DurationMs    int        `json:"durationMs"`
	CreatedAt     time.Time  `json:"createdAt"`
}

// VerificationWebhookData is the data payload for verification webhooks
type VerificationWebhookData struct {
	ID             string                `json:"id"`
	ExternalID     string                `json:"externalId"`
	Status         VerificationStatus    `json:"status"`
	Decision       *VerificationDecision `json:"decision,omitempty"`
	DecisionReason *string               `json:"decisionReason,omitempty"`
	Tier           VerificationTier      `json:"tier"`
	Scores         *VerificationScores   `json:"scores,omitempty"`
	DocumentType   *DocumentType         `json:"documentType,omitempty"`
	VerifiedAt     *time.Time            `json:"verifiedAt,omitempty"`
	Metadata       map[string]any        `json:"metadata,omitempty"`
}

// FraudAlertWebhookData is the data payload for fraud alert webhooks
type FraudAlertWebhookData struct {
	ID             string         `json:"id"`
	VerificationID string         `json:"verificationId"`
	AlertType      string         `json:"alertType"`
	Severity       string         `json:"severity"`
	Description    string         `json:"description"`
	Details        map[string]any `json:"details,omitempty"`
}
