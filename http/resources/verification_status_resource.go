package resources

import db "backend_bgv/db/sqlc"

type VerificationStatusResource struct {
	ID           int32   `json:"id"`
	Title        string  `json:"title"`
	Description  *string `json:"description"`
	Type         *string `json:"type"`
	ShowOnReport *string `json:"show_on_report"`
	StatusType   string  `json:"status_type"`
	IsActive     bool    `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
	DeletedAt    *string `json:"deleted_at"`
}

func NewVerificationStatusResource(v db.VerificationStatus) VerificationStatusResource {
	return VerificationStatusResource{
		ID:           v.ID,
		Title:        v.Title,
		Description:  Text(v.Description),
		Type:         Text(v.Type),
		ShowOnReport: Text(v.ShowOnReport),
		StatusType:   v.StatusType,
		IsActive:     v.IsActive,
		CreatedAt:    Timestamp(v.CreatedAt),
		UpdatedAt:    Timestamp(v.UpdatedAt),
		DeletedAt:    NullableTimestamp(v.DeletedAt),
	}
}
