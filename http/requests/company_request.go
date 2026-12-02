package requests

// CompanyRequest is the create/update body for /api/companies.
type CompanyRequest struct {
	Name         *string `json:"name"`
	OfficialName *string `json:"official_name"`
	// OfficalName accepts the contract's spelling ("offical_name") as an alias.
	OfficalName       *string         `json:"offical_name"`
	Website           *string         `json:"website"`
	IsActive          *bool           `json:"is_active"`
	RegisteredAddress *AddressRequest `json:"registered_address"`
	CorporateAddress  *AddressRequest `json:"corporate_address"`
}

// Validate: on create name is required and any nested address must be complete;
// on update every field, including nested address fields, is optional.
func (r *CompanyRequest) Validate(partial bool) Errors {
	errs := Errors{}
	if r.OfficialName == nil {
		r.OfficialName = r.OfficalName
	}
	str(errs, "name", r.Name, !partial, 255)
	str(errs, "official_name", r.OfficialName, false, 255)
	str(errs, "website", r.Website, false, 255)
	if r.RegisteredAddress != nil {
		r.RegisteredAddress.validate(errs, "registered_address.", partial)
	}
	if r.CorporateAddress != nil {
		r.CorporateAddress.validate(errs, "corporate_address.", partial)
	}
	return errs
}

// ValidateNewAddress checks a nested address that will be inserted (not updated).
func ValidateNewAddress(a *AddressRequest, prefix string) Errors {
	errs := Errors{}
	a.validate(errs, prefix, false)
	return errs
}
