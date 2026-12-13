package requests

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"backend_bgv/utils"
)

const (
	DateFormat     = "02-01-2006"          // contract: "30-08-1999"
	DateTimeFormat = "2006-01-02T15:04:05" // contract: "2026-11-02T09:17:24"
)

// ID accepts a JSON number (1) or numeric string ("1"); the contract uses both.
type ID int32

func (id *ID) UnmarshalJSON(b []byte) error {
	s := string(bytes.Trim(b, `"`))
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
	if err != nil {
		return &utils.FieldError{Msg: "id fields must be integers"}
	}
	*id = ID(n)
	return nil
}

func (id ID) Int32() int32 { return int32(id) }

// FlexString accepts a JSON string or number (the contract sends mobile as a number).
type FlexString string

func (f *FlexString) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*f = FlexString(s)
		return nil
	}
	var n json.Number
	if err := json.Unmarshal(b, &n); err != nil {
		return &utils.FieldError{Msg: "expected a string or number"}
	}
	*f = FlexString(n.String())
	return nil
}

type Errors map[string]string

func (e Errors) add(field, msg string) {
	if _, exists := e[field]; !exists {
		e[field] = msg
	}
}

// str trims an optional string and validates required/max length.
func str(errs Errors, field string, v *string, required bool, max int) {
	if v != nil {
		*v = strings.TrimSpace(*v)
	}
	if v == nil || *v == "" {
		if required {
			errs.add(field, field+" is required")
		}
		return
	}
	if utf8.RuneCountInString(*v) > max {
		errs.add(field, field+" must be at most "+strconv.Itoa(max)+" characters")
	}
}

// id validates an optional foreign-key id.
func id(errs Errors, field string, v *ID, required bool) {
	if v == nil {
		if required {
			errs.add(field, field+" is required")
		}
		return
	}
	if *v <= 0 {
		errs.add(field, field+" must be a positive integer")
	}
}

func date(errs Errors, field string, v *string, required bool) {
	str(errs, field, v, required, 10)
	if v == nil || *v == "" {
		return
	}
	if _, err := time.Parse(DateFormat, *v); err != nil {
		errs.add(field, field+" must be in DD-MM-YYYY format")
	}
}

func dateTime(errs Errors, field string, v *string, required bool) {
	str(errs, field, v, required, 32)
	if v == nil || *v == "" {
		return
	}
	if _, err := ParseDateTime(*v); err != nil {
		errs.add(field, field+" must be in YYYY-MM-DDTHH:MM:SS format")
	}
}

// ParseDateTime accepts the contract format and RFC3339.
func ParseDateTime(s string) (time.Time, error) {
	if t, err := time.Parse(DateTimeFormat, s); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, s)
}

// NameRequest is the body for simple master tables (teams, countries, ...).
type NameRequest struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"is_active"`
}

// Validate: on create (partial=false) name is required; on update every field is optional.
func (r *NameRequest) Validate(partial bool, maxLen int) Errors {
	errs := Errors{}
	str(errs, "name", r.Name, !partial, maxLen)
	return errs
}

// VerificationStatusRequest is the create/update body for /api/verification-statuses.
type VerificationStatusRequest struct {
	Title        *string `json:"title"`
	Description  *string `json:"description"`
	Type         *string `json:"type"`
	ShowOnReport *string `json:"show_on_report"`
	// StatusType: what the status applies to, "employee" or "verification"
	// (default "verification" on create).
	StatusType *string `json:"status_type"`
	IsActive   *bool   `json:"is_active"`
}

// StatusTypes are the values of verification_statuses.status_type.
var StatusTypes = map[string]bool{"employee": true, "verification": true}

func (r *VerificationStatusRequest) Validate(partial bool) Errors {
	errs := Errors{}
	str(errs, "title", r.Title, !partial, 150)
	str(errs, "description", r.Description, false, 5000)
	str(errs, "type", r.Type, false, 100)
	str(errs, "show_on_report", r.ShowOnReport, false, 255)
	if r.StatusType != nil {
		*r.StatusType = strings.ToLower(strings.TrimSpace(*r.StatusType))
		if !StatusTypes[*r.StatusType] {
			errs.add("status_type", "status_type must be one of employee, verification")
		}
	}
	return errs
}

// VerificationRequest is the create/update body for every *-verifications resource.
type VerificationRequest struct {
	VerificationStatusID *ID     `json:"verification_status_id"`
	EmployeeID           *ID     `json:"employee_id"`
	ClientReview         *string `json:"client_review"`
	// ClinetReview accepts the contract's spelling ("clinet_review") as an alias.
	ClinetReview *string `json:"clinet_review"`
	InitiatedAt  *string `json:"initiated_at"`
}

func (r *VerificationRequest) Validate(partial bool) Errors {
	errs := Errors{}
	if r.ClientReview == nil {
		r.ClientReview = r.ClinetReview
	}
	id(errs, "verification_status_id", r.VerificationStatusID, !partial)
	id(errs, "employee_id", r.EmployeeID, !partial)
	str(errs, "client_review", r.ClientReview, false, 10000)
	dateTime(errs, "initiated_at", r.InitiatedAt, false)
	return errs
}
