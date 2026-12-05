package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env:", err)
	}

	if len(os.Args) < 2 {
		fmt.Println("please pass argument like down or up")

		os.Exit(1)
	}

	arrgument := os.Args[1]

	dbUrl := os.Getenv("DB_URL")

	m, err := migrate.New(
		"file://db/migrations",
		dbUrl)

	if err != nil {
		log.Fatal(err)
	}

	switch arrgument {
	case "up":
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("nothing to migrate: database is up to date")
				return
			}
			log.Fatal(err)
		}

		fmt.Println("migration successfully up done")
	case "down":
		if err := m.Down(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				fmt.Println("nothing to roll back: no migrations applied")
				return
			}
			log.Fatal(err)
		}

		fmt.Println("migration successfully down done")
	case "status":
		version, dirty, err := m.Version()
		if errors.Is(err, migrate.ErrNilVersion) {
			fmt.Println("no migrations applied")
			return
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("version: %d, dirty: %t\n", version, dirty)
		if dirty {
			fmt.Printf("migration %d failed half-way. Fix the cause, then run:\n", version)
			if prev, ok := previousVersion(version); ok {
				fmt.Printf("  make migrateForce v=%d\n", prev)
			} else {
				fmt.Println("  make migrateForce v=-1   (it was the first migration)")
			}
		}
	case "force":
		// Clears a dirty state after a failed migration: pass the last version that applied cleanly.
		if len(os.Args) < 3 {
			log.Fatal("usage: force <version>  (the last migration that applied cleanly)")
		}
		version, err := strconv.Atoi(os.Args[2])
		if err != nil {
			log.Fatal("version must be a number: ", err)
		}
		if err := m.Force(version); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("forced version to %d (dirty flag cleared)\n", version)
	default:
		fmt.Println("Invalid Arrgument: use up, down, status or force <version>")
		os.Exit(1)
	}
}

// previousVersion returns the migration version just before v, read from db/migrations.
func previousVersion(v uint) (uint, bool) {
	files, err := filepath.Glob("db/migrations/*.up.sql")
	if err != nil {
		return 0, false
	}
	var best uint
	found := false
	for _, f := range files {
		n, err := strconv.ParseUint(strings.SplitN(filepath.Base(f), "_", 2)[0], 10, 64)
		if err != nil {
			continue
		}
		if uint(n) < v && uint(n) > best {
			best, found = uint(n), true
		}
	}
	return best, found
}
