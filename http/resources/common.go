package resources

import (
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	DateFormat     = "02-01-2006"          // matches contract: "30-08-1999"
	DateTimeFormat = "2006-01-02T15:04:05" // matches contract: "2026-11-02T09:17:24"
)

// IDName is the nested {id, name} shape the contract uses for relations.
type IDName struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

// MasterResource is the shape of simple master tables (teams, countries, ...).
type MasterResource struct {
	ID        int32   `json:"id"`
	Name      string  `json:"name"`
	IsActive  bool    `json:"is_active"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	DeletedAt *string `json:"deleted_at"`
}

func NewMasterResource(id int32, name string, isActive bool, createdAt, updatedAt, deletedAt pgtype.Timestamp) MasterResource {
	return MasterResource{
		ID:        id,
		Name:      name,
		IsActive:  isActive,
		CreatedAt: Timestamp(createdAt),
		UpdatedAt: Timestamp(updatedAt),
		DeletedAt: NullableTimestamp(deletedAt),
	}
}

func Text(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func Date(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format(DateFormat)
	return &s
}

func Timestamp(t pgtype.Timestamp) string {
	if !t.Valid {
		return ""
	}
	return t.Time.Format(DateTimeFormat)
}

func NullableTimestamp(t pgtype.Timestamp) *string {
	if !t.Valid {
		return nil
	}
	s := Timestamp(t)
	return &s
}
