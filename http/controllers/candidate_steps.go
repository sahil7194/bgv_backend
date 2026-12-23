package controllers

// Validation of the candidate form's steps (PUT /api/public/invites/{token}/steps/{step}).
//
// A step is checked in one of two modes:
//   - draft (complete: false): types and formats only; empty fields are fine.
//   - complete (complete: true): also required fields, entry counts, required
//     ID types and cross-field rules (dates in order, one current employer...).
//
// The normalised data is what gets stored: dates as DD-MM-YYYY / MM-YYYY strings,
// files as upload paths, relations as ids. Messages are shown to the candidate
// under the field, so they are written for them.

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
)

type cKind int

const (
	cText cKind = iota
	cEnum
	cDate   // DD-MM-YYYY
	cMonth  // MM-YYYY
	cYear   // 4-digit year
	cBool   // true/false; empty is false
	cMobile // 10 digits starting 6-9
	cPhone  // 10 digits
	cEmail
	cPincode // 6 digits
	cRef     // id of a row in ref
	cFile    // upload path
	cFiles   // list of upload paths
)

type cField struct {
	key     string
	kind    cKind
	label   string // for messages: "Enter <label>."
	req     bool   // required when complete
	min     int    // cText: fewest characters
	max     int    // cText: most characters; cFiles: most files
	enum    []string
	option  string // cEnum: allowed values come from this step option
	ref     string // cRef: states, districts, countries
	past    bool   // cDate: must be before today
	noFut   bool   // cDate / cMonth: not after today / this month
	image   bool   // cFile: images only
	trimAll bool   // cText: strip all spaces (ID numbers)
}

const maxFormEntries = 20

