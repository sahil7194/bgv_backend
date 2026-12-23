package requests

import (
	"bytes"
	"encoding/json"
	"math"
)

const (
	maxSettingsBytes = 64 << 10
	// maxCheckCount caps how many records of one check type a new employee in
	// the lot gets.
	maxCheckCount = 50
)

// validateSettings checks a lot's settings JSON. Any keys are allowed, since the
// configuration differs by lot; only the known parts are type-checked:
//
//	{"verifications": {"<any check name>": {"count": 2, "price": 20,
//	    "min": 2, "max": 2, "options": {...}}, ...}}
//
// count, min and max must be whole numbers from 0 to 50 (min <= max) and price a
// number >= 0 when present. min/max are how many entries the candidate form asks
// for; options are per-check form settings (see validateCheckOptions).
// When an employee is created in the lot, count records of each known check type
// are created for them (see controllers.createLotChecks).
func validateSettings(errs Errors, raw json.RawMessage) {
	if len(raw) > maxSettingsBytes {
		errs.add("settings", "settings must be at most 64 KB")
		return
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(raw, &settings); err != nil || settings == nil {
		errs.add("settings", "settings must be an object")
		return
	}
	v, ok := settings["verifications"]
	if !ok || string(v) == "null" {
		return
	}
	var checks map[string]json.RawMessage
	if err := json.Unmarshal(v, &checks); err != nil || checks == nil {
		errs.add("settings.verifications", "settings.verifications must be an object")
		return
	}
	for name, body := range checks {
		field := "settings.verifications." + name
		if name == "" || len(name) > 100 {
			errs.add("settings.verifications", "verification names must be 1 to 100 characters")
			continue
		}
		var entry map[string]json.RawMessage
		if err := json.Unmarshal(body, &entry); err != nil || entry == nil {
			errs.add(field, field+" must be an object")
			continue
		}
		if c, ok := entry["count"]; ok {
			if n, ok := number(c); !ok || n < 0 || n > maxCheckCount || n != math.Trunc(n) {
				errs.add(field+".count", "count must be a whole number from 0 to 50")
			}
		}
		if p, ok := entry["price"]; ok {
			if n, ok := number(p); !ok || n < 0 {
				errs.add(field+".price", "price must be a number of 0 or more")
			}
		}
		minV, minOK := wholeCount(errs, entry, field, "min")
		maxV, maxOK := wholeCount(errs, entry, field, "max")
		if minOK && maxOK && minV > maxV {
			errs.add(field+".max", "max must be at least min")
		}
		if o, ok := entry["options"]; ok && string(bytes.TrimSpace(o)) != "null" {
			validateCheckOptions(errs, field+".options", o)
		}
	}
}

// wholeCount checks an optional whole number from 0 to 50; ok is false when absent or invalid.
func wholeCount(errs Errors, entry map[string]json.RawMessage, field, key string) (float64, bool) {
	raw, present := entry[key]
	if !present {
		return 0, false
	}
	n, ok := number(raw)
	if !ok || n < 0 || n > maxCheckCount || n != math.Trunc(n) {
		errs.add(field+"."+key, key+" must be a whole number from 0 to 50")
		return 0, false
	}
	return n, true
}

// Candidate form options. Lists must hold these values; booleans must be booleans.
// Other keys are kept as they are, for the form to read.
var (
	identityDocumentTypes = []string{"aadhaar", "pan", "passport", "dl"}
	courseLevels          = []string{"doctorate", "masters", "bachelors", "diploma", "class_12", "class_10"}
	checkOptionLists      = map[string][]string{
		"document_types":          identityDocumentTypes,
		"required_document_types": identityDocumentTypes,
		"back_photo_required_for": identityDocumentTypes,
		"course_levels":           courseLevels,
	}
	checkOptionBools = []string{"proof_required", "allow_fresher", "payslips_required"}
)

func validateCheckOptions(errs Errors, field string, raw json.RawMessage) {
	var opts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &opts); err != nil || opts == nil {
		errs.add(field, field+" must be an object")
		return
	}
	for key, allowed := range checkOptionLists {
		v, ok := opts[key]
		if !ok {
			continue
		}
		var list []string
		if err := json.Unmarshal(v, &list); err != nil {
			errs.add(field+"."+key, key+" must be a list of strings")
			continue
		}
		for _, item := range list {
			if !contains(allowed, item) {
				errs.add(field+"."+key, key+" may only contain "+joinComma(allowed))
				break
			}
		}
	}
	for _, key := range checkOptionBools {
		if v, ok := opts[key]; ok {
			var b bool
			if err := json.Unmarshal(v, &b); err != nil {
				errs.add(field+"."+key, key+" must be true or false")
			}
		}
	}
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func joinComma(list []string) string {
	out := ""
	for i, s := range list {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

// number reads a JSON number (not a string or null).
func number(raw json.RawMessage) (float64, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] == '"' || string(raw) == "null" {
		return 0, false
	}
	var n float64
	if err := json.Unmarshal(raw, &n); err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
		return 0, false
	}
	return n, true
}
