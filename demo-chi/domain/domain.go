package domain

type Status string

const (
	StatusDraft   Status = "draft"
	StatusSent    Status = "sent"
	StatusSigned  Status = "signed"
	StatusExpired Status = "expired"
)

type DurationMonths int32

const (
	DurationMonths6  DurationMonths = 6
	DurationMonths8  DurationMonths = 8
	DurationMonths10 DurationMonths = 10
	DurationMonths12 DurationMonths = 12
)

type CreateOfferRequest struct {
	ID             string         `json:"id"`
	ProgramCode    string         `json:"programCode"`
	DurationMonths DurationMonths `json:"durationMonths"`
	Status         Status         `json:"status"`
	SignedAt       *string        `json:"signedAt,omitempty"`
}
