package controllers

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
	"backend_bgv/http/resources"
)

func NewAddressTypeController(pool *pgxpool.Pool, q *db.Queries) *MasterController {
	toRes := func(t db.AddressType) resources.MasterResource {
		return resources.NewMasterResource(t.ID, t.Name, t.IsActive, t.CreatedAt, t.UpdatedAt, t.DeletedAt)
	}
	return newMasterController(pool, q, "address type", "address types", 100, nameStore{
		create: func(ctx context.Context, q *db.Queries, name string) (resources.MasterResource, error) {
			t, err := q.CreateAddressType(ctx, name)
			return toRes(t), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (resources.MasterResource, error) {
			t, err := q.GetAddressTypeByID(ctx, id)
			return toRes(t), err
		},
		update: func(ctx context.Context, q *db.Queries, id int32, name pgtype.Text) (resources.MasterResource, error) {
			t, err := q.UpdateAddressType(ctx, db.UpdateAddressTypeParams{ID: id, Name: name})
			return toRes(t), err
		},
		list: func(ctx context.Context, q *db.Queries, f nameFilter) ([]resources.MasterResource, error) {
			rows, err := q.ListAddressTypes(ctx, db.ListAddressTypesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed, Limit: f.Limit, Offset: f.Offset})
			return mapSlice(rows, toRes), err
		},
		count: func(ctx context.Context, q *db.Queries, f nameFilter) (int64, error) {
			return q.CountAddressTypes(ctx, db.CountAddressTypesParams{Search: f.Search, IsActive: f.IsActive, Trashed: f.Trashed})
		},
		setActive: func(ctx context.Context, q *db.Queries, id int32, active bool) error {
			return q.SetAddressTypeActive(ctx, db.SetAddressTypeActiveParams{ID: id, IsActive: active})
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteAddressType(ctx, id)
		},
		restore:     (*db.Queries).RestoreAddressType,
		forceDelete: (*db.Queries).ForceDeleteAddressType,
	})
}

// addressTypeName is a lookup used for nested {id, name} relations.
func addressTypeName(q *db.Queries) func(context.Context, int32) (string, error) {
	return func(ctx context.Context, id int32) (string, error) {
		t, err := q.GetAddressTypeByIDWithTrashed(ctx, id)
		return t.Name, err
	}
}
