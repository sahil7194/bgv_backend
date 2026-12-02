package requests

import (
	"net/mail"
	"strings"
)

const minPasswordLength = 8

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r *LoginRequest) Validate() map[string]string {
	errs := map[string]string{}
	r.Email = normalizeEmail(r.Email)
	validateEmail(errs, r.Email)
	if r.Password == "" {
		errs["password"] = "password is required"
	}
	return errs
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

func (r *ForgotPasswordRequest) Validate() map[string]string {
	errs := map[string]string{}
	r.Email = normalizeEmail(r.Email)
	validateEmail(errs, r.Email)
	return errs
}

type ResetPasswordRequest struct {
	Token           string `json:"token"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (r *ResetPasswordRequest) Validate() map[string]string {
	errs := map[string]string{}
	r.Token = strings.TrimSpace(r.Token)
	if r.Token == "" {
		errs["token"] = "token is required"
	}
	switch {
	case r.Password == "":
		errs["password"] = "password is required"
	case len(r.Password) < minPasswordLength:
		errs["password"] = "password must be at least 8 characters"
	case len(r.Password) > 72:
		errs["password"] = "password must be at most 72 characters"
	}
	if r.ConfirmPassword == "" {
		errs["confirm_password"] = "confirm_password is required"
	} else if r.ConfirmPassword != r.Password {
		errs["confirm_password"] = "confirm_password does not match password"
	}
	return errs
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(errs map[string]string, email string) {
	if email == "" {
		errs["email"] = "email is required"
		return
	}
	if _, err := mail.ParseAddress(email); err != nil || strings.ContainsAny(email, " <>") {
		errs["email"] = "email must be a valid email address"
	}
}
