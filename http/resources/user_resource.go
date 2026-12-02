package resources

import (
	"github.com/jackc/pgx/v5/pgtype"

	db "backend_bgv/db/sqlc"
)

const (
	DateFormat     = "02-01-2006"          // matches contract: "30-08-1999"
	DateTimeFormat = "2006-01-02T15:04:05" // matches contract: "2026-11-02T09:17:24"
)

type IDName struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type UserResource struct {
	ID          int32   `json:"id"`
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name"`
	Gender      *string `json:"gender"`
	DateOfBirth *string `json:"date_of_birth"`
	Email       string  `json:"email"`
	Mobile      *string `json:"mobile"`
	IsActive    bool    `json:"is_active"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	Team        *IDName `json:"team"`
	Level       *IDName `json:"level"`
}

func NewUserResource(u db.GetUserByIDRow, team *db.Team, level *db.Level) UserResource {
	res := UserResource{
		ID:          u.ID,
		FirstName:   u.FirstName,
		LastName:    text(u.LastName),
		Gender:      text(u.Gender),
		DateOfBirth: date(u.DateOfBirth),
		Email:       u.Email,
		Mobile:      text(u.Mobile),
		IsActive:    u.IsActive,
		CreatedAt:   timestamp(u.CreatedAt),
		UpdatedAt:   timestamp(u.UpdatedAt),
	}
	if team != nil {
		res.Team = &IDName{ID: team.ID, Name: team.Name}
	}
	if level != nil {
		res.Level = &IDName{ID: level.ID, Name: level.Name}
	}
	return res
}

func text(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func date(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format(DateFormat)
	return &s
}

func timestamp(t pgtype.Timestamp) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(DateTimeFormat)
}
