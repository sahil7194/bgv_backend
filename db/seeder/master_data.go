package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var addressTypes = []string{"Permanent", "Current", "Previous", "Office", "Communication"}

var contactTypes = []string{"Primary SPOC", "HR", "Billing", "Escalation", "Technical"}

// teamLevels: each team and its levels, most junior first.
var teamLevels = []struct {
	Team   string
	Levels []string
}{
	{"Admin", []string{"Admin", "Super Admin"}},
	{"Operations", []string{"Executive", "Senior Executive", "Team Lead", "Manager"}},
	{"Quality Assurance", []string{"QA Executive", "QA Lead", "QA Manager"}},
	{"Client Servicing", []string{"Executive", "Key Account Manager", "Manager"}},
	{"Sales", []string{"Executive", "Manager"}},
	{"Accounts", []string{"Executive", "Manager"}},
}

// verificationStatuses: title, description, type, show_on_report, status_type.
// type groups statuses (pending, in_progress, insufficient, on_hold, closed);
// show_on_report is the wording printed on the client report; status_type says
// what the status applies to: "verification" (a single check) or "employee"
// (the employee's overall case).
//
// New checks start in the first "verification" status of type pending (New), new
// employees in the first "employee" status of type pending (Created).
var verificationStatuses = [][5]string{
	{"New", "Check received, work not started", "pending", "Pending", "verification"},
	{"In Progress", "Verification is being worked on", "in_progress", "In Progress", "verification"},
	{"Sent to Vendor", "Field or vendor verification initiated", "in_progress", "In Progress", "verification"},
	{"Insufficiency Raised", "Waiting for missing documents or details from the client", "insufficient", "Insufficient", "verification"},
	{"Insufficiency Cleared", "Client provided the missing information", "in_progress", "In Progress", "verification"},
	{"On Hold", "Paused at the client's request", "on_hold", "On Hold", "verification"},
	{"QA Pending", "Completed and waiting for quality review", "in_progress", "In Progress", "verification"},
	{"Verified Clear", "Information verified, no discrepancy", "closed", "Clear", "verification"},
	{"Minor Discrepancy", "Verified with minor differences", "closed", "Minor Discrepancy", "verification"},
	{"Major Discrepancy", "Verified with significant differences", "closed", "Major Discrepancy", "verification"},
	{"Unable to Verify", "Source did not respond or could not confirm", "closed", "Unable to Verify", "verification"},
	{"Stopped", "Check stopped by the client", "closed", "Stopped", "verification"},

	{"Created", "Employee added, checks not started", "pending", "Created", "employee"},
	{"Submitted", "Candidate submitted the verification form", "in_progress", "Submitted", "employee"},
	{"Insufficient", "Waiting for missing documents or details for one or more checks", "insufficient", "Insufficient", "employee"},
	{"Pending", "Checks are being worked on", "in_progress", "Pending", "employee"},
	{"Verified", "All checks completed", "closed", "Verified", "employee"},
}

var (
	addressTypesTable  = table{name: "address_types", key: "name"}
	contactTypesTable  = table{name: "contact_types", key: "name"}
	teamsTable         = table{name: "teams", key: "name"}
	levelsTable        = table{name: "levels", key: "name", parent: "team_id"}
	verificationStatus = table{name: "verification_statuses", key: "title", extra: []string{"description", "type", "show_on_report", "status_type"}}
)

// seedMasterData seeds the lookup tables. It returns team and level ids
// (levels keyed by "team/level") for seeding users.
func seedMasterData(ctx context.Context, tx pgx.Tx) (teamIDs map[string]int32, levelIDs map[string]int32, err error) {
	if _, err = upsert(ctx, tx, addressTypesTable, 0, names(addressTypes)); err != nil {
		return
	}
	if _, err = upsert(ctx, tx, contactTypesTable, 0, names(contactTypes)); err != nil {
		return
	}

	recs := make([]record, len(verificationStatuses))
	for i, s := range verificationStatuses {
		recs[i] = record{key: s[0], extra: []any{s[1], s[2], s[3], s[4]}}
	}
	statusIDs, err := upsert(ctx, tx, verificationStatus, 0, recs)
	if err != nil {
		return
	}
	if err = backfillEmployeeStatus(ctx, tx, statusIDs["Created"]); err != nil {
		return
	}

	teams := make([]string, len(teamLevels))
	for i, t := range teamLevels {
		teams[i] = t.Team
	}
	if teamIDs, err = upsert(ctx, tx, teamsTable, 0, names(teams)); err != nil {
		return
	}
	levelIDs = map[string]int32{}
	for _, t := range teamLevels {
		ids, lerr := upsert(ctx, tx, levelsTable, teamIDs[t.Team], names(t.Levels))
		if lerr != nil {
			return nil, nil, fmt.Errorf("%s: %w", t.Team, lerr)
		}
		for name, id := range ids {
			levelIDs[t.Team+"/"+name] = id
		}
	}
	return teamIDs, levelIDs, nil
}

// backfillEmployeeStatus puts employees that have no status yet (rows from before
// employees.verification_status_id existed) in the initial status, Created.
func backfillEmployeeStatus(ctx context.Context, tx pgx.Tx, createdID int32) error {
	if createdID == 0 {
		return fmt.Errorf("employee status %q was not seeded", "Created")
	}
	tag, err := tx.Exec(ctx,
		"UPDATE employees SET verification_status_id = $1, updated_at = NOW() WHERE verification_status_id IS NULL",
		createdID)
	if err != nil {
		return fmt.Errorf("employees: set initial status: %w", err)
	}
	statsFor("employees (no status)").updated += int(tag.RowsAffected())
	return nil
}
