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
//	{"verifications": {"<any check name>": {"count": 2, "price": 20}, ...}}
//
// count must be a whole number from 0 to 50 and price a number >= 0 when present.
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
	}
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
