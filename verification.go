// Package contracts provides shared types for Kora IDV services.
package contracts

import (
	"time"
)

// VerificationStatus represents the verification status
type VerificationStatus string

const (
	StatusPending      VerificationStatus = "pending"
	StatusProcessing   VerificationStatus = "processing"
	StatusVerified     VerificationStatus = "verified"
	StatusRejected     VerificationStatus = "rejected"
	StatusFailed       VerificationStatus = "failed"
	StatusManualReview VerificationStatus = "manual_review"
	StatusExpired      VerificationStatus = "expired"
)

// VerificationDecision represents the verification decision type
type VerificationDecision string

const (
	DecisionAutoApprove  VerificationDecision = "auto_approve"
	DecisionManualReview VerificationDecision = "manual_review"
	DecisionAutoReject   VerificationDecision = "auto_reject"
)

// VerificationTier represents verification tier levels
type VerificationTier string

const (
	TierNone         VerificationTier = "none"
	TierBasic        VerificationTier = "basic"
	TierStandard     VerificationTier = "standard"
	TierProfessional VerificationTier = "professional"
	TierEnterprise   VerificationTier = "enterprise"
)

// DocumentType represents the type of identity document.
//
// DocumentType constants — convenience subset.
// The full list of 270+ supported document types is available via
// Client.GetDocumentTypes(). New types are added on the backend
// without requiring SDK updates.
type DocumentType string

const (
	// US Documents
	DocTypeUSPassport      DocumentType = "us_passport"
	DocTypeUSStateID       DocumentType = "us_state_id"
	DocTypeUSDriverLicense DocumentType = "us_drivers_license"
	DocTypeUSPassportCard  DocumentType = "us_passport_card"
	DocTypeUSMilitaryID    DocumentType = "us_military_id"
	DocTypeUSGreenCard     DocumentType = "us_green_card"

	// International
	DocTypeInternationalPassport DocumentType = "international_passport"

	// Ghana
	DocTypeGhanaCard DocumentType = "ghana_card"

	// Nigeria
	DocTypeNGNIN           DocumentType = "ng_nin"
	DocTypeNGDriverLicense DocumentType = "ng_drivers_license"
	DocTypeNGPassport      DocumentType = "ng_passport"

	// Kenya
	DocTypeKEID            DocumentType = "ke_id"
	DocTypeKEDriverLicense DocumentType = "ke_drivers_license"
	DocTypeKEPassport      DocumentType = "ke_passport"

	// Canada
	DocTypeCADriverLicense DocumentType = "ca_drivers_license"
	DocTypeCAPRCard        DocumentType = "ca_pr_card"
	DocTypeCANationalID    DocumentType = "ca_national_id"

	// UK
	DocTypeUKBRP DocumentType = "uk_brp"

	// EU/EEA Residence Permits
	DocTypeDERP DocumentType = "de_rp"
	DocTypeFRRP DocumentType = "fr_rp"
	DocTypeITRP DocumentType = "it_rp"
	DocTypeESRP DocumentType = "es_rp"
	DocTypeIERP DocumentType = "ie_rp"
	DocTypePTRP DocumentType = "pt_rp"
	DocTypeSERP DocumentType = "se_rp"
	DocTypeDKRP DocumentType = "dk_rp"
	DocTypeNORP DocumentType = "no_rp"
	DocTypeFIRP DocumentType = "fi_rp"
	DocTypePLRP DocumentType = "pl_rp"
)

// VerificationResponse is the API response for a verification
type VerificationResponse struct {
	ID               string                `json:"id"`
	TenantID         string                `json:"tenantId"`
	ExternalID       string                `json:"externalId"`
	Status           VerificationStatus    `json:"status"`
	Decision         *VerificationDecision `json:"decision,omitempty"`
	DecisionReason   *string               `json:"decisionReason,omitempty"`
	Tier             VerificationTier      `json:"tier"`
	DocumentID       *string               `json:"documentId,omitempty"`
	Scores           *VerificationScores   `json:"scores,omitempty"`
	RejectionReason  *string               `json:"rejectionReason,omitempty"`
	AttemptCount     int                   `json:"attemptCount"`
	SubmittedAt      *time.Time            `json:"submittedAt,omitempty"`
	VerifiedAt       *time.Time            `json:"verifiedAt,omitempty"`
	ExpiresAt        *time.Time            `json:"expiresAt,omitempty"`
	Metadata         map[string]any        `json:"metadata,omitempty"`
	CreatedAt        time.Time             `json:"createdAt"`
	UpdatedAt        time.Time             `json:"updatedAt"`
}

