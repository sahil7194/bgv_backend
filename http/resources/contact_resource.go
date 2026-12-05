package resources

import db "backend_bgv/db/sqlc"

type ContactResource struct {
	ID          int32   `json:"id"`
	Name        string  `json:"name"`
	Email       *string `json:"email"`
	Company     *IDName `json:"company"`
	ContactType *IDName `json:"contact_type"`
	IsHelpfull  bool    `json:"is_helpfull"`
	IsActive    bool    `json:"is_active"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	DeletedAt   *string `json:"deleted_at"`
}

// NewContactResource fills the scalar fields; relations are set by the caller.
func NewContactResource(c db.Contact) ContactResource {
	return ContactResource{
		ID:         c.ID,
		Name:       c.Name,
		Email:      Text(c.Email),
		IsHelpfull: c.IsHelpfull,
		IsActive:   c.IsActive,
		CreatedAt:  Timestamp(c.CreatedAt),
		UpdatedAt:  Timestamp(c.UpdatedAt),
		DeletedAt:  NullableTimestamp(c.DeletedAt),
	}
}
