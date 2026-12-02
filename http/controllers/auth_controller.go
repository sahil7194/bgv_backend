package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend_bgv/config"
	db "backend_bgv/db/sqlc"
	"backend_bgv/http/middleware"
	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

const forgotPasswordMessage = "if an account exists for this email, a password reset link has been sent"

type AuthController struct {
	cfg  config.AppConfig
	pool *pgxpool.Pool
	q    *db.Queries
	jwt  *utils.JWTManager
}

func NewAuthController(cfg config.AppConfig, pool *pgxpool.Pool, q *db.Queries, jwt *utils.JWTManager) *AuthController {
	return &AuthController{cfg: cfg, pool: pool, q: q, jwt: jwt}
}

// Login POST /api/auth/login
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req requests.LoginRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return
	}

	authUser, err := c.q.GetUserByEmailForAuth(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			utils.BurnPasswordCheck(req.Password)
			utils.Error(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		serverError(w, "login lookup", err)
		return
	}

	if !utils.CheckPassword(authUser.Password, req.Password) {
		utils.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if !authUser.IsActive {
		utils.Error(w, http.StatusForbidden, "account is inactive")
		return
	}

	user, err := c.loadUser(r.Context(), authUser.ID)
	if err != nil {
		serverError(w, "login load user", err)
		return
	}

	token, err := c.jwt.Generate(authUser.ID, authUser.Email)
	if err != nil {
		serverError(w, "sign jwt", err)
		return
	}

	utils.Success(w, http.StatusOK, "login successful", resources.LoginResource{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(c.jwt.TTL().Seconds()),
		User:        user,
	})
}

// ForgotPassword POST /api/auth/forgot-password
// Always responds with the same message so the endpoint cannot be used to
// discover which emails are registered.
func (c *AuthController) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req requests.ForgotPasswordRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return
	}

	authUser, err := c.q.GetUserByEmailForAuth(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			utils.Success(w, http.StatusOK, forgotPasswordMessage, nil)
			return
		}
		serverError(w, "forgot password lookup", err)
		return
	}
	if !authUser.IsActive {
		utils.Success(w, http.StatusOK, forgotPasswordMessage, nil)
		return
	}

	token, err := utils.RandomToken(32)
	if err != nil {
		serverError(w, "generate reset token", err)
		return
	}

	err = pgx.BeginFunc(r.Context(), c.pool, func(tx pgx.Tx) error {
		qtx := c.q.WithTx(tx)
		if err := qtx.InvalidatePasswordResetsByEmail(r.Context(), authUser.Email); err != nil {
			return err
		}
		_, err := qtx.CreatePasswordReset(r.Context(), db.CreatePasswordResetParams{
			Email:     authUser.Email,
			Token:     utils.SHA256(token), // only the hash is stored
			ExpiresAt: pgtype.Timestamp{Time: time.Now().Add(c.cfg.PasswordResetTTL), Valid: true},
		})
		return err
	})
	if err != nil {
		serverError(w, "create password reset", err)
		return
	}

	// TODO: send the token by email once a mailer is configured.
	if c.cfg.IsLocal() {
		log.Printf("[local] password reset token for %s: %s", authUser.Email, token)
	}

	utils.Success(w, http.StatusOK, forgotPasswordMessage, nil)
}

// ResetPassword POST /api/auth/reset-password
func (c *AuthController) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req requests.ResetPasswordRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		serverError(w, "hash password", err)
		return
	}

	errInvalidToken := errors.New("invalid token")
	err = pgx.BeginFunc(r.Context(), c.pool, func(tx pgx.Tx) error {
		qtx := c.q.WithTx(tx)

		reset, err := qtx.GetValidPasswordResetByToken(r.Context(), utils.SHA256(req.Token))
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalidToken
		} else if err != nil {
			return err
		}

		authUser, err := qtx.GetUserByEmailForAuth(r.Context(), reset.Email)
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalidToken
		} else if err != nil {
			return err
		}
		if !authUser.IsActive {
			return errInvalidToken
		}

		if err := qtx.UpdateUserPassword(r.Context(), db.UpdateUserPasswordParams{ID: authUser.ID, Password: hash}); err != nil {
			return err
		}
		// Burns this token and any other outstanding tokens for the email.
		return qtx.InvalidatePasswordResetsByEmail(r.Context(), reset.Email)
	})
	if errors.Is(err, errInvalidToken) {
		utils.Error(w, http.StatusBadRequest, "reset token is invalid or has expired")
		return
	}
	if err != nil {
		serverError(w, "reset password", err)
		return
	}

	utils.Success(w, http.StatusOK, "password has been reset successfully", nil)
}

// Me GET /api/auth/me (requires Bearer token)
func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		utils.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}

	user, err := c.loadUser(r.Context(), userID)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.Error(w, http.StatusUnauthorized, "unauthenticated")
		return
	}
	if err != nil {
		serverError(w, "me load user", err)
		return
	}
	if !user.IsActive {
		utils.Error(w, http.StatusForbidden, "account is inactive")
		return
	}

	utils.Success(w, http.StatusOK, "authenticated user", user)
}

func (c *AuthController) loadUser(ctx context.Context, id int32) (resources.UserResource, error) {
	u, err := c.q.GetUserByID(ctx, id)
	if err != nil {
		return resources.UserResource{}, err
	}

	var team *db.Team
	if u.TeamID.Valid {
		t, err := c.q.GetTeamByID(ctx, u.TeamID.Int32)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return resources.UserResource{}, err
		}
		if err == nil {
			team = &t
		}
	}

	var level *db.Level
	if u.LevelID.Valid {
		l, err := c.q.GetLevelByID(ctx, u.LevelID.Int32)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return resources.UserResource{}, err
		}
		if err == nil {
			level = &l
		}
	}

	return resources.NewUserResource(u, team, level), nil
}

func serverError(w http.ResponseWriter, op string, err error) {
	log.Printf("%s: %v", op, err)
	utils.Error(w, http.StatusInternalServerError, "something went wrong")
}
