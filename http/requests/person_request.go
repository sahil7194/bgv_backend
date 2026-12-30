package requests

import (
	"strings"
	"time"
	"unicode"
)

var genders = map[string]bool{"male": true, "female": true, "other": true}

// PersonFields are the profile fields shared by users and employees.
type PersonFields struct {
	FirstName   *string     `json:"first_name"`
	LastName    *string     `json:"last_name"`
	Gender      *string     `json:"gender"`
	DateOfBirth *string     `json:"date_of_birth"`
	Email       *string     `json:"email"`
	Mobile      *FlexString `json:"mobile"`
	IsActive    *bool       `json:"is_active"`
}

// validate checks the shared fields; on create (partial=false) first_name and
// email are required.
func (p *PersonFields) validate(errs Errors, partial bool) {
	str(errs, "first_name", p.FirstName, !partial, 100)
	str(errs, "last_name", p.LastName, false, 100)

	if p.Gender != nil {
		*p.Gender = strings.ToLower(strings.TrimSpace(*p.Gender))
		if *p.Gender != "" && !genders[*p.Gender] {
			errs.add("gender", "gender must be one of male, female, other")
		}
	}

	date(errs, "date_of_birth", p.DateOfBirth, false)
	if _, ok := errs["date_of_birth"]; !ok && p.DateOfBirth != nil && *p.DateOfBirth != "" {
		if dob, _ := time.Parse(DateFormat, *p.DateOfBirth); dob.After(time.Now()) {
			errs.add("date_of_birth", "date_of_birth cannot be in the future")
		}
	}

	if p.Email != nil || !partial {
		var email string
		if p.Email != nil {
			email = normalizeEmail(*p.Email)
			p.Email = &email
		}
		validateEmail(errs, email)
		if len(email) > 255 {
			errs.add("email", "email must be at most 255 characters")
		}
	}

	if p.Mobile != nil {
		m := FlexString(strings.TrimSpace(string(*p.Mobile)))
		p.Mobile = &m
		if m != "" && !validMobile(string(m)) {
			errs.add("mobile", "mobile must be 10 to 15 digits")
		}
	}

}

func validMobile(m string) bool {
	m = strings.TrimPrefix(m, "+")
	if len(m) < 10 || len(m) > 15 {
		return false
	}
	for _, r := range m {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// MobileString returns the mobile as *string for the db layer.
func (p *PersonFields) MobileString() *string {
	if p.Mobile == nil {
		return nil
	}
	s := string(*p.Mobile)
	return &s
}

// DOB parses date_of_birth; call only after Validate passed.
func (p *PersonFields) DOB() *time.Time {
	if p.DateOfBirth == nil || *p.DateOfBirth == "" {
		return nil
	}
	t, _ := time.Parse(DateFormat, *p.DateOfBirth)
	return &t
}

// UserRequest is the create/update body for /api/users. Users sign in, so they
// have a password: required on create, optional on update.
type UserRequest struct {
	PersonFields
	Password *string `json:"password"`
	TeamID   *ID     `json:"team_id"`
	LevelID  *ID     `json:"level_id"`
}

func (r *UserRequest) Validate(partial bool) Errors {
	errs := Errors{}
	r.validate(errs, partial)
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
	id(errs, "team_id", r.TeamID, false)
	id(errs, "level_id", r.LevelID, false)
	return errs
}

// EmployeeRequest is the create/update body for /api/employees. Employees never
// sign in and have no password; a password field in the body is ignored.
type EmployeeRequest struct {
	PersonFields
	CompanyID *ID `json:"company_id"`
	LotID     *ID `json:"lot_id"`
	// VerificationStatusID: the employee's overall status, a verification status
	// with status_type "employee". Ignored on create: every new employee starts in
	// "Created" and stays there until they submit the invite form.
	VerificationStatusID *ID `json:"verification_status_id"`
}

func (r *EmployeeRequest) Validate(partial bool) Errors {
	errs := Errors{}
	r.validate(errs, partial)
	id(errs, "company_id", r.CompanyID, !partial)
	id(errs, "lot_id", r.LotID, false)
	id(errs, "verification_status_id", r.VerificationStatusID, false)
	return errs
}
