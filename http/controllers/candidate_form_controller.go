package controllers

// Public candidate form API: /api/public/invites/{token}/...
// The token in the path is the only credential. Contract:
// invite_form/docs/candidate-api-contract.md.

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/middleware"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

const (
	inviteOpen      = "open"
	inviteSubmitted = "submitted"
	inviteExpired   = "expired"

	stepNotStarted = "not_started"
	stepDraft      = "draft"
	stepComplete   = "complete"

	msgInvalidLink = "This link isn't valid."
)

var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`)

// newInviteToken returns a random URL-safe token (32 bytes) and its stored hash.
func newInviteToken() (token, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, hashInviteToken(token), nil
}

func hashInviteToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// inviteState is open, submitted or expired (an open invite past expires_at).
func inviteState(inv db.CandidateInvite, now time.Time) string {
	switch {
	case inv.Status == inviteSubmitted:
		return inviteSubmitted
	case inv.Status == inviteOpen && inv.ExpiresAt.Valid && now.After(inv.ExpiresAt.Time):
		return inviteExpired
	}
	return inv.Status
}

type CandidateFormController struct {
	base
	uploads *UploadController
	perToken,
	misses,
	uploadsPerToken *middleware.RateLimiter
}

func NewCandidateFormController(pool *pgxpool.Pool, q *db.Queries, uploads *UploadController) *CandidateFormController {
	return &CandidateFormController{
		base:            newBase(pool, q),
		uploads:         uploads,
		perToken:        middleware.NewRateLimiter(60, time.Minute),
		misses:          middleware.NewRateLimiter(20, time.Minute),
		uploadsPerToken: middleware.NewRateLimiter(30, time.Hour),
	}
}

// inviteCtx is what every handler needs about the invite a token opens.
type inviteCtx struct {
	invite   db.CandidateInvite
	employee db.Employee
	steps    []formStep
	state    string
}

// load resolves the token. Unknown, malformed and replaced tokens get the same 404.
func (c *CandidateFormController) load(w http.ResponseWriter, r *http.Request) (*inviteCtx, bool) {
	ip := middleware.ClientIP(r)
	if c.misses.Blocked(ip) {
		tooMany(w)
		return nil, false
	}
	token := r.PathValue("token")
	hash := hashInviteToken(token)
	notFound := func() (*inviteCtx, bool) {
		c.misses.Allow(ip)
		utils.Error(w, http.StatusNotFound, msgInvalidLink)
		return nil, false
	}
	if !tokenPattern.MatchString(token) {
		return notFound()
	}
	if !c.perToken.Allow(hash) {
		tooMany(w)
		return nil, false
	}
	inv, err := c.q.GetCandidateInviteByTokenHash(r.Context(), hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound()
	}
	if err != nil {
		serverError(w, "load invite", err)
		return nil, false
	}
	emp, err := c.q.GetEmployeeByID(r.Context(), inv.EmployeeID)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound()
	}
	if err != nil {
		serverError(w, "load invite employee", err)
		return nil, false
	}
	var settings []byte
	if emp.LotID.Valid {
		lot, err := c.q.GetLotByIDWithTrashed(r.Context(), emp.LotID.Int32)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			serverError(w, "load invite lot", err)
			return nil, false
		}
		settings = lot.Settings
	}
	steps, err := formSteps(settings)
	if err != nil {
		serverError(w, "invite steps", err)
		return nil, false
	}
	return &inviteCtx{invite: inv, employee: emp, steps: steps, state: inviteState(inv, time.Now())}, true
}

// writable rejects writes to a submitted (409) or expired (410) invite.
func writable(w http.ResponseWriter, ic *inviteCtx) bool {
	switch ic.state {
	case inviteSubmitted:
		utils.Error(w, http.StatusConflict, "This form has already been submitted.")
		return false
	case inviteExpired:
		utils.Error(w, http.StatusGone, "This link has expired. Ask your HR contact to send a new one.")
		return false
	}
	return true
}

func tooMany(w http.ResponseWriter) {
	utils.Error(w, http.StatusTooManyRequests, "Too many requests. Wait a minute and try again.")
}

// formStepKey reads {step}: a step of this invite other than review, else a 400.
func formStepKey(w http.ResponseWriter, r *http.Request, ic *inviteCtx) (formStep, bool) {
	key := r.PathValue("step")
	step, ok := findStep(ic.steps, key)
	if !ok || key == stepReview {
		utils.Error(w, http.StatusBadRequest, "Unknown step.")
		return formStep{}, false
	}
	return step, true
}

func (c *CandidateFormController) audit(r *http.Request, ic *inviteCtx, action, step string) {
	err := c.q.CreateCandidateInviteEvent(r.Context(), db.CreateCandidateInviteEventParams{
		InviteID:  ic.invite.ID,
		Action:    action,
		Step:      pgtype.Text{String: step, Valid: step != ""},
		Ip:        pgtype.Text{String: middleware.ClientIP(r), Valid: true},
		UserAgent: pgtype.Text{String: r.UserAgent(), Valid: r.UserAgent() != ""},
	})
	if err != nil {
		serverError(nopWriter{}, "invite audit", err)
	}
}

// nopWriter lets serverError log without a response (the response is already written).
type nopWriter struct{}

func (nopWriter) Header() http.Header         { return http.Header{} }
func (nopWriter) Write(b []byte) (int, error) { return len(b), nil }
func (nopWriter) WriteHeader(int)             {}

// ---------- 1. config ----------

type inviteInfo struct {
	Status      string  `json:"status"`
	SentOn      string  `json:"sent_on"`
	ExpiresOn   string  `json:"expires_on"`
	SubmittedAt *string `json:"submitted_at"`
	Reference   *string `json:"reference"`
}

type candidateInfo struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Gender      *string `json:"gender"`
	DateOfBirth *string `json:"date_of_birth"`
	Email       string  `json:"email"`
	Mobile      *string `json:"mobile"`
	Designation *string `json:"designation"`
}

type companyInfo struct {
	ID      int32   `json:"id"`
	Name    string  `json:"name"`
	LogoURL *string `json:"logo_url"`
}

type hrContact struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type formConfig struct {
	Invite      inviteInfo        `json:"invite"`
	Candidate   candidateInfo     `json:"candidate"`
	Company     companyInfo       `json:"company"`
	Lot         *resources.IDName `json:"lot"`
	HRContact   *hrContact        `json:"hr_contact"`
	Steps       []formStep        `json:"steps"`
	Progress    formProgress      `json:"progress"`
	UploadRules uploadRules       `json:"upload_rules"`
}

type formProgress struct {
	CompletedSteps []string `json:"completed_steps"`
	LastSavedAt    *string  `json:"last_saved_at"`
}

type uploadRules struct {
	MaxMB int      `json:"max_mb"`
	Types []string `json:"types"`
}

func dateOf(t pgtype.Timestamp) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(requests.DateFormat)
}

// Config GET /api/public/invites/{token}
func (c *CandidateFormController) Config(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	e := ic.employee
	cfg := formConfig{
		Invite: inviteInfo{
			Status:      ic.state,
			SentOn:      dateOf(ic.invite.SentAt),
			ExpiresOn:   dateOf(ic.invite.ExpiresAt),
			SubmittedAt: resources.NullableTimestamp(ic.invite.SubmittedAt),
			Reference:   resources.Text(ic.invite.Reference),
		},
		Candidate: candidateInfo{
			FirstName:   e.FirstName,
			LastName:    resources.Text(e.LastName),
			Gender:      resources.Text(e.Gender),
			DateOfBirth: resources.Date(e.DateOfBirth),
			Email:       e.Email,
			Mobile:      resources.Text(e.Mobile),
		},
		Steps:       ic.steps,
		Progress:    formProgress{CompletedSteps: []string{}},
		UploadRules: uploadRules{MaxMB: int(c.uploads.maxBytes >> 20), Types: uploadTypeList()},
	}
	company, err := c.q.GetCompanyByIDWithTrashed(ctx, e.CompanyID)
	if err != nil {
		serverError(w, "invite company", err)
		return
	}
	cfg.Company = companyInfo{ID: company.ID, Name: company.Name}
	if e.LotID.Valid {
		if name, err := lotName(c.q)(ctx, e.LotID.Int32); err == nil {
			cfg.Lot = &resources.IDName{ID: e.LotID.Int32, Name: name}
		}
	}
	if hr, err := c.q.GetCompanyHRContact(ctx, e.CompanyID); err == nil {
		cfg.HRContact = &hrContact{Name: hr.Name, Email: hr.Email.String}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		serverError(w, "invite hr contact", err)
		return
	}
	saved, err := c.q.ListCandidateFormSteps(ctx, e.ID)
	if err != nil {
		serverError(w, "invite progress", err)
		return
	}
	var last pgtype.Timestamp
	for _, s := range saved {
		if _, onForm := findStep(ic.steps, s.Step); !onForm {
			continue
		}
		if s.Status == stepComplete {
			cfg.Progress.CompletedSteps = append(cfg.Progress.CompletedSteps, s.Step)
		}
		if !last.Valid || s.SavedAt.Time.After(last.Time) {
			last = s.SavedAt
		}
	}
	cfg.Progress.LastSavedAt = resources.NullableTimestamp(last)
	utils.Success(w, http.StatusOK, "Invite loaded", cfg)
}

func uploadTypeList() []string {
	return []string{"image/jpeg", "image/png", "image/webp", "image/gif", "application/pdf"}
}

// ---------- 2. lookups ----------

type idName struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

// States GET /api/public/invites/{token}/lookups/states
func (c *CandidateFormController) States(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.load(w, r); !ok {
		return
	}
	rows, err := c.q.LookupStates(r.Context())
	if err != nil {
		serverError(w, "lookup states", err)
		return
	}
	utils.Success(w, http.StatusOK, "States", mapSlice(rows, func(s db.LookupStatesRow) idName { return idName{s.ID, s.Name} }))
}

// Districts GET /api/public/invites/{token}/lookups/districts?state_id=
func (c *CandidateFormController) Districts(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.load(w, r); !ok {
		return
	}
	stateID, err := strconv.ParseInt(r.URL.Query().Get("state_id"), 10, 32)
	if err != nil || stateID <= 0 {
		utils.ValidationError(w, map[string]string{"state_id": "Choose a state first."})
		return
	}
	rows, err := c.q.LookupDistricts(r.Context(), int32(stateID))
	if err != nil {
		serverError(w, "lookup districts", err)
		return
	}
	utils.Success(w, http.StatusOK, "Districts", mapSlice(rows, func(d db.LookupDistrictsRow) idName { return idName{d.ID, d.Name} }))
}

// Countries GET /api/public/invites/{token}/lookups/countries
func (c *CandidateFormController) Countries(w http.ResponseWriter, r *http.Request) {
	if _, ok := c.load(w, r); !ok {
		return
	}
	rows, err := c.q.LookupCountries(r.Context())
	if err != nil {
		serverError(w, "lookup countries", err)
		return
	}
	utils.Success(w, http.StatusOK, "Countries", mapSlice(rows, func(d db.LookupCountriesRow) idName { return idName{d.ID, d.Name} }))
}

// ---------- 3. steps ----------

type stepOut struct {
	Step    string  `json:"step"`
	Status  string  `json:"status"`
	SavedAt *string `json:"saved_at"`
	Data    any     `json:"data"`
}

// Steps GET /api/public/invites/{token}/steps
func (c *CandidateFormController) Steps(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok {
		return
	}
	out, err := formStepsOut(r.Context(), c.q, c.pool, ic.employee.ID, ic.steps)
	if err != nil {
		serverError(w, "list steps", err)
		return
	}
	utils.Success(w, http.StatusOK, "Steps", out)
}

// formStepsOut is every step of the form but review, saved or not.
func formStepsOut(ctx context.Context, q *db.Queries, conn rowQuerier, employeeID int32, steps []formStep) ([]stepOut, error) {
	saved, err := q.ListCandidateFormSteps(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	byKey := map[string]db.CandidateFormStep{}
	for _, s := range saved {
		byKey[s.Step] = s
	}
	out := []stepOut{}
	for _, st := range steps {
		if st.Key == stepReview {
			continue
		}
		row, ok := byKey[st.Key]
		if !ok {
			out = append(out, stepOut{Step: st.Key, Status: stepNotStarted})
			continue
		}
		so, err := expandStep(ctx, q, conn, employeeID, row)
		if err != nil {
			return nil, err
		}
		out = append(out, so)
	}
	return out, nil
}

// Step GET /api/public/invites/{token}/steps/{step}
func (c *CandidateFormController) Step(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok {
		return
	}
	step, ok := formStepKey(w, r, ic)
	if !ok {
		return
	}
	row, err := c.q.GetCandidateFormStep(r.Context(), db.GetCandidateFormStepParams{EmployeeID: ic.employee.ID, Step: step.Key})
	if errors.Is(err, pgx.ErrNoRows) {
		utils.Success(w, http.StatusOK, "Step", stepOut{Step: step.Key, Status: stepNotStarted})
		return
	}
	if err != nil {
		serverError(w, "get step", err)
		return
	}
	out, err := expandStep(r.Context(), c.q, c.pool, ic.employee.ID, row)
	if err != nil {
		serverError(w, "get step", err)
		return
	}
	utils.Success(w, http.StatusOK, "Step", out)
}

type saveStepRequest struct {
	Complete *bool           `json:"complete"`
	Data     json.RawMessage `json:"data"`
}

// SaveStep PUT /api/public/invites/{token}/steps/{step} — replaces the whole step.
func (c *CandidateFormController) SaveStep(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok {
		return
	}
	step, ok := formStepKey(w, r, ic)
	if !ok || !writable(w, ic) {
		return
	}
	var req saveStepRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	data, err := decodeObject(req.Data)
	if err != nil || req.Complete == nil {
		utils.Error(w, http.StatusBadRequest, "Send complete (true or false) and data (an object).")
		return
	}
	ctx := r.Context()
	stored := map[string]any{}
	prev, err := c.q.GetCandidateFormStep(ctx, db.GetCandidateFormStepParams{EmployeeID: ic.employee.ID, Step: step.Key})
	if err == nil {
		stored, _ = decodeObject(prev.Data)
	} else if !errors.Is(err, pgx.ErrNoRows) {
		serverError(w, "save step", err)
		return
	}

	check := newStepCheck(step, *req.Complete)
	clean := check.validate(data, stored)
	if err := check.check(ctx, c.q, c.pool, ic.employee.ID); err != nil {
		serverError(w, "save step", err)
		return
	}
	if len(check.errs) > 0 {
		fieldsNeedAttention(w, check.errs)
		return
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		serverError(w, "save step", err)
		return
	}
	status := stepDraft
	if *req.Complete {
		status = stepComplete
	}
	row, err := c.q.UpsertCandidateFormStep(ctx, db.UpsertCandidateFormStepParams{
		EmployeeID: ic.employee.ID,
		Step:       step.Key,
		Status:     status,
		Data:       raw,
		InviteID:   pgtype.Int4{Int32: ic.invite.ID, Valid: true},
	})
	if err != nil {
		serverError(w, "save step", err)
		return
	}
	c.audit(r, ic, "step_saved", step.Key)
	out, err := expandStep(ctx, c.q, c.pool, ic.employee.ID, row)
	if err != nil {
		serverError(w, "save step", err)
		return
	}
	utils.Success(w, http.StatusOK, "Step saved", out)
}

func fieldsNeedAttention(w http.ResponseWriter, errs map[string]string) {
	utils.WriteJSON(w, http.StatusUnprocessableEntity, utils.Response{Success: false, Message: "Some fields need attention.", Errors: errs})
}

// decodeObject reads a JSON object keeping numbers as json.Number.
func decodeObject(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		return nil, errors.New("not an object")
	}
	return m, nil
}

// expandStep is a stored step as the API returns it: file paths become upload
// objects, and state_id / district_id get state / district {id, name}.
func expandStep(ctx context.Context, q *db.Queries, conn rowQuerier, employeeID int32, row db.CandidateFormStep) (stepOut, error) {
	out := stepOut{Step: row.Step, Status: row.Status, SavedAt: resources.NullableTimestamp(row.SavedAt)}
	data, err := decodeObject(row.Data)
	if err != nil {
		return out, err
	}
	var objects []map[string]any
	var defs []cField
	if row.Step == stepPersonal {
		objects, defs = []map[string]any{data}, personalFields
	} else {
		defs = entryFields[row.Step]
		list, _ := data["entries"].([]any)
		for _, item := range list {
			if obj, ok := item.(map[string]any); ok {
				objects = append(objects, obj)
			}
		}
	}

	// Files.
	paths := []string{}
	for _, obj := range objects {
		for _, f := range defs {
			switch f.kind {
			case cFile:
				if s, ok := obj[f.key].(string); ok {
					paths = append(paths, s)
				}
			case cFiles:
				list, _ := obj[f.key].([]any)
				for _, p := range list {
					if s, ok := p.(string); ok {
						paths = append(paths, s)
					}
				}
			}
		}
	}
	files := map[string]uploadResource{}
	if len(paths) > 0 {
		rows, err := q.ListCandidateUploadsByPaths(ctx, db.ListCandidateUploadsByPathsParams{EmployeeID: employeeID, Paths: paths})
		if err != nil {
			return out, err
		}
		for _, u := range rows {
			files[u.Path] = uploadResource{Path: u.Path, Name: u.Name, Size: u.Size, ContentType: u.ContentType}
		}
	}
	fileOf := func(p string) any {
		if f, ok := files[p]; ok {
			return f
		}
		return uploadResource{Path: p}
	}

	// Relations.
	refIDs := map[string]map[int32]bool{}
	for _, obj := range objects {
		for _, f := range defs {
			if f.kind != cRef {
				continue
			}
			if n, ok := jsonInt(obj[f.key]); ok {
				if refIDs[f.ref] == nil {
					refIDs[f.ref] = map[int32]bool{}
				}
				refIDs[f.ref][int32(n)] = true
			}
		}
	}
	names, err := refNames(ctx, conn, refIDs)
	if err != nil {
		return out, err
	}

	for _, obj := range objects {
		for _, f := range defs {
			switch f.kind {
			case cFile:
				if s, ok := obj[f.key].(string); ok {
					obj[f.key] = fileOf(s)
				}
			case cFiles:
				list, _ := obj[f.key].([]any)
				expanded := make([]any, 0, len(list))
				for _, p := range list {
					if s, ok := p.(string); ok {
						expanded = append(expanded, fileOf(s))
					}
				}
				obj[f.key] = expanded
			case cRef:
				name := f.key[:len(f.key)-3]
				obj[name] = nil
				if n, ok := jsonInt(obj[f.key]); ok {
					obj[name] = resources.IDName{ID: int32(n), Name: names[f.ref][int32(n)]}
				}
			}
		}
	}
	out.Data = data
	return out, nil
}

// ---------- 5. uploads ----------

// Upload POST /api/public/invites/{token}/uploads — multipart, one field "file".
func (c *CandidateFormController) Upload(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok || !writable(w, ic) {
		return
	}
	if !c.uploadsPerToken.Allow(ic.invite.TokenHash) {
		tooMany(w)
		return
	}
	res, uerr := c.uploads.receive(w, r)
	if uerr != nil {
		switch uerr.kind {
		case "too_big":
			utils.Error(w, http.StatusRequestEntityTooLarge, "This file is over "+strconv.Itoa(int(c.uploads.maxBytes>>20))+" MB. Upload a smaller one.")
		case "bad_type":
			utils.Error(w, http.StatusUnsupportedMediaType, "Upload a JPG, PNG, WebP, GIF or PDF.")
		case "missing":
			utils.ValidationError(w, map[string]string{"file": "Choose a file to upload."})
		default:
			serverError(w, "candidate upload", uerr.err)
		}
		return
	}
	_, err := c.q.CreateCandidateUpload(r.Context(), db.CreateCandidateUploadParams{
		EmployeeID:  ic.employee.ID,
		InviteID:    ic.invite.ID,
		Path:        res.Path,
		Name:        res.Name,
		Size:        res.Size,
		ContentType: res.ContentType,
	})
	if err != nil {
		c.uploads.remove(res.Path)
		serverError(w, "candidate upload", err)
		return
	}
	utils.Success(w, http.StatusCreated, "File uploaded", res)
}

// UploadShow GET /api/public/invites/{token}/uploads/{name} — only this candidate's files.
func (c *CandidateFormController) UploadShow(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok {
		return
	}
	name := r.PathValue("name")
	rows, err := c.q.ListCandidateUploadsByPaths(r.Context(), db.ListCandidateUploadsByPathsParams{EmployeeID: ic.employee.ID, Paths: []string{"uploads/" + name}})
	if err != nil {
		serverError(w, "candidate file", err)
		return
	}
	if len(rows) == 0 {
		utils.Error(w, http.StatusNotFound, "file not found")
		return
	}
	c.uploads.serve(w, r, name)
}

// missingSteps lists the form's steps (but review) not saved as complete.
func missingSteps(ic *inviteCtx, saved []db.CandidateFormStep) map[string]string {
	done := map[string]bool{}
	for _, s := range saved {
		if s.Status == stepComplete {
			done[s.Step] = true
		}
	}
	errs := map[string]string{}
	for _, st := range ic.steps {
		if st.Key != stepReview && !done[st.Key] {
			errs["steps."+st.Key] = "Not complete"
		}
	}
	return errs
}
