package controllers

// Candidate form configuration: which steps the form shows, how many entries
// each needs and the per-check options, read from the lot's settings:
//
//	{"verifications": {"identity_verification": {"count": 2, "min": 2, "max": 2,
//	    "options": {"required_document_types": ["aadhaar"]}}, ...}}
//
// min defaults to count (or 1) and max to the larger of min and count. Options
// not set on the lot take the defaults below; unknown option keys pass through.

import (
	"encoding/json"
	"fmt"
	"math"
)

// formCheckSteps are the checks the candidate form can collect, in display order.
// Other check types on a lot (pcc, icr, document) are filled in by the team.
var formCheckSteps = []string{"identity", "address", "education", "employment", "reference"}

const (
	stepPersonal = "personal"
	stepReview   = "review"
)

// checkTables maps a form step to its verification table.
var checkTables = map[string]string{
	"identity":   "identity_verifications",
	"address":    "address_verifications",
	"education":  "education_verifications",
	"employment": "employment_verifications",
	"reference":  "reference_verifications",
}

func defaultCheckOptions(kind string) map[string]any {
	switch kind {
	case "identity":
		return map[string]any{
			"document_types":          []any{"aadhaar", "pan", "passport", "dl"},
			"required_document_types": []any{},
			"back_photo_required_for": []any{"aadhaar", "passport", "dl"},
		}
	case "address":
		return map[string]any{"proof_required": true}
	case "education":
		return map[string]any{"course_levels": []any{"doctorate", "masters", "bachelors", "diploma", "class_12", "class_10"}}
	case "employment":
		return map[string]any{"allow_fresher": true, "payslips_required": false}
	}
	return nil
}

// formStep is one entry of the config's steps.
type formStep struct {
	Key     string         `json:"key"`
	Check   *string        `json:"check"`
	Min     int            `json:"min"`
	Max     int            `json:"max"`
	Options map[string]any `json:"options,omitempty"`
}

// strings reads a list option.
func (s formStep) strings(key string) []string {
	list, _ := s.Options[key].([]any)
	out := make([]string, 0, len(list))
	for _, v := range list {
		if str, ok := v.(string); ok {
			out = append(out, str)
		}
	}
	return out
}

// flag reads a boolean option.
func (s formStep) flag(key string) bool {
	b, _ := s.Options[key].(bool)
	return b
}

// formSteps builds the steps for a lot's settings: personal, the lot's form
// checks, then review.
func formSteps(settings []byte) ([]formStep, error) {
	type checkSetting struct {
		Count   *float64       `json:"count"`
		Min     *float64       `json:"min"`
		Max     *float64       `json:"max"`
		Options map[string]any `json:"options"`
	}
	var s struct {
		Verifications map[string]checkSetting `json:"verifications"`
	}
	if len(settings) > 0 {
		if err := json.Unmarshal(settings, &s); err != nil {
			return nil, fmt.Errorf("lot settings: %w", err)
		}
	}
	byKind := map[string]checkSetting{}
	for name, v := range s.Verifications {
		if kind := checkKind(name); kind != "" {
			byKind[kind] = v
		}
	}

	steps := []formStep{{Key: stepPersonal, Min: 1, Max: 1}}
	for _, kind := range formCheckSteps {
		v, ok := byKind[kind]
		if !ok {
			continue
		}
		count := 0
		if v.Count != nil {
			count = int(math.Max(0, *v.Count))
		}
		// A check with no count and no min/max is not on this lot.
		if count == 0 && v.Min == nil && v.Max == nil {
			continue
		}
		lo := max(count, 1)
		if v.Min != nil {
			lo = int(math.Max(0, *v.Min))
		}
		hi := max(lo, count)
		if v.Max != nil {
			hi = max(int(*v.Max), lo)
		}
		if hi == 0 {
			continue
		}
		opts := defaultCheckOptions(kind)
		for k, val := range v.Options {
			opts[k] = val
		}
		k := kind
		steps = append(steps, formStep{Key: kind, Check: &k, Min: lo, Max: hi, Options: opts})
	}
	steps = append(steps, formStep{Key: stepReview, Min: 1, Max: 1})
	return steps, nil
}

func findStep(steps []formStep, key string) (formStep, bool) {
	for _, s := range steps {
		if s.Key == key {
			return s, true
		}
	}
	return formStep{}, false
}