var (
	personalFields = []cField{
		{key: "first_name", kind: cText, label: "your first name", req: true, min: 1, max: 60},
		{key: "last_name", kind: cText, label: "your last name", req: true, min: 1, max: 60},
		{key: "father_name", kind: cText, label: "your father's name", req: true, min: 1, max: 120},
		{key: "date_of_birth", kind: cDate, label: "your date of birth", req: true, past: true},
		{key: "gender", kind: cEnum, label: "your gender", req: true, enum: []string{"female", "male", "other", "undisclosed"}},
		{key: "marital_status", kind: cEnum, label: "your marital status", enum: []string{"single", "married", "divorced", "widowed"}},
		{key: "nationality", kind: cText, label: "your nationality", req: true, max: 60},
		{key: "mobile", kind: cMobile, label: "your mobile number", req: true},
		{key: "photo_file", kind: cFile, label: "your photo", req: true, image: true},
	}
	entryFields = map[string][]cField{
		"identity": {
			{key: "document_type", kind: cEnum, label: "the ID type", req: true, option: "document_types"},
			{key: "doc_number", kind: cText, label: "the ID number", req: true, max: 30, trimAll: true},
			{key: "name", kind: cText, label: "your name as printed on the card", req: true, max: 255},
			{key: "father_name", kind: cText, label: "your father's name as printed on the card", req: true, max: 255},
			{key: "dob", kind: cDate, label: "your date of birth as printed on the card", req: true, past: true},
			{key: "front_file", kind: cFile, label: "a photo of the front", req: true},
			{key: "back_file", kind: cFile, label: "a photo of the back"},
		},
		"address": {
			{key: "current_address", kind: cText, label: "the address", req: true, min: 10, max: 300},
			{key: "state_id", kind: cRef, label: "the state", req: true, ref: "states"},
			{key: "district_id", kind: cRef, label: "the district", req: true, ref: "districts"},
			{key: "pincode", kind: cPincode, label: "the PIN code", req: true},
			{key: "landmark", kind: cText, label: "a landmark", max: 255},
			{key: "residing_from", kind: cMonth, label: "the month you moved in", req: true, noFut: true},
			{key: "residing_to", kind: cMonth, label: "the month you moved out", noFut: true},
			{key: "proof_file", kind: cFile, label: "an address proof"},
		},
		"education": {
			{key: "course_level", kind: cEnum, label: "the course level", req: true, option: "course_levels"},
			{key: "course_name", kind: cText, label: "the course name", req: true, max: 255},
			{key: "college_name", kind: cText, label: "the college name", req: true, max: 255},
			{key: "institute", kind: cText, label: "the university or board", req: true, max: 255},
			{key: "enrollment_number", kind: cText, label: "the enrollment number", max: 100},
			{key: "passing_year", kind: cYear, label: "the passing year", req: true},
			{key: "course_status", kind: cEnum, label: "whether the course is completed", req: true, enum: []string{"completed", "pursuing"}},
			{key: "cgpa", kind: cText, label: "your grade", max: 20},
			{key: "degree_file", kind: cFile, label: "your degree or certificate", req: true},
			{key: "marksheet_file", kind: cFile, label: "your marksheet"},
		},
		"employment": {
			{key: "company_name", kind: cText, label: "the company name", req: true, max: 255},
			{key: "employee_code", kind: cText, label: "your employee ID", max: 100},
			{key: "designation", kind: cText, label: "your designation", req: true, max: 150},
			{key: "employment_type", kind: cEnum, label: "the employment type", req: true, enum: []string{"full_time", "part_time", "contract", "intern"}},
			{key: "joining_date", kind: cDate, label: "your joining date", req: true, noFut: true},
			{key: "last_date", kind: cDate, label: "your last day", noFut: true},
			{key: "is_current", kind: cBool},
			{key: "hr_name", kind: cText, label: "the HR contact's name", max: 255},
			{key: "hr_email", kind: cEmail, label: "the HR contact's email"},
			{key: "hr_number", kind: cPhone, label: "the HR contact's number"},
			{key: "appointment_letter_file", kind: cFile, label: "your appointment or offer letter", req: true},
			{key: "resignation_letter_file", kind: cFile, label: "your relieving letter"},
			{key: "payslips", kind: cFiles, label: "your payslips", max: 6},
		},
		"reference": {
			{key: "reference_name", kind: cText, label: "the reference's name", req: true, max: 255},
			{key: "association_with_reference", kind: cEnum, label: "how you know them", req: true, enum: []string{"manager", "colleague", "hr", "client", "professor"}},
			{key: "reference_company_name", kind: cText, label: "their company", req: true, max: 255},
			{key: "reference_number", kind: cMobile, label: "their mobile number", req: true},
			{key: "reference_email", kind: cEmail, label: "their email", req: true},
			{key: "known_since", kind: cText, label: "how long you've known them", max: 100},
		},
	}

	mobilePattern  = regexp.MustCompile(`^[6-9][0-9]{9}$`)
	phonePattern   = regexp.MustCompile(`^[0-9]{10}$`)
	pincodePattern = regexp.MustCompile(`^[0-9]{6}$`)
	emailPattern   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	docNumberRules = map[string]struct {
		re  *regexp.Regexp
		msg string
	}{
		"aadhaar":  {regexp.MustCompile(`^[0-9]{12}$`), "An Aadhaar number has 12 digits."},
		"pan":      {regexp.MustCompile(`^[A-Z]{5}[0-9]{4}[A-Z]$`), "Enter the PAN as printed, e.g. ABCDE1234F."},
		"passport": {regexp.MustCompile(`^[A-Z][0-9]{7}$`), "Enter the passport number as printed, e.g. K1234567."},
		"dl":       {regexp.MustCompile(`^[A-Z]{2}[0-9]{13}$`), "Enter the licence number: state code and 13 digits, e.g. MH1420110062821."},
	}
)

const (
	monthFormat = "01-2006"
	msgDate     = "Enter a date as DD-MM-YYYY."
)

// stepCheck validates one step. Files and relations are checked against the
// database in check(), after the shape is known.
type stepCheck struct {
	step     formStep
	complete bool
	errs     map[string]string
	files    map[string]fileRef // path -> where it is used
	refs     []refUse
	now      time.Time
}

