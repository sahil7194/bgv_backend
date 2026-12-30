// Command seeder fills the master data and test users for local development.
//
//	make dbSeed              master data and test users (local development)
//	make dbSeedMaster        master data only (staging, production)
//
// The -master-only flag (dbSeedMaster) skips the test users, so it is safe on a
// deployed database: it adds the statuses the API needs, such as the employee
// status "Created" that new employees start in and the invite list shows.
//
// Every table is seeded with create-or-update: a row that already exists (matched
// by name, case-insensitively, under the same parent) is updated only if a seeded
// value changed, and a missing row is created. Running it again is safe.
//
// Seeded: countries; India's states, districts and talukas (LGD data, see
// india_data.go); address types; contact types; verification statuses (check and
// employee statuses, see master_data.go); teams and
// levels; test users. Employees with no status are put in "Created".
//
// Every seeded user's password is: Password@123 (set only when the user is created).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/joho/godotenv"

	"backend_bgv/config"
	db "backend_bgv/db/sqlc"
	"backend_bgv/utils"
)

const testPassword = "Password@123"

type seedUser struct {
	FirstName string
	LastName  string
	Gender    string
	DOB       string // YYYY-MM-DD
	Email     string
	Mobile    string
	Active    bool
	Team      string
	Level     string
}

var users = []seedUser{
	{"Admin", "User", "male", "1990-01-15", "admin@example.com", "9000000001", true, "Admin", "Super Admin"},
	{"Priya", "Sharma", "female", "1993-04-22", "priya.sharma@example.com", "9000000002", true, "Operations", "Manager"},
	{"Rahul", "Verma", "male", "1995-08-10", "rahul.verma@example.com", "9000000003", true, "Operations", "Executive"},
	{"Sneha", "Patil", "female", "1997-11-05", "sneha.patil@example.com", "9000000004", true, "Quality Assurance", "QA Executive"},
	{"Amit", "Kulkarni", "male", "1992-02-28", "amit.kulkarni@example.com", "9000000005", false, "Client Servicing", "Executive"}, // inactive: login should be refused
}

func main() {
	masterOnly := flag.Bool("master-only", false, "seed master data only, without the test users")
	flag.Parse()

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded:", err)
	}

	pool := config.ConnectDB()
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// One transaction: a failed run leaves the database as it was.
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := seedGeography(ctx, tx); err != nil {
			return fmt.Errorf("geography: %w", err)
		}
		teamIDs, levelIDs, err := seedMasterData(ctx, tx)
		if err != nil {
			return fmt.Errorf("master data: %w", err)
		}
		if *masterOnly {
			return nil
		}
		if err := seedUsers(ctx, db.New(tx), teamIDs, levelIDs); err != nil {
			return fmt.Errorf("users: %w", err)
		}
		return nil
	})
	if err != nil {
		log.Fatal("seeding failed: ", err)
	}

	for _, name := range statsOrder {
		c := stats[name]
		fmt.Printf("%-22s %5d created, %5d updated, %5d unchanged\n", name+":", c.created, c.updated, c.unchanged)
	}
	fmt.Println("seeding done")
}

func seedUsers(ctx context.Context, q *db.Queries, teamIDs, levelIDs map[string]int32) error {
	hash, err := utils.HashPassword(testPassword)
	if err != nil {
		return err
	}
	c := statsFor("users")

	for _, u := range users {
		dob, err := time.Parse("2006-01-02", u.DOB)
		if err != nil {
			return fmt.Errorf("bad date for %s: %w", u.Email, err)
		}
		teamID, ok := teamIDs[u.Team]
		if !ok {
			return fmt.Errorf("%s: unknown team %q", u.Email, u.Team)
		}
		levelID, ok := levelIDs[u.Team+"/"+u.Level]
		if !ok {
			return fmt.Errorf("%s: unknown level %q in team %q", u.Email, u.Level, u.Team)
		}

		existing, err := q.GetUserByEmail(ctx, u.Email)
		switch {
		case err == nil:
			if userUnchanged(existing, u, dob, teamID, levelID) {
				c.unchanged++
				continue
			}
			row, err := q.UpdateUser(ctx, db.UpdateUserParams{
				ID:          existing.ID,
				FirstName:   pgtype.Text{String: u.FirstName, Valid: true},
				LastName:    pgtype.Text{String: u.LastName, Valid: true},
				Gender:      pgtype.Text{String: u.Gender, Valid: true},
				DateOfBirth: pgtype.Date{Time: dob, Valid: true},
				Mobile:      pgtype.Text{String: u.Mobile, Valid: true},
				TeamID:      pgtype.Int4{Int32: teamID, Valid: true},
				LevelID:     pgtype.Int4{Int32: levelID, Valid: true},
			})
			if err != nil {
				return fmt.Errorf("update %s: %w", u.Email, err)
			}
			if row.IsActive != u.Active {
				if err := q.SetUserActive(ctx, db.SetUserActiveParams{ID: row.ID, IsActive: u.Active}); err != nil {
					return fmt.Errorf("set active %s: %w", u.Email, err)
				}
			}
			c.updated++
		case errors.Is(err, pgx.ErrNoRows):
			row, err := q.CreateUser(ctx, db.CreateUserParams{
				FirstName:   u.FirstName,
				LastName:    pgtype.Text{String: u.LastName, Valid: true},
				Gender:      pgtype.Text{String: u.Gender, Valid: true},
				DateOfBirth: pgtype.Date{Time: dob, Valid: true},
				Email:       u.Email,
				Mobile:      pgtype.Text{String: u.Mobile, Valid: true},
				Password:    hash,
				TeamID:      pgtype.Int4{Int32: teamID, Valid: true},
				LevelID:     pgtype.Int4{Int32: levelID, Valid: true},
			})
			if err != nil {
				return fmt.Errorf("create %s: %w", u.Email, err)
			}
			if row.IsActive != u.Active {
				if err := q.SetUserActive(ctx, db.SetUserActiveParams{ID: row.ID, IsActive: u.Active}); err != nil {
					return fmt.Errorf("set active %s: %w", u.Email, err)
				}
			}
			c.created++
		default:
			return fmt.Errorf("lookup %s: %w", u.Email, err)
		}
	}
	return nil
}

// userUnchanged reports whether the stored user already matches every seeded value,
// so a re-run leaves the row (and its updated_at) alone.
func userUnchanged(e db.GetUserByEmailRow, u seedUser, dob time.Time, teamID, levelID int32) bool {
	return e.FirstName == u.FirstName &&
		e.LastName.Valid && e.LastName.String == u.LastName &&
		e.Gender.Valid && e.Gender.String == u.Gender &&
		e.DateOfBirth.Valid && e.DateOfBirth.Time.Format("2006-01-02") == dob.Format("2006-01-02") &&
		e.Mobile.Valid && e.Mobile.String == u.Mobile &&
		e.TeamID.Valid && e.TeamID.Int32 == teamID &&
		e.LevelID.Valid && e.LevelID.Int32 == levelID &&
		e.IsActive == u.Active
}
