package requests

import (
	"encoding/json"
)

// ChildRequest is the body for master tables that belong to a parent
// (levels -> team_id, states -> country_id, ...). ParentKey must be set
// before decoding, e.g. "team_id".
type ChildRequest struct {
	ParentKey string `json:"-"`
	Name      *string
	ParentID  *ID
	IsActive  *bool
}

func NewChildRequest(parentKey string) *ChildRequest {
	return &ChildRequest{ParentKey: parentKey}
}

func (r *ChildRequest) UnmarshalJSON(b []byte) error {
	var known struct {
		Name     *string `json:"name"`
		IsActive *bool   `json:"is_active"`
	}
	if err := json.Unmarshal(b, &known); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	r.Name, r.IsActive = known.Name, known.IsActive
	if v, ok := raw[r.ParentKey]; ok && string(v) != "null" {
		var id ID
		if err := json.Unmarshal(v, &id); err != nil {
			return err
		}
		r.ParentID = &id
	}
	return nil
}

// Validate: on create (partial=false) name and the parent id are required.
func (r *ChildRequest) Validate(partial bool, maxLen int) Errors {
	errs := Errors{}
	str(errs, "name", r.Name, !partial, maxLen)
	id(errs, r.ParentKey, r.ParentID, !partial)
	return errs
}