type fileRef struct {
	field string
	image bool
}

type refUse struct {
	field, table string
	id           int32
	stateID      int32 // districts: the state it must belong to (0 = not given)
}

func newStepCheck(step formStep, complete bool) *stepCheck {
	return &stepCheck{step: step, complete: complete, errs: map[string]string{}, files: map[string]fileRef{}, now: time.Now()}
}

func (c *stepCheck) fail(field, msg string) {
	if _, ok := c.errs[field]; !ok {
		c.errs[field] = msg
	}
}

// fields validates the fields of one object (the personal step, or one entry)
// and returns the normalised values. prefix is "" or "entries.<i>.".
func (c *stepCheck) fields(prefix string, defs []cField, in map[string]any) map[string]any {
	out := map[string]any{}
	for _, f := range defs {
		path := prefix + f.key
		v := c.field(path, f, in[f.key])
		if v == nil && c.complete && f.req {
			c.fail(path, requiredMsg(f))
		}
		if v == nil && f.kind == cBool {
			v = false
		}
		if v == nil && f.kind == cFiles {
			v = []string{}
		}
		out[f.key] = v
	}
	return out
}

func requiredMsg(f cField) string {
	switch f.kind {
	case cEnum, cRef:
		return "Choose " + f.label + "."
	case cFile, cFiles:
		return "Add " + f.label + "."
	}
	return "Enter " + f.label + "."
}

// field returns the normalised value, or nil when empty or invalid (invalid
// values also record an error).
func (c *stepCheck) field(path string, f cField, raw any) any {
	if raw == nil {
		return nil
	}
	switch f.kind {
	case cBool:
		b, ok := raw.(bool)
		if !ok {
			c.fail(path, "Choose yes or no.")
			return nil
		}
		return b
	case cYear:
		n, ok := jsonInt(raw)
		if s, isStr := raw.(string); isStr && strings.TrimSpace(s) == "" {
			return nil
		}
		hi := c.now.Year() + 6
		if !ok || n < 1950 || n > int64(hi) {
			c.fail(path, fmt.Sprintf("Enter a year from 1950 to %d.", hi))
			return nil
		}
		return n
	case cRef:
		n, ok := jsonInt(raw)
		if s, isStr := raw.(string); isStr && strings.TrimSpace(s) == "" {
			return nil
		}
		if !ok || n <= 0 || n > math.MaxInt32 {
			c.fail(path, "Choose "+f.label+" from the list.")
			return nil
		}
		return n
	case cFiles:
		list, ok := raw.([]any)
		if !ok {
			c.fail(path, "Upload the files again.")
			return nil
		}
		if len(list) > f.max {
			c.fail(path, fmt.Sprintf("Add at most %d files.", f.max))
			return nil
		}
		paths := []string{}
		for _, item := range list {
			s, ok := item.(string)
			if !ok || !filePathPattern.MatchString(s) {
				c.fail(path, "Upload the files again.")
				return nil
			}
			paths = append(paths, s)
			c.files[s] = fileRef{field: path}
		}
		if len(paths) == 0 {
			return nil
		}
		return paths
	}

	// The rest arrive as strings (a mobile number may come as a number).
	var s string
	switch t := raw.(type) {
	case string:
		s = strings.TrimSpace(t)
	case json.Number:
		s = t.String()
	default:
		c.fail(path, "Enter "+f.label+".")
		return nil
	}
	if f.trimAll {
		s = strings.ToUpper(strings.Join(strings.Fields(s), ""))
	}
	if s == "" {
		return nil
	}
	switch f.kind {
	case cText:
		n := len([]rune(s))
		if n < f.min {
			c.fail(path, fmt.Sprintf("Enter at least %d characters.", f.min))
			return nil
		}
		if f.max > 0 && n > f.max {
			c.fail(path, fmt.Sprintf("Keep this to %d characters or fewer.", f.max))
			return nil
		}
	case cEnum:
		allowed := f.enum
		if f.option != "" {
			allowed = c.step.strings(f.option)
		}
		if !slices.Contains(allowed, s) {
			c.fail(path, "Choose "+f.label+" from the list.")
			return nil
		}
	case cDate:
		t, err := time.Parse(requests.DateFormat, s)
		if err != nil {
			c.fail(path, msgDate)
			return nil
		}
		today := c.now.Truncate(24 * time.Hour)
		if f.past && !t.Before(today) {
			c.fail(path, "This date must be in the past.")
			return nil
		}
		if f.noFut && t.After(c.now) {
			c.fail(path, "This date can't be in the future.")
			return nil
		}
	case cMonth:
		t, err := time.Parse(monthFormat, s)
		if err != nil {
			c.fail(path, "Enter a month as MM-YYYY.")
			return nil
		}
		if f.noFut && t.After(c.now) {
			c.fail(path, "This month can't be in the future.")
			return nil
		}
	case cMobile:
		s = strings.TrimPrefix(strings.ReplaceAll(s, " ", ""), "+91")
		if !mobilePattern.MatchString(s) {
			c.fail(path, "Enter a 10-digit mobile number starting with 6, 7, 8 or 9.")
			return nil
		}
	case cPhone:
		s = strings.ReplaceAll(s, " ", "")
		if !phonePattern.MatchString(s) {
			c.fail(path, "Enter a 10-digit number.")
			return nil
		}
	case cEmail:
		if len(s) > 255 || !emailPattern.MatchString(s) {
			c.fail(path, "Enter a valid email.")
			return nil
		}
	case cPincode:
		if !pincodePattern.MatchString(s) {
			c.fail(path, "A PIN code has 6 digits.")
			return nil
		}
	case cFile:
		if !filePathPattern.MatchString(s) {
			c.fail(path, "Upload this file again.")
			return nil
		}
		c.files[s] = fileRef{field: path, image: f.image}
	}
	return s
}

