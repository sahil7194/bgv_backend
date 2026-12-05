package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/middleware"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

type UserController struct {
	base
}

func NewUserController(pool *pgxpool.Pool, q *db.Queries) *UserController {
	return &UserController{base: newBase(pool, q)}
}

type userRefs struct {
	teams, levels refCache
}

func newUserRefs() userRefs { return userRefs{teams: refCache{}, levels: refCache{}} }

// user rows from every query share GetUserByIDRow's layout, so they convert directly.
func (c *UserController) toResource(ctx context.Context, refs userRefs, u db.GetUserByIDRow) (resources.UserResource, error) {
	res := resources.NewUserResource(u, nil, nil)
	var err error
	if res.Team, err = refs.teams.opt(ctx, u.TeamID, teamName(c.q)); err != nil {
		return res, err
	}
	if res.Level, err = refs.levels.opt(ctx, u.LevelID, levelName(c.q)); err != nil {
		return res, err
	}
	return res, nil
}

func (c *UserController) respond(w http.ResponseWriter, r *http.Request, status int, msg string, u db.GetUserByIDRow) {
	res, err := c.toResource(r.Context(), newUserRefs(), u)
	if err != nil {
		serverError(w, "user resource", err)
		return
	}
	utils.Success(w, status, msg, res)
}

// Index GET /api/users?search=&team_id=&level_id=&is_active=&trashed=&page=&per_page=
func (c *UserController) Index(w http.ResponseWriter, r *http.Request) {
	lq := newListQuery(r)
	p := db.ListUsersParams{
		Search:   lq.Text("search"),
		TeamID:   lq.Int4("team_id"),
		LevelID:  lq.Int4("level_id"),
		IsActive: lq.Bool("is_active"),
		Trashed:  lq.Trashed(),
		Limit:    lq.Limit(),
		Offset:   lq.Offset(),
	}
	if lq.Invalid(w) {
		return
	}

	rows, err := c.q.ListUsers(r.Context(), p)
	if err != nil {
		serverError(w, "list users", err)
		return
	}
	total, err := c.q.CountUsers(r.Context(), db.CountUsersParams{Search: p.Search, TeamID: p.TeamID, LevelID: p.LevelID, IsActive: p.IsActive, Trashed: p.Trashed})
	if err != nil {
		serverError(w, "count users", err)
		return
	}

	refs := newUserRefs()
	items := make([]resources.UserResource, 0, len(rows))
	for _, row := range rows {
		res, err := c.toResource(r.Context(), refs, db.GetUserByIDRow(row))
		if err != nil {
			serverError(w, "list users", err)
			return
		}
		items = append(items, res)
	}
	utils.Paginated(w, "users fetched successfully", items, lq.Meta(total))
}

// Store POST /api/users
func (c *UserController) Store(w http.ResponseWriter, r *http.Request) {
	var req requests.UserRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(false) }) {
		return
	}
	hash, err := utils.HashPassword(*req.Password)
	if err != nil {
		serverError(w, "hash password", err)
		return
	}

	var user db.GetUserByIDRow
	err = c.inTx(r.Context(), func(q *db.Queries) error {
		row, err := q.CreateUser(r.Context(), db.CreateUserParams{
			FirstName:   *req.FirstName,
			LastName:    optText(req.LastName),
			Gender:      optText(req.Gender),
			DateOfBirth: optDate(req.DOB()),
			Email:       *req.Email,
			Mobile:      optText(req.MobileString()),
			Password:    hash,
			TeamID:      optInt4(req.TeamID),
			LevelID:     optInt4(req.LevelID),
		})
		if err != nil {
			return err
		}
		user = db.GetUserByIDRow(row)
		if req.IsActive != nil && !*req.IsActive {
			user.IsActive = false
			return q.SetUserActive(r.Context(), db.SetUserActiveParams{ID: user.ID, IsActive: false})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "create user", err)
		return
	}
	c.respond(w, r, http.StatusCreated, "user created successfully", user)
}

// Show GET /api/users/{id}
func (c *UserController) Show(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	u, err := c.q.GetUserByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "show user", err)
		return
	}
	c.respond(w, r, http.StatusOK, "user fetched successfully", u)
}

// Update PUT|PATCH /api/users/{id} — omitted fields keep their current value;
// password is only changed when provided.
func (c *UserController) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req requests.UserRequest
	if !decode(w, r, &req, func() map[string]string { return req.Validate(true) }) {
		return
	}
	if req.IsActive != nil && !*req.IsActive && isCurrentUser(r, id) {
		utils.ValidationError(w, map[string]string{"is_active": "you cannot deactivate your own account"})
		return
	}

	var hash string
	if req.Password != nil && *req.Password != "" {
		var err error
		if hash, err = utils.HashPassword(*req.Password); err != nil {
			serverError(w, "hash password", err)
			return
		}
	}

	var user db.GetUserByIDRow
	err := c.inTx(r.Context(), func(q *db.Queries) error {
		row, err := q.UpdateUser(r.Context(), db.UpdateUserParams{
			ID:          id,
			FirstName:   optText(req.FirstName),
			LastName:    optText(req.LastName),
			Gender:      optText(req.Gender),
			DateOfBirth: optDate(req.DOB()),
			Email:       optText(req.Email),
			Mobile:      optText(req.MobileString()),
			TeamID:      optInt4(req.TeamID),
			LevelID:     optInt4(req.LevelID),
		})
		if err != nil {
			return err
		}
		user = db.GetUserByIDRow(row)
		if hash != "" {
			if err := q.UpdateUserPassword(r.Context(), db.UpdateUserPasswordParams{ID: id, Password: hash}); err != nil {
				return err
			}
		}
		if req.IsActive != nil && *req.IsActive != user.IsActive {
			user.IsActive = *req.IsActive
			return q.SetUserActive(r.Context(), db.SetUserActiveParams{ID: id, IsActive: *req.IsActive})
		}
		return nil
	})
	if err != nil {
		writeDBError(w, "update user", err)
		return
	}
	c.respond(w, r, http.StatusOK, "user updated successfully", user)
}

// Destroy DELETE /api/users/{id}
func (c *UserController) Destroy(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if isCurrentUser(r, id) {
		utils.Error(w, http.StatusUnprocessableEntity, "you cannot delete your own account")
		return
	}
	if _, err := c.q.GetUserByID(r.Context(), id); err != nil {
		writeDBError(w, "delete user", err)
		return
	}
	if err := c.q.DeleteUser(r.Context(), id); err != nil {
		writeDeleteError(w, "delete user", err)
		return
	}
	utils.Success(w, http.StatusOK, "user deleted successfully", nil)
}

// Restore POST /api/users/{id}/restore
func (c *UserController) Restore(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok || !c.restoreRow(w, r, "user", id, (*db.Queries).RestoreUser, liveCheck(c.q.GetUserByID)) {
		return
	}
	row, err := c.q.GetUserByID(r.Context(), id)
	if err != nil {
		writeDBError(w, "restore user", err)
		return
	}
	c.respond(w, r, http.StatusOK, "user restored successfully", row)
}

// ForceDelete DELETE /api/users/{id}/force
func (c *UserController) ForceDelete(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c.forceDeleteRow(w, r, "user", id, (*db.Queries).ForceDeleteUser, liveCheck(c.q.GetUserByID))
	}
}

func isCurrentUser(r *http.Request, id int32) bool {
	current, ok := middleware.UserIDFromContext(r.Context())
	return ok && current == id
}

func optDate(t *time.Time) pgtype.Date {
	if t == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *t, Valid: true}
}
