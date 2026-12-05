package controllers

// Code below adapts each verification table to VerificationController.
// All six tables (and their sqlc params) share IdentityVerification's
// layout, so values convert directly between them.

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewIdentityVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "identity verification", "identity verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			return q.CreateIdentityVerification(ctx, p)
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			return q.GetIdentityVerificationByID(ctx, id)
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			return q.UpdateIdentityVerification(ctx, p)
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			return q.ListIdentityVerifications(ctx, p)
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountIdentityVerifications(ctx, p)
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteIdentityVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreIdentityVerification,
		forceDelete: (*db.Queries).ForceDeleteIdentityVerification,
	})
}

func NewEducationVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "education verification", "education verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateEducationVerification(ctx, db.CreateEducationVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetEducationVerificationByID(ctx, id)
			return db.IdentityVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateEducationVerification(ctx, db.UpdateEducationVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListEducationVerifications(ctx, db.ListEducationVerificationsParams(p))
			return mapSlice(rows, func(v db.EducationVerification) db.IdentityVerification { return db.IdentityVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountEducationVerifications(ctx, db.CountEducationVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteEducationVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreEducationVerification,
		forceDelete: (*db.Queries).ForceDeleteEducationVerification,
	})
}

func NewAddressVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "address verification", "address verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateAddressVerification(ctx, db.CreateAddressVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetAddressVerificationByID(ctx, id)
			return db.IdentityVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateAddressVerification(ctx, db.UpdateAddressVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListAddressVerifications(ctx, db.ListAddressVerificationsParams(p))
			return mapSlice(rows, func(v db.AddressVerification) db.IdentityVerification { return db.IdentityVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountAddressVerifications(ctx, db.CountAddressVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteAddressVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreAddressVerification,
		forceDelete: (*db.Queries).ForceDeleteAddressVerification,
	})
}

func NewPccVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "PCC verification", "PCC verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreatePccVerification(ctx, db.CreatePccVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetPccVerificationByID(ctx, id)
			return db.IdentityVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdatePccVerification(ctx, db.UpdatePccVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListPccVerifications(ctx, db.ListPccVerificationsParams(p))
			return mapSlice(rows, func(v db.PccVerification) db.IdentityVerification { return db.IdentityVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountPccVerifications(ctx, db.CountPccVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeletePccVerification(ctx, id)
		},
		restore:     (*db.Queries).RestorePccVerification,
		forceDelete: (*db.Queries).ForceDeletePccVerification,
	})
}

func NewEmploymentVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "employment verification", "employment verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateEmploymentVerification(ctx, db.CreateEmploymentVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetEmploymentVerificationByID(ctx, id)
			return db.IdentityVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateEmploymentVerification(ctx, db.UpdateEmploymentVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListEmploymentVerifications(ctx, db.ListEmploymentVerificationsParams(p))
			return mapSlice(rows, func(v db.EmploymentVerification) db.IdentityVerification { return db.IdentityVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountEmploymentVerifications(ctx, db.CountEmploymentVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteEmploymentVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreEmploymentVerification,
		forceDelete: (*db.Queries).ForceDeleteEmploymentVerification,
	})
}

func NewReferenceVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "reference verification", "reference verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateReferenceVerification(ctx, db.CreateReferenceVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetReferenceVerificationByID(ctx, id)
			return db.IdentityVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateReferenceVerification(ctx, db.UpdateReferenceVerificationParams(p))
			return db.IdentityVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListReferenceVerifications(ctx, db.ListReferenceVerificationsParams(p))
			return mapSlice(rows, func(v db.ReferenceVerification) db.IdentityVerification { return db.IdentityVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountReferenceVerifications(ctx, db.CountReferenceVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteReferenceVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreReferenceVerification,
		forceDelete: (*db.Queries).ForceDeleteReferenceVerification,
	})
}