func jsonInt(raw any) (int64, bool) {
	switch t := raw.(type) {
	case json.Number:
		n, err := t.Int64()
		return n, err == nil
	case string:
		var n int64
		_, err := fmt.Sscanf(strings.TrimSpace(t), "%d", &n)
		return n, err == nil
	}
	return 0, false
}

// entries validates data.entries: their count (when complete), each entry's
// fields, and their ids against the stored entries (existing ids are kept,
// null gets a new one).
func (c *stepCheck) entries(data map[string]any, stored map[int64]bool, nextID int64) []map[string]any {
	raw, present := data["entries"]
	list, ok := raw.([]any)
	if present && raw != nil && !ok {
		c.fail("entries", "Something went wrong with this step. Reload the page and try again.")
		return nil
	}
	if len(list) > max(c.step.Max, 1) || len(list) > maxFormEntries {
		c.fail("entries", fmt.Sprintf("Add at most %d.", c.step.Max))
		return nil
	}
	out := make([]map[string]any, 0, len(list))
	seen := map[int64]bool{}
	for i, item := range list {
		prefix := fmt.Sprintf("entries.%d.", i)
		obj, ok := item.(map[string]any)
		if !ok {
			c.fail(prefix[:len(prefix)-1], "Something went wrong with this entry. Remove it and add it again.")
			continue
		}
		entry := c.fields(prefix, entryFields[c.step.Key], obj)
		var id int64
		if v, has := obj["id"]; has && v != nil {
			n, ok := jsonInt(v)
			if !ok || !stored[n] || seen[n] {
				c.fail(prefix+"id", "This entry was changed somewhere else. Reload the page.")
				continue
			}
			id = n
		} else {
			id = nextID
			nextID++
		}
		seen[id] = true
		entry["id"] = id
		out = append(out, entry)
	}
	return out
}

