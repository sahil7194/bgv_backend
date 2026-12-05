package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
)

func NewTeamController(pool *pgxpool.Pool, q *db.Queries) *MasterController {
	toRes := func(t db.Team) resources.MasterResource {
		return resources.NewMasterResource(t.ID, t.Name, t.IsActive, t.CreatedAt, t.UpdatedAt, t.DeletedAt)
	}
	return newMasterController(pool, q, "team", "teams", 150, nameStore{
		create: func(ctx context.Context, q *db.Queries, name string) (resources.MasterResource, error) {
			t, err := q.CreateTeam(ctx, name)
			return toRes(t), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (resources.MasterResource, error) {
			t, err := q.GetTeamByID(ctx, id)
			return toRes(t), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text) (resources.MasterResource, error) {
			t, err := q.UpdateTeam(ctx, db.UpdateTeamParams{ID: id, Name: name})
			return toRes(t), err
		},
		list: func(ctx context.Context, q *db.Queries, f nameFilter) ([]resources.MasterResource, error) {
			rows, err := q.ListTeams(ctx, db.ListTeamsParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRes), err
		},
		count: func(ctx context.Context, q *db.Queries, f nameFilter) (int64, error) {
			return q.CountTeams(ctx, db.CountTeamsParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetTeamActive(ctx, db.SetTeamActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteTeam(ctx, id)
		},
		restore:     (*db.Queries).RestoreTeam,
		forceDelete: (*db.Queries).ForceDeleteTeam,
	})
}

// teamName is a lookup used for nested {id, name} relations.
func teamName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		t, err := q.GetTeamByIDWithTrashed(ctx, id)
		return t.Name, err
	}
}
