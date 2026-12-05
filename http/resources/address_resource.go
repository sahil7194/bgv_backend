package resources

import db "backend_bgv/db/sqlc"

type AddressResource struct {
	ID          int32   `json:"id"`
	AddressType *IDName `json:"address_type"`
	LineOne     string  `json:"line_one"`
	LineTwo     *string `json:"line_two"`
	PinCode     *string `json:"pin_code"`
	IsActive    bool    `json:"is_active"`
	Country     *IDName `json:"country"`
	State       *IDName `json:"state"`
	District    *IDName `json:"district"`
	Taluka      *IDName `json:"taluka"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	DeletedAt   *string `json:"deleted_at"`
}

// NewAddressResource fills the scalar fields; relations are set by the caller.
func NewAddressResource(a db.Address) AddressResource {
	return AddressResource{
		ID:        a.ID,
		LineOne:   a.LineOne,
		LineTwo:   Text(a.LineTwo),
		PinCode:   Text(a.PinCode),
		IsActive:  a.IsActive,
		CreatedAt: Timestamp(a.CreatedAt),
		UpdatedAt: Timestamp(a.UpdatedAt),
		DeletedAt: NullableTimestamp(a.DeletedAt),
	}
}
