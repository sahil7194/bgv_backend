package controllers

// Submit: POST /api/public/invites/{token}/submit. Every step must be complete
// and still valid. The answers are written into the employee record and the
// employee's *_verifications rows (status pending, initiated now), the consent is
// stored, the employee moves to the "Submitted" status and the invite is locked.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/middleware"
	"backend_bgv/http/requests"
	"backend_bgv/utils"
)

// employeeStatusSubmitted is the employee status after the candidate submits.
const employeeStatusSubmitted = "Submitted"

const fresherNote = "Candidate declared no previous employment (fresher)."

type submitRequest struct {
	Consent            *bool  `json:"consent"`
	ConsentTextVersion string `json:"consent_text_version"`
}

type submitResult struct {
	Reference   string   `json:"reference"`
	SubmittedAt string   `json:"submitted_at"`
	Checks      []string `json:"checks"`
}

// Submit POST /api/public/invites/{token}/submit
func (c *CandidateFormController) Submit(w http.ResponseWriter, r *http.Request) {
	ic, ok := c.load(w, r)
	if !ok || !writable(w, ic) {
		return
	}
	var req submitRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Consent == nil || !*req.Consent {
		utils.WriteJSON(w, http.StatusUnprocessableEntity, utils.Response{Success: false, Message: "Give your consent to submit.", Errors: map[string]string{"consent": "Required"}})
		return
	}
	if len(req.ConsentTextVersion) > 50 {
		utils.ValidationError(w, map[string]string{"consent_text_version": "consent_text_version must be at most 50 characters"})
		return
	}
	ctx := r.Context()
	saved, err := c.q.ListCandidateFormSteps(ctx, ic.employee.ID)
	if err != nil {
		serverError(w, "submit", err)
		return
	}
	notDone := func(errs map[string]string) {
		utils.WriteJSON(w, http.StatusConflict, utils.Response{Success: false, Message: "Finish every step before you submit.", Errors: errs})
	}
	if errs := missingSteps(ic, saved); len(errs) > 0 {
		notDone(errs)
		return
	}

	// Check every step again: options or uploads may have changed since it was saved.
	data := map[string]map[string]any{}
	for _, row := range saved {
		step, onForm := findStep(ic.steps, row.Step)
		if !onForm {
			continue
		}
		stored, err := decodeObject(row.Data)
		if err != nil {
			serverError(w, "submit", err)
			return
		}
		check := newStepCheck(step, true)
		check.validate(stored, stored)
		if err := check.check(ctx, c.q, c.pool, ic.employee.ID); err != nil {
			serverError(w, "submit", err)
			return
		}
		if len(check.errs) > 0 {
			notDone(map[string]string{"steps." + row.Step: "Some fields need attention. Open this step and check it again."})
			return
		}
		data[row.Step] = stored
	}

	var inv db.CandidateInvite
	checks := []string{}
	err = pgx.BeginFunc(ctx, c.pool, func(tx pgx.Tx) error {
		q := c.q.WithTx(tx)
		if err := savePersonal(ctx, q, ic.employee.ID, data[stepPersonal]); err != nil {
			return err
		}
		statusID, err := q.GetInitialVerificationStatus(ctx)
		if err != nil {
			return fmt.Errorf("initial verification status: %w", err)
		}
		for _, st := range ic.steps {
			if st.Check == nil {
				continue
			}
			if err := saveCheck(ctx, tx, ic.employee.ID, statusID, st.Key, data[st.Key]); err != nil {
				return fmt.Errorf("%s: %w", st.Key, err)
			}
			checks = append(checks, st.Key)
		}
		submitted, err := q.GetEmployeeStatusByTitle(ctx, employeeStatusSubmitted)
		if err != nil {
			return fmt.Errorf("employee status %q: %w", employeeStatusSubmitted, err)
		}
		if err := q.SetEmployeeVerificationStatus(ctx, db.SetEmployeeVerificationStatusParams{ID: ic.employee.ID, VerificationStatusID: pgtype.Int4{Int32: submitted, Valid: true}}); err != nil {
			return err
		}
		ip := middleware.ClientIP(r)
		inv, err = q.SubmitCandidateInvite(ctx, db.SubmitCandidateInviteParams{
			ID:                 ic.invite.ID,
			Reference:          pgtype.Text{String: fmt.Sprintf("BGV-%d-%05d", time.Now().Year(), ic.invite.ID), Valid: true},
			ConsentTextVersion: pgtype.Text{String: req.ConsentTextVersion, Valid: req.ConsentTextVersion != ""},
			ConsentIp:          pgtype.Text{String: ip, Valid: true},
			ConsentUserAgent:   pgtype.Text{String: r.UserAgent(), Valid: r.UserAgent() != ""},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return errAlreadySubmitted
		}
		if err != nil {
			return err
		}
		return q.CreateCandidateInviteEvent(ctx, db.CreateCandidateInviteEventParams{
			InviteID:  ic.invite.ID,
			Action:    "submitted",
			Ip:        pgtype.Text{String: ip, Valid: true},
			UserAgent: pgtype.Text{String: r.UserAgent(), Valid: r.UserAgent() != ""},
		})
	})
	if errors.Is(err, errAlreadySubmitted) {
		utils.Error(w, http.StatusConflict, "This form has already been submitted.")
		return
	}
	if err != nil {
		serverError(w, "submit", err)
		return
	}
	utils.Success(w, http.StatusOK, "Submitted", submitResult{
		Reference:   inv.Reference.String,
		SubmittedAt: inv.SubmittedAt.Time.Format(requests.DateTimeFormat),
		Checks:      checks,
	})
}

var errAlreadySubmitted = errors.New("invite already submitted")

func textOf(m map[string]any, key string) pgtype.Text {
	s, _ := m[key].(string)
	return pgtype.Text{String: s, Valid: s != ""}
}

// savePersonal writes the personal step onto the employee record.
func savePersonal(ctx context.Context, q *db.Queries, employeeID int32, d map[string]any) error {
	if d == nil {
		return nil
	}
	var dob pgtype.Date
	if s, ok := d["date_of_birth"].(string); ok {
		if t, err := time.Parse(requests.DateFormat, s); err == nil {
			dob = pgtype.Date{Time: t, Valid: true}
		}
	}
	first, _ := d["first_name"].(string)
	return q.UpdateEmployeeProfile(ctx, db.UpdateEmployeeProfileParams{
		ID:            employeeID,
		FirstName:     first,
		LastName:      textOf(d, "last_name"),
		FatherName:    textOf(d, "father_name"),
		DateOfBirth:   dob,
		Gender:        textOf(d, "gender"),
		MaritalStatus: textOf(d, "marital_status"),
		Nationality:   textOf(d, "nationality"),
		Mobile:        textOf(d, "mobile"),
		PhotoFile:     textOf(d, "photo_file"),
	})
}

// saveCheck fills the employee's not-yet-started rows of one check type with
// the step's entries, in order: rows are added when there are more entries and
// unused rows are soft-deleted. A fresher's employment check keeps one row
// with a note.
func saveCheck(ctx context.Context, tx pgx.Tx, employeeID, statusID int32, kind string, d map[string]any) error {
	table := pgx.Identifier{checkTables[kind]}.Sanitize()
	rows, err := tx.Query(ctx, "SELECT id FROM "+table+" WHERE employee_id = $1 AND deleted_at IS NULL AND initiated_at IS NULL ORDER BY id", employeeID)
	if err != nil {
		return err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int32])
	if err != nil {
		return err
	}

	list, _ := d["entries"].([]any)
	entries := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if obj, ok := item.(map[string]any); ok {
			entries = append(entries, obj)
		}
	}
	type rowCols = []colValue
	var writes []rowCols
	if kind == "employment" && d["has_experience"] == false {
		writes = append(writes, rowCols{{col: "internal_notes", val: fresherNote}})
	}
	for _, e := range entries {
		writes = append(writes, entryColumns(kind, e))
	}

	now := time.Now()
	for i, cols := range writes {
		var id int32
		if i < len(ids) {
			id = ids[i]
		} else if err := tx.QueryRow(ctx, "INSERT INTO "+table+" (employee_id, verification_status_id) VALUES ($1, $2) RETURNING id", employeeID, statusID).Scan(&id); err != nil {
			return err
		}
		cols = append(cols, colValue{col: "verification_status_id", val: statusID}, colValue{col: "initiated_at", val: now})
		if err := updateColumns(ctx, tx, table, id, cols); err != nil {
			return err
		}
	}
	if len(ids) > len(writes) {
		_, err := tx.Exec(ctx, "UPDATE "+table+" SET deleted_at = NOW(), updated_at = NOW() WHERE id = ANY($1)", ids[len(writes):])
		return err
	}
	return nil
}

