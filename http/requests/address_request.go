package requests

// AddressRequest is the create/update body for /api/addresses, and the nested
// registered_address / corporate_address objects on companies.
type AddressRequest struct {
	AddressTypeID *ID     `json:"address_type_id"`
	LineOne       *string `json:"line_one"`
	LineTwo       *string `json:"line_two"`
	PinCode       *string `json:"pin_code"`
	CountryID     *ID     `json:"country_id"`
	StateID       *ID     `json:"state_id"`
	DistrictID    *ID     `json:"district_id"`
	TalukaID      *ID     `json:"taluka_id"`
	IsActive      *bool   `json:"is_active"`
}

func (r *AddressRequest) Validate(partial bool) Errors {
	errs := Errors{}
	r.validate(errs, "", partial)
	return errs
}

// validate prefixes field names (e.g. "registered_address.") for nested use.
func (r *AddressRequest) validate(errs Errors, prefix string, partial bool) {
	sub := Errors{}
	id(sub, "address_type_id", r.AddressTypeID, !partial)
	str(sub, "line_one", r.LineOne, !partial, 255)
	str(sub, "line_two", r.LineTwo, false, 255)
	str(sub, "pin_code", r.PinCode, false, 20)
	if r.PinCode != nil && *r.PinCode != "" && !isDigits(*r.PinCode) {
		sub.add("pin_code", "pin_code must contain only digits")
	}
	id(sub, "country_id", r.CountryID, false)
	id(sub, "state_id", r.StateID, false)
	id(sub, "district_id", r.DistrictID, false)
	id(sub, "taluka_id", r.TalukaID, false)
	for k, v := range sub {
		errs.add(prefix+k, prefix+v)
	}
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
