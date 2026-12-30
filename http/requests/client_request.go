package requests

import (
	"encoding/json"
	"strconv"
	"strings"
)

const maxClientLots = 100

// ClientRequest is the create/update body for /api/clients (client portal logins).
// password, company_id and first_name/email are required on create. lot_ids, when
// sent, replaces the client's lots; every lot must belong to the client's company.
type ClientRequest struct {
	FirstName *string     `json:"first_name"`
	LastName  *string     `json:"last_name"`
	Email     *string     `json:"email"`
	Mobile    *FlexString `json:"mobile"`
	Password  *string     `json:"password"`
	CompanyID *ID         `json:"company_id"`
	LotIDs    *[]ID       `json:"lot_ids"`
	IsActive  *bool       `json:"is_active"`

	// Set when the optional field was sent as null or "": an update empties it.
	ClearLastName bool `json:"-"`
	ClearMobile   bool `json:"-"`
}

// UnmarshalJSON also notes which optional fields were sent as null, which a nil
// pointer alone can't tell from a field that was left out.
func (r *ClientRequest) UnmarshalJSON(b []byte) error {
	type plain ClientRequest
	if err := json.Unmarshal(b, (*plain)(r)); err != nil {
		return err
	}
	var sent map[string]json.RawMessage
	if err := json.Unmarshal(b, &sent); err != nil {
		return err
	}
	_, lastName := sent["last_name"]
	_, mobile := sent["mobile"]
	r.ClearLastName = lastName && (r.LastName == nil || strings.TrimSpace(*r.LastName) == "")
	r.ClearMobile = mobile && (r.Mobile == nil || strings.TrimSpace(string(*r.Mobile)) == "")
	return nil
}

func (r *ClientRequest) Validate(partial bool) Errors {
	errs := Errors{}
	str(errs, "first_name", r.FirstName, !partial, 100)
	str(errs, "last_name", r.LastName, false, 100)
	if r.Email != nil || !partial {
		var email string
		if r.Email != nil {
			email = normalizeEmail(*r.Email)
			r.Email = &email
		}
		validateEmail(errs, email)
		if len(email) > 255 {
			errs.add("email", "email must be at most 255 characters")
		}
	}
	if r.Mobile != nil {
		m := FlexString(strings.TrimSpace(string(*r.Mobile)))
		r.Mobile = &m
		if m != "" && !validMobile(string(m)) {
			errs.add("mobile", "mobile must be 10 to 15 digits")
		}
	}
	switch {
	case r.Password == nil || *r.Password == "":
		if !partial {
			errs.add("password", "password is required")
		}
	case len(*r.Password) < minPasswordLength:
		errs.add("password", "password must be at least 8 characters")
	case len(*r.Password) > 72:
		errs.add("password", "password must be at most 72 characters")
	}
	id(errs, "company_id", r.CompanyID, !partial)
	if r.LotIDs != nil {
		if len(*r.LotIDs) > maxClientLots {
			errs.add("lot_ids", "lot_ids may hold at most 100 lots")
		}
		for _, l := range *r.LotIDs {
			if l <= 0 {
				errs.add("lot_ids", "lot_ids must be positive integers")
				break
			}
		}
	}
	return errs
}

// MobileString returns the mobile as *string for the db layer.
func (r *ClientRequest) MobileString() *string {
	if r.Mobile == nil {
		return nil
	}
	s := string(*r.Mobile)
	return &s
}

// LotClientsRequest is the body of PUT /api/lots/{id}/clients: every client who
// can see the lot. An empty list is allowed; a missing one is not.
type LotClientsRequest struct {
	ClientIDs *[]ID `json:"client_ids"`
}

func (r *LotClientsRequest) Validate() Errors {
	errs := Errors{}
	if r.ClientIDs == nil {
		errs.add("client_ids", "client_ids is required")
		return errs
	}
	for i, c := range *r.ClientIDs {
		if c <= 0 {
			errs.add("client_ids."+strconv.Itoa(i), "client id must be a positive integer")
		}
	}
	return errs
}