type colValue struct {
	col   string
	val   any
	jsonb bool
}

// entryColumns maps a stored entry onto its verification table's columns,
// which share the entry's field names.
func entryColumns(kind string, e map[string]any) []colValue {
	cols := []colValue{}
	for _, f := range entryFields[kind] {
		v := e[f.key]
		cv := colValue{col: f.key}
		switch f.kind {
		case cDate:
			if s, ok := v.(string); ok {
				if t, err := time.Parse(requests.DateFormat, s); err == nil {
					cv.val = t
				}
			}
		case cMonth:
			if s, ok := v.(string); ok {
				if t, err := time.Parse(monthFormat, s); err == nil {
					cv.val = t
				}
			}
		case cYear:
			if n, ok := jsonInt(v); ok {
				cv.val = int16(n)
			}
		case cRef:
			if n, ok := jsonInt(v); ok {
				cv.val = int32(n)
			}
		case cBool:
			b, _ := v.(bool)
			cv.val = b
		case cFiles:
			list, _ := v.([]any)
			if list == nil {
				list = []any{}
			}
			js, _ := json.Marshal(list)
			cv.val, cv.jsonb = string(js), true
		default:
			if s, ok := v.(string); ok && s != "" {
				cv.val = s
			}
		}
		cols = append(cols, cv)
	}
	if kind == "address" {
		from, _ := e["residing_from"].(string)
		to, _ := e["residing_to"].(string)
		if d := stayDuration(from, to, time.Now()); d != "" {
			cols = append(cols, colValue{col: "duration_of_stay", val: d})
		}
	}
	return cols
}

