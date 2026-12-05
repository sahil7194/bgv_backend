package resources

import db "backend_bgv/db/sqlc"

// CompanyResource is the list shape.
type CompanyResource struct {
	ID           int32   `json:"id"`
	Name         string  `json:"name"`
	OfficialName *string `json:"official_name"`
	Website      *string `json:"website"`
	IsActive     bool    `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
	UpdatedAt    string  `json:"updated_at"`
	DeletedAt    *string `json:"deleted_at"`
}

// CompanyDetailResource is the show/create/update shape, with both addresses.
type CompanyDetailResource struct {
	CompanyResource
	RegisteredAddress *AddressResource `json:"registered_address"`
	CorporateAddress  *AddressResource `json:"corporate_address"`
}

func NewCompanyResource(c db.Company) CompanyResource {
	return CompanyResource{
		ID:           c.ID,
		Name:         c.Name,
		OfficialName: Text(c.OfficialName),
		Website:      Text(c.Website),
		IsActive:     c.IsActive,
		CreatedAt:    Timestamp(c.CreatedAt),
		UpdatedAt:    Timestamp(c.UpdatedAt),
		DeletedAt:    NullableTimestamp(c.DeletedAt),
	}
}
