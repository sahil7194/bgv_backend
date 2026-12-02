package requests

// ContactRequest is the create/update body for /api/contacts.
type ContactRequest struct {
	Name          *string `json:"name"`
	Email         *string `json:"email"`
	CompanyID     *ID     `json:"company_id"`
	ContactTypeID *ID     `json:"contact_type_id"`
	IsHelpfull    *bool   `json:"is_helpfull"`
	IsActive      *bool   `json:"is_active"`
}

func (r *ContactRequest) Validate(partial bool) Errors {
	errs := Errors{}
	str(errs, "name", r.Name, !partial, 150)
	if r.Email != nil {
		e := normalizeEmail(*r.Email)
		r.Email = &e
		if e != "" {
			validateEmail(errs, e)
			if len(e) > 255 {
				errs.add("email", "email must be at most 255 characters")
			}
		}
	}
	id(errs, "company_id", r.CompanyID, !partial)
	id(errs, "contact_type_id", r.ContactTypeID, !partial)
	return errs
}
