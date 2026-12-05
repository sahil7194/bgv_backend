// Command seeder inserts test data for local development.
//
//	make dbSeed
//
// It is safe to run more than once: a user whose email already exists is skipped.
//
// Every seeded user's password is: Password@123
package main

import (
	"context"
	"errors"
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
}

var users = []seedUser{
	{"Admin", "User", "male", "1990-01-15", "admin@example.com", "9000000001", true},
	{"Priya", "Sharma", "female", "1993-04-22", "priya.sharma@example.com", "9000000002", true},
	{"Rahul", "Verma", "male", "1995-08-10", "rahul.verma@example.com", "9000000003", true},
	{"Sneha", "Patil", "female", "1997-11-05", "sneha.patil@example.com", "9000000004", true},
	{"Amit", "Kulkarni", "male", "1992-02-28", "amit.kulkarni@example.com", "9000000005", false}, // inactive: login should be refused
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file loaded:", err)
	}

	pool := config.ConnectDB()
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := seedUsers(ctx, db.New(pool)); err != nil {
		log.Fatal("seeding users failed: ", err)
	}
	fmt.Println("seeding done")
}

func seedUsers(ctx context.Context, q *db.Queries) error {
	hash, err := utils.HashPassword(testPassword)
	if err != nil {
		return err
	}

	created, skipped := 0, 0
	for _, u := range users {
		_, err := q.GetUserByEmail(ctx, u.Email)
		if err == nil {
			skipped++
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("lookup %s: %w", u.Email, err)
		}

		dob, err := time.Parse("2006-01-02", u.DOB)
		if err != nil {
			return fmt.Errorf("bad date for %s: %w", u.Email, err)
		}

		row, err := q.CreateUser(ctx, db.CreateUserParams{
			FirstName:   u.FirstName,
			LastName:    pgtype.Text{String: u.LastName, Valid: true},
			Gender:      pgtype.Text{String: u.Gender, Valid: true},
			DateOfBirth: pgtype.Date{Time: dob, Valid: true},
			Email:       u.Email,
			Mobile:      pgtype.Text{String: u.Mobile, Valid: true},
			Password:    hash,
		})
		if err != nil {
			return fmt.Errorf("create %s: %w", u.Email, err)
		}

		if !u.Active {
			if err := q.SetUserActive(ctx, db.SetUserActiveParams{ID: row.ID, IsActive: false}); err != nil {
				return fmt.Errorf("deactivate %s: %w", u.Email, err)
			}
		}
		created++
	}

	fmt.Printf("users: %d created, %d already existed\n", created, skipped)
	return nil
}
