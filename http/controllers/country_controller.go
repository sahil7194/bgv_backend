package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
)

func NewCountryController(pool *pgxpool.Pool, q *db.Queries) *MasterController {
	toRes := func(t db.Country) resources.MasterResource {
		return resources.NewMasterResource(t.ID, t.Name, t.IsActive, t.CreatedAt, t.UpdatedAt, t.DeletedAt)
	}
	return newMasterController(pool, q, "country", "countries", 150, nameStore{
		create: func(ctx context.Context, q *db.Queries, name string) (resources.MasterResource, error) {
			t, err := q.CreateCountry(ctx, name)
			return toRes(t), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (resources.MasterResource, error) {
			t, err := q.GetCountryByID(ctx, id)
			return toRes(t), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text) (resources.MasterResource, error) {
			t, err := q.UpdateCountry(ctx, db.UpdateCountryParams{ID: id, Name: name})
			return toRes(t), err
		},
		list: func(ctx context.Context, q *db.Queries, f nameFilter) ([]resources.MasterResource, error) {
			rows, err := q.ListCountries(ctx, db.ListCountriesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRes), err
		},
		count: func(ctx context.Context, q *db.Queries, f nameFilter) (int64, error) {
			return q.CountCountries(ctx, db.CountCountriesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetCountryActive(ctx, db.SetCountryActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteCountry(ctx, id)
		},
		restore:     (*db.Queries).RestoreCountry,
		forceDelete: (*db.Queries).ForceDeleteCountry,
	})
}

// countryName is a lookup used for nested {id, name} relations.
func countryName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		t, err := q.GetCountryByIDWithTrashed(ctx, id)
		return t.Name, err
	}
}
