package resources

import (
	db "backend_bgv/db/sqlc"
)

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
	DeletedAt   *string `json:"deleted_at"`
	Team        *IDName `json:"team"`
	Level       *IDName `json:"level"`
}

func NewUserResource(u db.GetUserByIDRow, team *db.Team, level *db.Level) UserResource {
	res := UserResource{
		ID:          u.ID,
		FirstName:   u.FirstName,
		LastName:    Text(u.LastName),
		Gender:      Text(u.Gender),
		DateOfBirth: Date(u.DateOfBirth),
		Email:       u.Email,
		Mobile:      Text(u.Mobile),
		IsActive:    u.IsActive,
		CreatedAt:   Timestamp(u.CreatedAt),
		UpdatedAt:   Timestamp(u.UpdatedAt),
		DeletedAt:   NullableTimestamp(u.DeletedAt),
	}
	if team != nil {
		res.Team = &IDName{ID: team.ID, Name: team.Name}
	}
	if level != nil {
		res.Level = &IDName{ID: level.ID, Name: level.Name}
	}
	return res
}
