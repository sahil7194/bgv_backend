package controllers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	db "backend_bgv/db/sqlc"
)

// createCheck creates one verification record of a check type. Every table's
// create params share CreateIdentityVerificationParams' layout.
var createCheck = map[string]func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error{
	"identity": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateIdentityVerification(ctx, p)
		return err
	},
	"education": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateEducationVerification(ctx, db.CreateEducationVerificationParams(p))
		return err
	},
	"address": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateAddressVerification(ctx, db.CreateAddressVerificationParams(p))
		return err
	},
	"icr": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateIcrVerification(ctx, db.CreateIcrVerificationParams(p))
		return err
	},
	"pcc": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreatePccVerification(ctx, db.CreatePccVerificationParams(p))
		return err
	},
	"employment": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateEmploymentVerification(ctx, db.CreateEmploymentVerificationParams(p))
		return err
	},
	"reference": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateReferenceVerification(ctx, db.CreateReferenceVerificationParams(p))
		return err
	},
	"document": func(ctx context.Context, q *db.Queries, p db.CreateIdentityVerificationParams) error {
		_, err := q.CreateDocumentVerification(ctx, db.CreateDocumentVerificationParams(p))
		return err
	},
}

// checkKind maps a lot settings name to a check type: "education_verification",
// "education_verifications", "Education" and "education" all mean education.
// Names that are not one of the eight check types return "".
func checkKind(name string) string {
	k := strings.ToLower(strings.TrimSpace(name))
	k = strings.ReplaceAll(k, "-", "_")
	k = strings.TrimSuffix(k, "_verifications")
	k = strings.TrimSuffix(k, "_verification")
	if _, ok := createCheck[k]; ok {
		return k
	}
	return ""
}

// lotCheckCounts reads how many records of each check type a lot's settings ask
// for: settings.verifications.<name>.count. Unknown names and counts below 1 are skipped.
func lotCheckCounts(settings []byte) (map[string]int, error) {
	var s struct {
		Verifications map[string]struct {
			Count *float64 `json:"count"`
		} `json:"verifications"`
	}
	if len(settings) == 0 {
		return nil, nil
	}
	if err := json.Unmarshal(settings, &s); err != nil {
		return nil, fmt.Errorf("lot settings: %w", err)
	}
	counts := map[string]int{}
	for name, v := range s.Verifications {
		kind := checkKind(name)
		if kind == "" || v.Count == nil || *v.Count < 1 {
			continue
		}
		counts[kind] += int(*v.Count)
	}
	return counts, nil
}

// createLotChecks creates the employee's verification records from their lot's
// settings, all in the "New" (pending) status and not yet initiated. It returns
// how many of each type were created.
func createLotChecks(ctx context.Context, q *db.Queries, e db.Employee) (map[string]int, error) {
	if !e.LotID.Valid {
		return nil, nil
	}
	lot, err := q.GetLotByID(ctx, e.LotID.Int32)
	if err != nil {
		return nil, err
	}
	counts, err := lotCheckCounts(lot.Settings)
	if err != nil || len(counts) == 0 {
		return nil, err
	}

	status, err := q.GetInitialVerificationStatus(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fieldErrors{"lot_id": "the lot's settings add verifications, but no active verification status of type pending exists to start them in"}
	}
	if err != nil {
		return nil, err
	}

	for _, kind := range verificationKinds {
		for i := 0; i < counts[kind]; i++ {
			p := db.CreateIdentityVerificationParams{EmployeeID: e.ID, VerificationStatusID: status}
			if err := createCheck[kind](ctx, q, p); err != nil {
				return nil, fmt.Errorf("create %s verification: %w", kind, err)
			}
		}
	}
	return counts, nil
}
