package controllers

// Console side of the candidate form (signed in):
//   GET  /api/candidate-invites           employees in the "Created" status, with their latest invite
//   POST /api/candidate-invites/send      new link (token + expiry) per employee; older open links stop working
//   GET  /api/employees/{id}/invite       latest invite and the saved steps, read-only
//
// Emails are not sent yet: send returns each link as form_url.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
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

const maxInviteBatch = 100

type CandidateInviteController struct {
	base
	formBaseURL string
	ttl         time.Duration
}

func NewCandidateInviteController(pool *pgxpool.Pool, q *db.Queries, formBaseURL string, ttl time.Duration) *CandidateInviteController {
	return &CandidateInviteController{base: newBase(pool, q), formBaseURL: formBaseURL, ttl: ttl}
}

// inviteSummary is an invite without its token.
type inviteSummary struct {
	ID          int32   `json:"id"`
	Status      string  `json:"status"` // open, expired, submitted, replaced
	SentAt      string  `json:"sent_at"`
	ExpiresAt   string  `json:"expires_at"`
	SubmittedAt *string `json:"submitted_at,omitempty"`
	Reference   *string `json:"reference,omitempty"`
	EmailStatus string  `json:"email_status"`
}

// inviteRow is one candidate on the send-invite list (InviteRow in the console).
type inviteRow struct {
	EmployeeID int32             `json:"employee_id"`
	Name       string            `json:"name"`
	Email      string            `json:"email"`
	Company    *resources.IDName `json:"company"`
	Lot        *resources.IDName `json:"lot"`
	Checks     []string          `json:"checks"`
	// not_sent until a link is created, then sent. (Email delivery comes later:
	// email_status on the invite.)
	Status     string         `json:"status"`
	LastSentAt *string        `json:"last_sent_at"`
	LastSentBy *string        `json:"last_sent_by"`
	SendCount  int32          `json:"send_count"`
	Error      *string        `json:"error"`
	Invite     *inviteSummary `json:"invite"`
	// Only in the send response: the link for the candidate.
	FormURL string `json:"form_url,omitempty"`
}

type inviteRefs struct {
	companies, lots refCache
	checks          map[int32][]string
}

func newInviteRefs() inviteRefs {
	return inviteRefs{companies: refCache{}, lots: refCache{}, checks: map[int32][]string{}}
}

// lotChecks are the check types a lot asks for, in the usual order.
func (c *CandidateInviteController) lotChecks(ctx context.Context, refs inviteRefs, lotID pgtype.Int4) ([]string, error) {
	if !lotID.Valid {
		return []string{}, nil
	}
	if list, ok := refs.checks[lotID.Int32]; ok {
		return list, nil
	}
	lot, err := c.q.GetLotByIDWithTrashed(ctx, lotID.Int32)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	counts, err := lotCheckCounts(lot.Settings)
	if err != nil {
		return nil, err
	}
	list := []string{}
	for _, k := range verificationKinds {
		if counts[k] > 0 {
			list = append(list, k)
		}
	}
	refs.checks[lotID.Int32] = list
	return list, nil
}

func (c *CandidateInviteController) row(ctx context.Context, refs inviteRefs, r db.ListInviteCandidatesRow) (inviteRow, error) {
	name := r.FirstName
	if r.LastName.Valid {
		name = strings.TrimSpace(name + " " + r.LastName.String)
	}
	out := inviteRow{EmployeeID: r.EmployeeID, Name: name, Email: r.Email, Status: "not_sent", SendCount: r.SendCount}
	var err error
	if out.Company, err = refs.companies.get(ctx, r.CompanyID, companyName(c.q)); err != nil {
		return out, err
	}
	if out.Lot, err = refs.lots.opt(ctx, r.LotID, lotName(c.q)); err != nil {
		return out, err
	}
	if out.Checks, err = c.lotChecks(ctx, refs, r.LotID); err != nil {
		return out, err
	}
	if r.InviteID != 0 {
		out.Status = "sent"
		out.LastSentAt = resources.NullableTimestamp(r.SentAt)
		if r.SentByName != "" {
			out.LastSentBy = &r.SentByName
		}
		out.Error = resources.Text(r.EmailError)
		out.Invite = &inviteSummary{
			ID:          r.InviteID,
			Status:      inviteState(db.CandidateInvite{Status: r.InviteStatus, ExpiresAt: r.ExpiresAt}, time.Now()),
			SentAt:      resources.Timestamp(r.SentAt),
			ExpiresAt:   resources.Timestamp(r.ExpiresAt),
			EmailStatus: r.EmailStatus,
		}
	}
	return out, nil
}

// createdStatus is the employee status whose employees can be invited (Created).
func (c *CandidateInviteController) createdStatus(ctx context.Context, q *db.Queries) (int32, error) {
	return q.GetInitialEmployeeStatus(ctx)
}