// VerificationScores contains verification score details
type VerificationScores struct {
	DocumentQuality     float64          `json:"documentQuality"`
	DocumentAuth        float64          `json:"documentAuth"`
	FaceMatch           float64          `json:"faceMatch"`
	FaceEmbeddingSim    float64          `json:"faceEmbeddingSimilarity"`
	FaceMatchConfidence float64          `json:"faceMatchConfidence,omitempty"`
	Liveness            float64          `json:"liveness"`
	AntiSpoofScores     *AntiSpoofScores `json:"antiSpoofScores,omitempty"`
	DocAuthScores       *DocAuthScores   `json:"docAuthScores,omitempty"`
	DataConsistency     float64          `json:"dataConsistency"`
	MRZValidity         *float64         `json:"mrzValidity,omitempty"`
	Overall             float64          `json:"overall"`
}

// AntiSpoofScores contains anti-spoofing analysis scores
type AntiSpoofScores struct {
	TextureScore    float64 `json:"textureScore"`
	FrequencyScore  float64 `json:"frequencyScore"`
	ChallengeScore  float64 `json:"challengeScore"`
	TemporalScore   float64 `json:"temporalScore"`
	QualityScore    float64 `json:"qualityScore"`
	SpoofDetected   bool    `json:"spoofDetected"`
	SpoofType       string  `json:"spoofType,omitempty"`
	SpoofConfidence float64 `json:"spoofConfidence,omitempty"`
}

// DocAuthScores contains document authenticity scores
type DocAuthScores struct {
	TemplateScore    float64  `json:"templateScore"`
	FontScore        float64  `json:"fontScore"`
	PhotoIntegrity   float64  `json:"photoIntegrity"`
	CompressionScore float64  `json:"compressionScore"`
	EdgeScore        float64  `json:"edgeScore"`
	TamperDetected   bool     `json:"tamperDetected"`
	TamperType       string   `json:"tamperType,omitempty"`
	TamperConfidence float64  `json:"tamperConfidence,omitempty"`
	TamperedRegions  []Region `json:"tamperedRegions,omitempty"`
}

// Region represents a flagged region in an image
type Region struct {
	X      int     `json:"x"`
	Y      int     `json:"y"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	Type   string  `json:"type"`
	Score  float64 `json:"score,omitempty"`
}

// CreateVerificationRequest is the request to create a verification
type CreateVerificationRequest struct {
	ExternalID        string           `json:"externalId"`
	Tier              VerificationTier `json:"tier,omitempty"`
	CallbackURL       string           `json:"callbackUrl,omitempty"`
	DocumentType      DocumentType     `json:"documentType,omitempty"`
	ExpectedFirstName string           `json:"expectedFirstName,omitempty"`
	ExpectedLastName  string           `json:"expectedLastName,omitempty"`
	Metadata          map[string]any   `json:"metadata,omitempty"`
}

// UploadDocumentRequest is the request to upload a document
type UploadDocumentRequest struct {
	DocumentType DocumentType `json:"documentType"`
	ImageBase64  string       `json:"imageBase64"`
}

// UploadSelfieRequest is the request to upload a selfie
type UploadSelfieRequest struct {
	ImageBase64 string `json:"imageBase64"`
}

// DocumentResponse is the API response for document data
type DocumentResponse struct {
	ID               string         `json:"id"`
	VerificationID   string         `json:"verificationId"`
	DocumentType     DocumentType   `json:"documentType"`
	DocumentNumber   *string        `json:"documentNumber,omitempty"`
	IssuingCountry   string         `json:"issuingCountry"`
	IssuingState     *string        `json:"issuingState,omitempty"`
	FirstName        *string        `json:"firstName,omitempty"`
	MiddleName       *string        `json:"middleName,omitempty"`
	LastName         *string        `json:"lastName,omitempty"`
	DateOfBirth      *string        `json:"dateOfBirth,omitempty"`
	Gender           *string        `json:"gender,omitempty"`
	Nationality      *string        `json:"nationality,omitempty"`
	IssueDate        *string        `json:"issueDate,omitempty"`
	ExpirationDate   *string        `json:"expirationDate,omitempty"`
	Address          *Address       `json:"address,omitempty"`
	MRZValid         *bool          `json:"mrzValid,omitempty"`
	ExtractedData    map[string]any `json:"extractedData,omitempty"`
	AuthenticityResult *DocAuthScores `json:"authenticityResult,omitempty"`
	CreatedAt        time.Time      `json:"createdAt"`
	UpdatedAt        time.Time      `json:"updatedAt"`
}

// Address represents an address
type Address struct {
	Street1    string `json:"street1,omitempty"`
	Street2    string `json:"street2,omitempty"`
	City       string `json:"city,omitempty"`
	State      string `json:"state,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
	Country    string `json:"country,omitempty"`
}
