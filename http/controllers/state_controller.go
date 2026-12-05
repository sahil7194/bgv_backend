package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewStateController(pool *pgxpool.Pool, q *db.Queries) *ChildController {
	toRow := func(l db.State) childRow {
		return childRow{ID: l.ID, Name: l.Name, ParentID: l.CountryID, IsActive: l.IsActive, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, DeletedAt: l.DeletedAt}
	}
	return newChildController(pool, q, "state", "states", "country", 150, childStore{
		create: func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error) {
			l, err := q.CreateState(ctx, db.CreateStateParams{Name: name, CountryID: parentID})
			return toRow(l), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (childRow, error) {
			l, err := q.GetStateByID(ctx, id)
			return toRow(l), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error) {
			l, err := q.UpdateState(ctx, db.UpdateStateParams{ID: id, Name: name, CountryID: parentID})
			return toRow(l), err
		},
		list: func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error) {
			rows, err := q.ListStates(ctx, db.ListStatesParams{Search: f.Search, CountryID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRow), err
		},
		count: func(ctx context.Context, q *db.Queries, f childFilter) (int64, error) {
			return q.CountStates(ctx, db.CountStatesParams{Search: f.Search, CountryID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetStateActive(ctx, db.SetStateActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteState(ctx, id)
		},
		restore:     (*db.Queries).RestoreState,
		forceDelete: (*db.Queries).ForceDeleteState,
		parentName:  countryName,
	})
}

func stateName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		l, err := q.GetStateByIDWithTrashed(ctx, id)
		return l.Name, err
	}
}
