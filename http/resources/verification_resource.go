package resources

import db "backend_bgv/db/sqlc"

// VerificationResource is shared by all eight verification types.
type VerificationResource struct {
	ID                 int32   `json:"id"`
	VerificationStatus *IDName `json:"verification_status"`
	Employee           *IDName `json:"employee"`
	ClientReview       *string `json:"client_review"`
	InitiatedAt        *string `json:"initiated_at"`
	CreatedAt          string  `json:"created_at"`
	UpdatedAt          string  `json:"updated_at"`
	DeletedAt          *string `json:"deleted_at"`
}

// NewVerificationResource fills the scalar fields; relations are set by the caller.
// Other verification tables are copied into an IdentityVerification (base columns only).
func NewVerificationResource(v db.IdentityVerification) VerificationResource {
	return VerificationResource{
		ID:           v.ID,
		ClientReview: Text(v.ClientReview),
		InitiatedAt:  NullableTimestamp(v.InitiatedAt),
		CreatedAt:    Timestamp(v.CreatedAt),
		UpdatedAt:    Timestamp(v.UpdatedAt),
		DeletedAt:    NullableTimestamp(v.DeletedAt),
	}
}
