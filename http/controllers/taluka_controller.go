package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewTalukaController(pool *pgxpool.Pool, q *db.Queries) *ChildController {
	toRow := func(l db.Taluka) childRow {
		return childRow{ID: l.ID, Name: l.Name, ParentID: l.DistrictID, IsActive: l.IsActive, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, DeletedAt: l.DeletedAt}
	}
	return newChildController(pool, q, "taluka", "talukas", "district", 150, childStore{
		create: func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error) {
			l, err := q.CreateTaluka(ctx, db.CreateTalukaParams{Name: name, DistrictID: parentID})
			return toRow(l), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (childRow, error) {
			l, err := q.GetTalukaByID(ctx, id)
			return toRow(l), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error) {
			l, err := q.UpdateTaluka(ctx, db.UpdateTalukaParams{ID: id, Name: name, DistrictID: parentID})
			return toRow(l), err
		},
		list: func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error) {
			rows, err := q.ListTalukas(ctx, db.ListTalukasParams{Search: f.Search, DistrictID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRow), err
		},
		count: func(ctx context.Context, q *db.Queries, f childFilter) (int64, error) {
			return q.CountTalukas(ctx, db.CountTalukasParams{Search: f.Search, DistrictID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetTalukaActive(ctx, db.SetTalukaActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteTaluka(ctx, id)
		},
		restore:     (*db.Queries).RestoreTaluka,
		forceDelete: (*db.Queries).ForceDeleteTaluka,
		parentName:  districtName,
	})
}

func talukaName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		l, err := q.GetTalukaByIDWithTrashed(ctx, id)
		return l.Name, err
	}
}
