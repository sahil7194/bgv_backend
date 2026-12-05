package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewLevelController(pool *pgxpool.Pool, q *db.Queries) *ChildController {
	toRow := func(l db.Level) childRow {
		return childRow{ID: l.ID, Name: l.Name, ParentID: l.TeamID, IsActive: l.IsActive, CreatedAt: l.CreatedAt, UpdatedAt: l.UpdatedAt, DeletedAt: l.DeletedAt}
	}
	return newChildController(pool, q, "level", "levels", "team", 150, childStore{
		create: func(ctx context.Context, q *db.Queries, name string, parentID int32) (childRow, error) {
			l, err := q.CreateLevel(ctx, db.CreateLevelParams{Name: name, TeamID: parentID})
			return toRow(l), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (childRow, error) {
			l, err := q.GetLevelByID(ctx, id)
			return toRow(l), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text, parentID pgtype.Int4) (childRow, error) {
			l, err := q.UpdateLevel(ctx, db.UpdateLevelParams{ID: id, Name: name, TeamID: parentID})
			return toRow(l), err
		},
		list: func(ctx context.Context, q *db.Queries, f childFilter) ([]childRow, error) {
			rows, err := q.ListLevels(ctx, db.ListLevelsParams{Search: f.Search, TeamID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRow), err
		},
		count: func(ctx context.Context, q *db.Queries, f childFilter) (int64, error) {
			return q.CountLevels(ctx, db.CountLevelsParams{Search: f.Search, TeamID: f.ParentID, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetLevelActive(ctx, db.SetLevelActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteLevel(ctx, id)
		},
		restore:     (*db.Queries).RestoreLevel,
		forceDelete: (*db.Queries).ForceDeleteLevel,
		parentName:  teamName,
	})
}

func levelName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		l, err := q.GetLevelByIDWithTrashed(ctx, id)
		return l.Name, err
	}
}
