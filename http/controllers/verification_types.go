package controllers

// Code below adapts each verification table to VerificationController.
// All eight tables' sqlc params share IdentityVerification's layout and convert
// directly. Rows do not (each table has its own form fields), so only the
// shared base columns are copied into an IdentityVerification.

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	db "backend_bgv/db/sqlc"
)

func NewIdentityVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "identity verification", "identity verifications", "identity_verifications", verificationStore{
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
	return newVerificationController(pool, q, "education verification", "education verifications", "education_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateEducationVerification(ctx, db.CreateEducationVerificationParams(p))
			return fromEducationVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetEducationVerificationByID(ctx, id)
			return fromEducationVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateEducationVerification(ctx, db.UpdateEducationVerificationParams(p))
			return fromEducationVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListEducationVerifications(ctx, db.ListEducationVerificationsParams(p))
			return mapSlice(rows, func(v db.EducationVerification) db.IdentityVerification { return fromEducationVerification(v) }), err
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
	return newVerificationController(pool, q, "address verification", "address verifications", "address_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateAddressVerification(ctx, db.CreateAddressVerificationParams(p))
			return fromAddressVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetAddressVerificationByID(ctx, id)
			return fromAddressVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateAddressVerification(ctx, db.UpdateAddressVerificationParams(p))
			return fromAddressVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListAddressVerifications(ctx, db.ListAddressVerificationsParams(p))
			return mapSlice(rows, func(v db.AddressVerification) db.IdentityVerification { return fromAddressVerification(v) }), err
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
	return newVerificationController(pool, q, "PCC verification", "PCC verifications", "pcc_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreatePccVerification(ctx, db.CreatePccVerificationParams(p))
			return fromPccVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetPccVerificationByID(ctx, id)
			return fromPccVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdatePccVerification(ctx, db.UpdatePccVerificationParams(p))
			return fromPccVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListPccVerifications(ctx, db.ListPccVerificationsParams(p))
			return mapSlice(rows, func(v db.PccVerification) db.IdentityVerification { return fromPccVerification(v) }), err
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
	return newVerificationController(pool, q, "employment verification", "employment verifications", "employment_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateEmploymentVerification(ctx, db.CreateEmploymentVerificationParams(p))
			return fromEmploymentVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetEmploymentVerificationByID(ctx, id)
			return fromEmploymentVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateEmploymentVerification(ctx, db.UpdateEmploymentVerificationParams(p))
			return fromEmploymentVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListEmploymentVerifications(ctx, db.ListEmploymentVerificationsParams(p))
			return mapSlice(rows, func(v db.EmploymentVerification) db.IdentityVerification { return fromEmploymentVerification(v) }), err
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
	return newVerificationController(pool, q, "reference verification", "reference verifications", "reference_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateReferenceVerification(ctx, db.CreateReferenceVerificationParams(p))
			return fromReferenceVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetReferenceVerificationByID(ctx, id)
			return fromReferenceVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateReferenceVerification(ctx, db.UpdateReferenceVerificationParams(p))
			return fromReferenceVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListReferenceVerifications(ctx, db.ListReferenceVerificationsParams(p))
			return mapSlice(rows, func(v db.ReferenceVerification) db.IdentityVerification { return fromReferenceVerification(v) }), err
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

func NewIcrVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "ICR verification", "ICR verifications", "icr_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateIcrVerification(ctx, db.CreateIcrVerificationParams(p))
			return fromIcrVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetIcrVerificationByID(ctx, id)
			return fromIcrVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateIcrVerification(ctx, db.UpdateIcrVerificationParams(p))
			return fromIcrVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListIcrVerifications(ctx, db.ListIcrVerificationsParams(p))
			return mapSlice(rows, func(v db.IcrVerification) db.IdentityVerification { return fromIcrVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountIcrVerifications(ctx, db.CountIcrVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteIcrVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreIcrVerification,
		forceDelete: (*db.Queries).ForceDeleteIcrVerification,
	})
}

func NewDocumentVerificationController(pool *pgxpool.Pool, q *db.Queries) *VerificationController {
	return newVerificationController(pool, q, "document verification", "document verifications", "document_verifications", verificationStore{
		create: func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.CreateDocumentVerification(ctx, db.CreateDocumentVerificationParams(p))
			return fromDocumentVerification(v), err
		},
		get: func(ctx context.Context, q *db.Queries, id int32) (db.IdentityVerification, error) {
			v, err := q.GetDocumentVerificationByID(ctx, id)
			return fromDocumentVerification(v), err
		},
		update: func(ctx context.Context, q *db.Queries, p db.UpdateIdentityVerificationParams) (db.IdentityVerification, error) {
			v, err := q.UpdateDocumentVerification(ctx, db.UpdateDocumentVerificationParams(p))
			return fromDocumentVerification(v), err
		},
		list: func(ctx context.Context, q *db.Queries, p db.ListIdentityVerificationsParams) ([]db.IdentityVerification, error) {
			rows, err := q.ListDocumentVerifications(ctx, db.ListDocumentVerificationsParams(p))
			return mapSlice(rows, func(v db.DocumentVerification) db.IdentityVerification { return fromDocumentVerification(v) }), err
		},
		count: func(ctx context.Context, q *db.Queries, p db.CountIdentityVerificationsParams) (int64, error) {
			return q.CountDocumentVerifications(ctx, db.CountDocumentVerificationsParams(p))
		},
		delete: func(ctx context.Context, q *db.Queries, id int32) error {
			return q.DeleteDocumentVerification(ctx, id)
		},
		restore:     (*db.Queries).RestoreDocumentVerification,
		forceDelete: (*db.Queries).ForceDeleteDocumentVerification,
	})
}

func fromEducationVerification(v db.EducationVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromAddressVerification(v db.AddressVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromPccVerification(v db.PccVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromEmploymentVerification(v db.EmploymentVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromReferenceVerification(v db.ReferenceVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromIcrVerification(v db.IcrVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}

func fromDocumentVerification(v db.DocumentVerification) db.IdentityVerification {
	return db.IdentityVerification{ID: v.ID, EmployeeID: v.EmployeeID, VerificationStatusID: v.VerificationStatusID,
		ClientReview: v.ClientReview, InitiatedAt: v.InitiatedAt, CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt, DeletedAt: v.DeletedAt}
}
