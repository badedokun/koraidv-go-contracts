package contracts

import (
	"time"
)

// LivenessChallengeType represents types of liveness challenges
type LivenessChallengeType string

const (
	ChallengeBlink     LivenessChallengeType = "blink"
	ChallengeSmile     LivenessChallengeType = "smile"
	ChallengeTurnLeft  LivenessChallengeType = "turn_left"
	ChallengeTurnRight LivenessChallengeType = "turn_right"
	ChallengeNodUp     LivenessChallengeType = "nod_up"
	ChallengeNodDown   LivenessChallengeType = "nod_down"
)

// LivenessSessionResponse is the API response for a liveness session
type LivenessSessionResponse struct {
	ID             string               `json:"id"`
	VerificationID string               `json:"verificationId"`
	Challenges     []LivenessChallenge  `json:"challenges"`
	OverallScore   float64              `json:"overallScore"`
	Passed         bool                 `json:"passed"`
	AntiSpoofResult *AntiSpoofScores    `json:"antiSpoofResult,omitempty"`
	CompletedAt    *time.Time           `json:"completedAt,omitempty"`
	CreatedAt      time.Time            `json:"createdAt"`
}

// LivenessChallenge represents a single liveness challenge
type LivenessChallenge struct {
	Type        LivenessChallengeType `json:"type"`
	Completed   bool                  `json:"completed"`
	Score       float64               `json:"score"`
	AttemptedAt *time.Time            `json:"attemptedAt,omitempty"`
}

// LivenessFrame represents a video frame for temporal analysis
type LivenessFrame struct {
	Index       int       `json:"index"`
	Timestamp   int64     `json:"timestamp"` // Milliseconds from start
	ImageBase64 string    `json:"imageBase64,omitempty"`
	FaceAngle   FaceAngle `json:"faceAngle,omitempty"`
}

// FaceAngle represents face orientation angles
type FaceAngle struct {
	Roll float64 `json:"roll"`
	Pan  float64 `json:"pan"`
	Tilt float64 `json:"tilt"`
}

// CreateLivenessSessionRequest is the request to create a liveness session
type CreateLivenessSessionRequest struct {
	RequiredChallenges int                     `json:"requiredChallenges,omitempty"`
	ChallengeTypes     []LivenessChallengeType `json:"challengeTypes,omitempty"`
}

// SubmitLivenessChallengeRequest is the request to submit a liveness challenge
type SubmitLivenessChallengeRequest struct {
	ChallengeType LivenessChallengeType `json:"challengeType"`
	ImageBase64   string                `json:"imageBase64"`
}

// SubmitLivenessChallengeResponse is the response from submitting a challenge
type SubmitLivenessChallengeResponse struct {
	ChallengeType LivenessChallengeType `json:"challengeType"`
	Completed     bool                  `json:"completed"`
	Score         float64               `json:"score"`
	AllCompleted  bool                  `json:"allCompleted"`
	OverallScore  float64               `json:"overallScore,omitempty"`
}

// SubmitLivenessFramesRequest is the request to submit video frames
type SubmitLivenessFramesRequest struct {
	Frames []LivenessFrame `json:"frames"`
}

// SubmitLivenessFramesResponse is the response from analyzing video frames
type SubmitLivenessFramesResponse struct {
	TemporalScore   float64          `json:"temporalScore"`
	AntiSpoofResult *AntiSpoofScores `json:"antiSpoofResult,omitempty"`
	Passed          bool             `json:"passed"`
}