func (c *stepCheck) countEntries(n int, noun string) {
	if !c.complete {
		return
	}
	s := c.step
	switch {
	case s.Min == s.Max && n != s.Min:
		c.fail("entries", fmt.Sprintf("Add %d %s.", s.Min, plural(noun, s.Min)))
	case n < s.Min:
		c.fail("entries", fmt.Sprintf("Add at least %d %s.", s.Min, plural(noun, s.Min)))
	case n > s.Max:
		c.fail("entries", fmt.Sprintf("Add at most %d %s.", s.Max, plural(noun, s.Max)))
	}
}

func plural(noun string, n int) string {
	if n == 1 {
		return noun
	}
	if strings.HasSuffix(noun, "s") {
		return noun + "es"
	}
	return noun + "s"
}

var stepNouns = map[string]string{
	"identity":   "ID",
	"address":    "address",
	"education":  "qualification",
	"employment": "employer",
	"reference":  "reference",
}

// validate checks a step's data and returns what to store.
func (c *stepCheck) validate(data map[string]any, stored map[string]any) map[string]any {
	if c.step.Key == stepPersonal {
		return c.fields("", personalFields, data)
	}

	ids, nextID := storedEntryIDs(stored)
	out := map[string]any{}
	if c.step.Key == "employment" {
		has, present := data["has_experience"]
		b, ok := has.(bool)
		switch {
		case present && has != nil && !ok:
			c.fail("has_experience", "Choose yes or no.")
		case !present || has == nil:
			if c.complete {
				c.fail("has_experience", "Tell us whether you have worked before.")
			}
			b = true
		case !b && !c.step.flag("allow_fresher"):
			c.fail("has_experience", "Add your previous employers.")
		}
		out["has_experience"] = b
		if present && ok && !b {
			out["entries"] = []map[string]any{}
			return out
		}
	}

	entries := c.entries(data, ids, nextID)
	out["entries"] = entries
	c.countEntries(len(entries), stepNouns[c.step.Key])

	switch c.step.Key {
	case "identity":
		c.identity(entries)
	case "address":
		c.address(entries)
	case "employment":
		c.employment(entries)
	}
	return out
}

func (c *stepCheck) identity(entries []map[string]any) {
	seen := map[string]bool{}
	backRequired := c.step.strings("back_photo_required_for")
	for i, e := range entries {
		p := fmt.Sprintf("entries.%d.", i)
		t, _ := e["document_type"].(string)
		if num, ok := e["doc_number"].(string); ok && t != "" {
			if rule, known := docNumberRules[t]; known && !rule.re.MatchString(num) {
				c.fail(p+"doc_number", rule.msg)
			}
		}
		if !c.complete || t == "" {
			continue
		}
		if seen[t] {
			c.fail(p+"document_type", "You've already added this ID. Choose another.")
		}
		seen[t] = true
		if slices.Contains(backRequired, t) && e["back_file"] == nil {
			c.fail(p+"back_file", "Add a photo of the back.")
		}
	}
	if !c.complete {
		return
	}
	for _, t := range c.step.strings("required_document_types") {
		if !seen[t] {
			c.fail("entries", "Add your "+docLabel(t)+".")
			break
		}
	}
}

func docLabel(t string) string {
	switch t {
	case "aadhaar":
		return "Aadhaar card"
	case "pan":
		return "PAN card"
	case "passport":
		return "passport"
	case "dl":
		return "driving licence"
	}
	return t
}

func (c *stepCheck) address(entries []map[string]any) {
	for i, e := range entries {
		p := fmt.Sprintf("entries.%d.", i)
		if c.complete && c.step.flag("proof_required") && e["proof_file"] == nil {
			c.fail(p+"proof_file", "Add an address proof.")
		}
		if c.complete && i > 0 && e["residing_to"] == nil {
			c.fail(p+"residing_to", "Enter the month you moved out.")
		}
		from, _ := e["residing_from"].(string)
		to, _ := e["residing_to"].(string)
		if from != "" && to != "" {
			f, _ := time.Parse(monthFormat, from)
			t, _ := time.Parse(monthFormat, to)
			if t.Before(f) {
				c.fail(p+"residing_to", "You can't move out before you moved in.")
			}
		}
		if st, ok := e["state_id"].(int64); ok {
			c.refs = append(c.refs, refUse{field: p + "state_id", table: "states", id: int32(st)})
			if d, ok := e["district_id"].(int64); ok {
				c.refs = append(c.refs, refUse{field: p + "district_id", table: "districts", id: int32(d), stateID: int32(st)})
			}
		} else if d, ok := e["district_id"].(int64); ok {
			c.refs = append(c.refs, refUse{field: p + "district_id", table: "districts", id: int32(d)})
		}
	}
}

