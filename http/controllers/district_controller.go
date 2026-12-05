package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewDistrictController(pool *pgxpool.Pool, q *db.Queries) *ChildController {
	toRow := func(l db.District) childRow {
		return childRow{ID: l.ID, Name: l.Name, ParentID: l.StateID, IsActive: l.IsActive, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, DeletedAt: l.DeletedAt}
	}
	return newChildController(pool, q, "district", "districts", "state", 150, childStore{
		create: func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error) {
			l, err := q.CreateDistrict(ctx, db.CreateDistrictParams{Name: name, StateID: parentID})
			return toRow(l), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (childRow, error) {
			l, err := q.GetDistrictByID(ctx, id)
			return toRow(l), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error) {
			l, err := q.UpdateDistrict(ctx, db.UpdateDistrictParams{ID: id, Name: name, StateID: parentID})
			return toRow(l), err
		},
		list: func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error) {
			rows, err := q.ListDistricts(ctx, db.ListDistrictsParams{Search: f.Search, StateID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRow), err
		},
		count: func(ctx context.Context, q *db.Queries, f childFilter) (int64, error) {
			return q.CountDistricts(ctx, db.CountDistrictsParams{Search: f.Search, StateID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetDistrictActive(ctx, db.SetDistrictActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteDistrict(ctx, id)
		},
		restore:     (*db.Queries).RestoreDistrict,
		forceDelete: (*db.Queries).ForceDeleteDistrict,
		parentName:  stateName,
	})
}

func districtName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		l, err := q.GetDistrictByIDWithTrashed(ctx, id)
		return l.Name, err
	}
}