// Index GET /api/candidate-invites?status=not_sent|sent&company_id=&lot_id=&search=&page=&per_page=
// meta.counts has rows per status for the tabs.
func (c *CandidateInviteController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	var sent pgtype.Bool
	switch v := r.URL.Query().Get("status"); v {
	case "", "all":
	case "not_sent":
		sent = pgtype.Bool{Bool: false, Valid: true}
	case "sent":
		sent = pgtype.Bool{Bool: true, Valid: true}
	default:
		lq.errs["status"] = "status must be one of all, not_sent, sent"
	}
	search, companyID, lotID := lq.Text("search"), lq.Int4("company_id"), lq.Int4("lot_id")
	if lq.Invalid(w) {
		return
	}
	lotIDs, ok := scopeFilter(w, r, &companyID, lotID)
	if !ok {
		return
	}
	ctx := r.Context()
	statusID, err := c.createdStatus(ctx, c.q)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.WriteJSON(w, http.StatusOK, inviteListResponse{Success: true, Message: "candidate invites fetched successfully", Data: []inviteRow{}, Meta: inviteMeta{PaginationMeta: lq.Meta(0), Counts: inviteCounts{}}})
		return
	}
	if err != nil {
		serverError(w, "list invites", err)
		return
	}
	rows, err := c.q.ListInviteCandidates(ctx, db.ListInviteCandidatesParams{
		StatusID: pgtype.Int4{Int32: statusID, Valid: true}, Search: search, CompanyID: companyID, LotID: lotID, LotIds: lotIDs, Sent: sent,
		Limit: lq.Limit(), Offset: lq.Offset(),
	})
	if err != nil {
		serverError(w, "list invites", err)
		return
	}
	counts, err := c.q.CountInviteCandidates(ctx, db.CountInviteCandidatesParams{StatusID: pgtype.Int4{Int32: statusID, Valid: true}, Search: search, CompanyID: companyID, LotID: lotID, LotIds: lotIDs})
	if err != nil {
		serverError(w, "count invites", err)
		return
	}
	refs := newInviteRefs()
	items := make([]inviteRow, 0, len(rows))
	for _, row := range rows {
		item, err := c.row(ctx, refs, row)
		if err != nil {
			serverError(w, "list invites", err)
			return
		}
		items = append(items, item)
	}
	total := counts.Total
	switch {
	case sent.Valid && sent.Bool:
		total = counts.Sent
	case sent.Valid:
		total = counts.Total - counts.Sent
	}
	utils.WriteJSON(w, http.StatusOK, inviteListResponse{
		Success: true,
		Message: "candidate invites fetched successfully",
		Data:    items,
		Meta: inviteMeta{
			PaginationMeta: lq.Meta(total),
			Counts:         inviteCounts{All: counts.Total, NotSent: counts.Total - counts.Sent, Sent: counts.Sent},
		},
	})
}

type inviteCounts struct {
	All     int64 `json:"all"`
	NotSent int64 `json:"not_sent"`
	Sending int64 `json:"sending"`
	Sent    int64 `json:"sent"`
	Failed  int64 `json:"failed"`
}

type inviteMeta struct {
	*utils.PaginationMeta
	Counts inviteCounts `json:"counts"`
}

type inviteListResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    []inviteRow `json:"data"`
	Meta    inviteMeta  `json:"meta"`
}

type sendInvitesRequest struct {
	EmployeeIDs []requests.ID `json:"employee_ids"`
}

