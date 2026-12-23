package controllers

// Client portal sign-in: /api/client/auth/...
// Tokens are signed with the client issuer, so they only work on /api/client routes.

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"backend_bgv/config"
	db "backend_bgv/db/sqlc"
	"backend_bgv/http/requests"
	"backend_bgv/utils"
)

type ClientAuthController struct {
	base
	cfg config.AppConfig
	jwt *utils.JWTManager
}

func NewClientAuthController(cfg config.AppConfig, pool *pgxpool.Pool, q *db.Queries, jwt *utils.JWTManager) *ClientAuthController {
	return &ClientAuthController{base: newBase(pool, q), cfg: cfg, jwt: jwt}
}

type clientLogin struct {
	AccessToken string         `json:"access_token"`
	TokenType   string         `json:"token_type"`
	ExpiresIn   int64          `json:"expires_in"`
	User        clientResource `json:"user"`
}

// Login POST /api/client/auth/login
func (c *ClientAuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req requests.LoginRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return
	}
	ctx := r.Context()
	auth, err := c.q.GetClientByEmailForAuth(ctx, req.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.BurnPasswordCheck(req.Password)
		utils.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		serverError(w, "client login lookup", err)
		return
	}
	if !utils.CheckPassword(auth.Password, req.Password) {
		utils.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if !auth.IsActive {
		utils.Error(w, http.StatusForbidden, "account is inactive")
		return
	}
	if err := c.q.SetClientLastLogin(ctx, auth.ID); err != nil {
		serverError(w, "client login", err)
		return
	}
	row, err := c.q.GetClientByID(ctx, auth.ID)
	if err != nil {
		serverError(w, "client login", err)
		return
	}
	user, err := clientToResource(ctx, c.q, refCache{}, row)
	if err != nil {
		serverError(w, "client login", err)
		return
	}
	token, err := c.jwt.Generate(auth.ID, auth.Email)
	if err != nil {
		serverError(w, "sign client jwt", err)
		return
	}
	utils.Success(w, http.StatusOK, "login successful", clientLogin{
		AccessToken: token, TokenType: "Bearer", ExpiresIn: int64(c.jwt.TTL().Seconds()), User: user,
	})
}

// Me GET /api/client/auth/me
func (c *ClientAuthController) Me(w http.ResponseWriter, r *http.Request) {
	s := clientScope(r)
	row, err := c.q.GetClientByID(r.Context(), s.ClientID)
	if err != nil {
		writeDBError(w, "client me", err)
		return
	}
	user, err := clientToResource(r.Context(), c.q, refCache{}, row)
	if err != nil {
		serverError(w, "client me", err)
		return
	}
	utils.Success(w, http.StatusOK, "authenticated user", user)
}

// ForgotPassword POST /api/client/auth/forgot-password — always the same answer.
func (c *ClientAuthController) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req requests.ForgotPasswordRequest
	if err := utils.DecodeJSON(w, r, &req); err != nil {
		utils.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errs := req.Validate(); len(errs) > 0 {
		utils.ValidationError(w, errs)
		return
	}
	ctx := r.Context()
	auth, err := c.q.GetClientByEmailForAuth(ctx, req.Email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !auth.IsActive) {
		utils.Success(w, http.StatusOK, forgotPasswordMessage, nil)
		return
	}
	if err != nil {
		serverError(w, "client forgot password", err)
		return
	}
	token, err := utils.RandomToken(32)
	if err != nil {
		serverError(w, "client reset token", err)
		return
	}
	err = c.inTx(ctx, func(q *db.Queries) error {
		if err := q.InvalidateClientPasswordResets(ctx, auth.Email); err != nil {
			return err
		}
		return q.CreateClientPasswordReset(ctx, db.CreateClientPasswordResetParams{
			Email:     auth.Email,
			Token:     utils.SHA256(token),
			ExpiresAt: pgtype.Timestamp{Time: time.Now().Add(c.cfg.PasswordResetTTL), Valid: true},
		})
	})
	if err != nil {
		serverError(w, "client forgot password", err)
		return
	}
	// TODO: email <portal>/reset-password?token=<token> once a mailer is configured.
	if c.cfg.IsLocal() {
		log.Printf("[local] client password reset token for %s: %s", auth.Email, token)
	}
	utils.Success(w, http.StatusOK, forgotPasswordMessage, nil)
}

// ResetPassword POST /api/client/auth/reset-password
func (c *ClientAuthController) ResetPassword(w http.ResponseWriter, r *http.Request) {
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
	ctx := r.Context()
	errInvalid := errors.New("invalid token")
	err = c.inTx(ctx, func(q *db.Queries) error {
		reset, err := q.GetValidClientPasswordReset(ctx, utils.SHA256(req.Token))
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalid
		}
		if err != nil {
			return err
		}
		auth, err := q.GetClientByEmailForAuth(ctx, reset.Email)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && !auth.IsActive) {
			return errInvalid
		}
		if err != nil {
			return err
		}
		if err := q.UpdateClientPassword(ctx, db.UpdateClientPasswordParams{ID: auth.ID, Password: hash}); err != nil {
			return err
		}
		return q.InvalidateClientPasswordResets(ctx, reset.Email)
	})
	if errors.Is(err, errInvalid) {
		utils.Error(w, http.StatusBadRequest, "reset token is invalid or has expired")
		return
	}
	if err != nil {
		serverError(w, "client reset password", err)
		return
	}
	utils.Success(w, http.StatusOK, "password has been reset successfully", nil)
}