func (c *stepCheck) employment(entries []map[string]any) {
	current := 0
	for i, e := range entries {
		p := fmt.Sprintf("entries.%d.", i)
		isCurrent, _ := e["is_current"].(bool)
		if isCurrent {
			current++
			if current > 1 {
				c.fail(p+"is_current", "Only one job can be your current one.")
			}
			e["last_date"] = nil
		} else if c.complete && e["last_date"] == nil {
			c.fail(p+"last_date", "Enter your last day.")
		}
		join, _ := e["joining_date"].(string)
		last, _ := e["last_date"].(string)
		if join != "" && last != "" {
			j, _ := time.Parse(requests.DateFormat, join)
			l, _ := time.Parse(requests.DateFormat, last)
			if l.Before(j) {
				c.fail(p+"last_date", "Your last day can't be before your joining date.")
			}
		}
		if c.complete && c.step.flag("payslips_required") {
			if list, _ := e["payslips"].([]string); len(list) == 0 {
				c.fail(p+"payslips", "Add your payslips.")
			}
		}
	}
}

// storedEntryIDs reads the ids of a stored step's entries and the next free id.
func storedEntryIDs(stored map[string]any) (map[int64]bool, int64) {
	ids := map[int64]bool{}
	next := int64(1)
	list, _ := stored["entries"].([]any)
	for _, item := range list {
		obj, _ := item.(map[string]any)
		if n, ok := jsonInt(obj["id"]); ok {
			ids[n] = true
			next = max(next, n+1)
		}
	}
	return ids, next
}

// rowReader is a pool or a transaction.
type rowReader interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// check runs the database checks: every file was uploaded by this candidate
// (photos must be images), and states and districts exist and match.
func (c *stepCheck) check(ctx context.Context, q *db.Queries, conn rowReader, employeeID int32) error {
	if len(c.files) > 0 {
		paths := make([]string, 0, len(c.files))
		for p := range c.files {
			paths = append(paths, p)
		}
		rows, err := q.ListCandidateUploadsByPaths(ctx, db.ListCandidateUploadsByPathsParams{EmployeeID: employeeID, Paths: paths})
		if err != nil {
			return err
		}
		found := map[string]db.CandidateUpload{}
		for _, r := range rows {
			found[r.Path] = r
		}
		for p, use := range c.files {
			up, ok := found[p]
			switch {
			case !ok:
				c.fail(use.field, "Upload this file again.")
			case use.image && !strings.HasPrefix(up.ContentType, "image/"):
				c.fail(use.field, "Upload a photo: JPG, PNG, WebP or GIF.")
			}
		}
	}
	for _, r := range c.refs {
		var ok bool
		var err error
		switch {
		case r.table == "districts" && r.stateID != 0:
			ok, err = q.DistrictInState(ctx, db.DistrictInStateParams{ID: r.id, StateID: r.stateID})
		default:
			err = conn.QueryRow(ctx, fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1 AND deleted_at IS NULL AND is_active)", r.table), r.id).Scan(&ok)
		}
		if err != nil {
			return err
		}
		if !ok {
			if r.table == "districts" && r.stateID != 0 {
				c.fail(r.field, "Choose a district in the selected state.")
			} else {
				c.fail(r.field, "Choose an option from the list.")
			}
		}
	}
	return nil
}
