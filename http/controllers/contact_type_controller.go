package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
)

func NewContactTypeController(pool *pgxpool.Pool, q *db.Queries) *MasterController {
	toRes := func(t db.ContactType) resources.MasterResource {
		return resources.NewMasterResource(t.ID, t.Name, t.IsActive, t.CreatedAt, t.UpdatedAt, t.DeletedAt)
	}
	return newMasterController(pool, q, "contact type", "contact types", 100, nameStore{
		create: func(ctx context.Context, q *db.Queries, name string) (resources.MasterResource, error) {
			t, err := q.CreateContactType(ctx, name)
			return toRes(t), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (resources.MasterResource, error) {
			t, err := q.GetContactTypeByID(ctx, id)
			return toRes(t), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text) (resources.MasterResource, error) {
			t, err := q.UpdateContactType(ctx, db.UpdateContactTypeParams{ID: id, Name: name})
			return toRes(t), err
		},
		list: func(ctx context.Context, q *db.Queries, f nameFilter) ([]resources.MasterResource, error) {
			rows, err := q.ListContactTypes(ctx, db.ListContactTypesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRes), err
		},
		count: func(ctx context.Context, q *db.Queries, f nameFilter) (int64, error) {
			return q.CountContactTypes(ctx, db.CountContactTypesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetContactTypeActive(ctx, db.SetContactTypeActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteContactType(ctx, id)
		},
		restore:     (*db.Queries).RestoreContactType,
		forceDelete: (*db.Queries).ForceDeleteContactType,
	})
}

// contactTypeName is a lookup used for nested {id, name} relations.
func contactTypeName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		t, err := q.GetContactTypeByIDWithTrashed(ctx, id)
		return t.Name, err
	}
}
