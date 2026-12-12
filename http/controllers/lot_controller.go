package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewLotController(pool *pgxpool.Pool, q *db.Queries) *ChildController {
	toRow := func(l db.Lot) childRow {
		return childRow{ID: l.ID, Name: l.Name, ParentID: l.CompanyID, IsActive: l.IsActive, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, DeletedAt: l.DeletedAt, Settings: l.Settings}
	}
	return newChildController(pool, q, "lot", "lots", "company", 150, childStore{
		create: func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error) {
			l, err := q.CreateLot(ctx, db.CreateLotParams{Name: name, CompanyID: parentID})
			return toRow(l), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (childRow, error) {
			l, err := q.GetLotByID(ctx, id)
			return toRow(l), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error) {
			l, err := q.UpdateLot(ctx, db.UpdateLotParams{ID: id, Name: name, CompanyID: parentID})
			return toRow(l), err
		},
		list: func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error) {
			rows, err := q.ListLots(ctx, db.ListLotsParams{Search: f.Search, CompanyID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRow), err
		},
		count: func(ctx context.Context, q *db.Queries, f childFilter) (int64, error) {
			return q.CountLots(ctx, db.CountLotsParams{Search: f.Search, CompanyID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetLotActive(ctx, db.SetLotActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteLot(ctx, id)
		},
		restore:     (*db.Queries).RestoreLot,
		forceDelete: (*db.Queries).ForceDeleteLot,
		parentName:  companyName,
		setSettings: func(ctx context.Context, q *db.Queries, id int32, settings []byte) (childRow, error) {
			l, err := q.SetLotSettings(ctx, db.SetLotSettingsParams{ID: id, Settings: settings})
			return toRow(l), err
		},
	})
}

func lotName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		l, err := q.GetLotByIDWithTrashed(ctx, id)
		return l.Name, err
	}
}