// Send POST /api/candidate-invites/send {"employee_ids": [1, 2]}
// Creates a new link for each employee; their older open links stop working.
func (c *CandidateInviteController) Send(w http.ResponseWriter, r *http.Request) {
	var req sendInvitesRequest
	if !decode(w, r, &req, func() map[string]string {
		switch {
		case len(req.EmployeeIDs) == 0:
			return map[string]string{"employee_ids": "pick at least one employee"}
		case len(req.EmployeeIDs) > maxInviteBatch:
			return map[string]string{"employee_ids": fmt.Sprintf("send at most %d invites at once", maxInviteBatch)}
		}
		return nil
	}) {
		return
	}
	ctx := r.Context()
	// Sent by a staff user, or on the client portal by a client.
	userID, _ := middleware.UserIDFromContext(ctx)
	var clientID int32
	var sentBy pgtype.Text
	if s := clientScope(r); s != nil {
		userID, clientID = 0, s.ClientID
		if cl, err := c.q.GetClientByID(ctx, clientID); err == nil {
			name := strings.TrimSpace(cl.FirstName + " " + cl.LastName.String)
			sentBy = pgtype.Text{String: name, Valid: name != ""}
		}
	} else if u, err := c.q.GetUserByID(ctx, userID); err == nil {
		name := strings.TrimSpace(u.FirstName + " " + u.LastName.String)
		sentBy = pgtype.Text{String: name, Valid: name != ""}
	}

	type sent struct {
		employee db.Employee
		invite   db.CandidateInvite
		count    int32
		url      string
	}
	var done []sent
	err := c.inTx(ctx, func(q *db.Queries) error {
		statusID, err := c.createdStatus(ctx, q)
		if err != nil {
			return fmt.Errorf("created status: %w", err)
		}
		errs := fieldErrors{}
		seen := map[int32]bool{}
		for i, id := range req.EmployeeIDs {
			field := fmt.Sprintf("employee_ids.%d", i)
			if seen[id.Int32()] {
				continue
			}
			seen[id.Int32()] = true
			e, err := q.GetEmployeeByID(ctx, id.Int32())
			if errors.Is(err, pgx.ErrNoRows) || (err == nil && !inClientScope(r, e)) {
				errs[field] = "employee does not exist"
				continue
			}
			if err != nil {
				return err
			}
			if !e.VerificationStatusID.Valid || e.VerificationStatusID.Int32 != statusID {
				errs[field] = "only employees in the Created status can be sent an invite"
				continue
			}
			if !e.IsActive {
				errs[field] = "employee is inactive"
				continue
			}
			token, hash, err := newInviteToken()
			if err != nil {
				return err
			}
			if err := q.ReplaceOpenCandidateInvites(ctx, e.ID); err != nil {
				return err
			}
			inv, err := q.CreateCandidateInvite(ctx, db.CreateCandidateInviteParams{
				EmployeeID:     e.ID,
				TokenHash:      hash,
				ExpiresAt:      pgtype.Timestamp{Time: time.Now().Add(c.ttl), Valid: true},
				SentBy:         pgtype.Int4{Int32: userID, Valid: userID > 0},
				SentByClientID: pgtype.Int4{Int32: clientID, Valid: clientID > 0},
			})
			if err != nil {
				return err
			}
			count, err := q.CountCandidateInvitesForEmployee(ctx, e.ID)
			if err != nil {
				return err
			}
			done = append(done, sent{employee: e, invite: inv, count: count, url: c.formBaseURL + "/v/" + token})
		}
		if len(errs) > 0 {
			return errs
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "send invites", err)
		return
	}
	refs := newInviteRefs()
	out := make([]inviteRow, 0, len(done))
	for _, s := range done {
		row, err := c.row(ctx, refs, db.ListInviteCandidatesRow{
			EmployeeID: s.employee.ID, FirstName: s.employee.FirstName, LastName: s.employee.LastName,
			Email: s.employee.Email, CompanyID: s.employee.CompanyID, LotID: s.employee.LotID,
			InviteID: s.invite.ID, InviteStatus: s.invite.Status, SentAt: s.invite.SentAt,
			ExpiresAt: s.invite.ExpiresAt, EmailStatus: s.invite.EmailStatus, EmailError: s.invite.EmailError,
			SentByName: sentBy.String, SendCount: s.count,
		})
		if err != nil {
			serverError(w, "send invites", err)
			return
		}
		row.FormURL = s.url
		out = append(out, row)
	}
	utils.Success(w, http.StatusOK, "invites created successfully", out)
}

type employeeInvite struct {
	Invite *inviteSummary `json:"invite"`
	Steps  []stepOut      `json:"steps"`
}

// EmployeeInvite GET /api/employees/{id}/invite — the latest invite and the
// candidate's saved steps (drafts too), read-only.
func (c *CandidateInviteController) EmployeeInvite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	e, err := c.q.GetEmployeeByID(ctx, id)
	if err != nil {
		writeDBError(w, "employee invite", err)
		return
	}
	out := employeeInvite{Steps: []stepOut{}}
	inv, err := c.q.GetLatestCandidateInvite(ctx, e.ID)
	switch {
	case err == nil:
		out.Invite = &inviteSummary{
			ID:          inv.ID,
			Status:      inviteState(inv, time.Now()),
			SentAt:      resources.Timestamp(inv.SentAt),
			ExpiresAt:   resources.Timestamp(inv.ExpiresAt),
			SubmittedAt: resources.NullableTimestamp(inv.SubmittedAt),
			Reference:   resources.Text(inv.Reference),
			EmailStatus: inv.EmailStatus,
		}
	case !errors.Is(err, pgx.ErrNoRows):
		serverError(w, "employee invite", err)
		return
	}
	var settings []byte
	if e.LotID.Valid {
		if lot, err := c.q.GetLotByIDWithTrashed(ctx, e.LotID.Int32); err == nil {
			settings = lot.Settings
		}
	}
	steps, err := formSteps(settings)
	if err != nil {
		serverError(w, "employee invite", err)
		return
	}
	if out.Steps, err = formStepsOut(ctx, c.q, c.pool, e.ID, steps); err != nil {
		serverError(w, "employee invite", err)
		return
	}
	utils.Success(w, http.StatusOK, "employee invite fetched successfully", out)
}