// stayDuration is e.g. "3 years 9 months", from MM-YYYY to MM-YYYY (or now).
func stayDuration(from, to string, now time.Time) string {
	f, err := time.Parse(monthFormat, from)
	if err != nil {
		return ""
	}
	t := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if end, err := time.Parse(monthFormat, to); err == nil {
		t = end
	}
	months := (t.Year()-f.Year())*12 + int(t.Month()-f.Month())
	if months < 0 {
		return ""
	}
	parts := []string{}
	if y := months / 12; y > 0 {
		parts = append(parts, fmt.Sprintf("%d %s", y, plural("year", y)))
	}
	if m := months % 12; m > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%d %s", m, plural("month", m)))
	}
	return strings.Join(parts, " ")
}

// updateColumns sets cols on one row. Column names come from code, never input.
func updateColumns(ctx context.Context, tx pgx.Tx, table string, id int32, cols []colValue) error {
	sets := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols)+1)
	for _, cv := range cols {
		args = append(args, cv.val)
		cast := ""
		if cv.jsonb {
			cast = "::jsonb"
		}
		sets = append(sets, fmt.Sprintf("%s = $%d%s", pgx.Identifier{cv.col}.Sanitize(), len(args), cast))
	}
	args = append(args, id)
	_, err := tx.Exec(ctx, fmt.Sprintf("UPDATE %s SET %s, updated_at = NOW() WHERE id = $%d", table, strings.Join(sets, ", "), len(args)), args...)
	return err
}
