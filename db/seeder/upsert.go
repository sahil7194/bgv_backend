package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// table describes a master table for upsert: rows are matched on key
// (case-insensitively) within the same parent, and extra columns are kept in sync.
type table struct {
	name   string
	key    string   // natural key column, e.g. "name" or "title"
	parent string   // parent foreign-key column, "" for top-level tables
	extra  []string // other columns the seed sets
}

// record is one seeded row: its key value and the values of table.extra, in order.
type record struct {
	key   string
	extra []any
}

type counts struct{ created, updated, unchanged int }

var stats = map[string]*counts{}
var statsOrder []string

func statsFor(name string) *counts {
	c, ok := stats[name]
	if !ok {
		c = &counts{}
		stats[name] = c
		statsOrder = append(statsOrder, name)
	}
	return c
}

func names(ns []string) []record {
	recs := make([]record, len(ns))
	for i, n := range ns {
		recs[i] = record{key: n}
	}
	return recs
}

// upsert creates each record that does not exist yet and updates the ones that do
// (only when a value actually changed). It returns the id of every record by key.
//
// Matching ignores case and prefers live rows; a row that only exists soft-deleted
// is updated but stays deleted, so seeding never brings back what someone removed.
func upsert(ctx context.Context, tx pgx.Tx, t table, parentID int32, recs []record) (map[string]int32, error) {
	ident := pgx.Identifier{t.name}.Sanitize()
	c := statsFor(t.name)

	where, args := "TRUE", []any{}
	if t.parent != "" {
		where, args = pgx.Identifier{t.parent}.Sanitize()+" = $1", []any{parentID}
	}
	rows, err := tx.Query(ctx, fmt.Sprintf(
		"SELECT id, %s FROM %s WHERE %s ORDER BY (deleted_at IS NOT NULL), id",
		pgx.Identifier{t.key}.Sanitize(), ident, where), args...)
	if err != nil {
		return nil, fmt.Errorf("%s: load: %w", t.name, err)
	}
	existing := map[string]int32{}
	for rows.Next() {
		var id int32
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			rows.Close()
			return nil, fmt.Errorf("%s: scan: %w", t.name, err)
		}
		if _, dup := existing[strings.ToLower(key)]; !dup {
			existing[strings.ToLower(key)] = id
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: load: %w", t.name, err)
	}

	cols := append([]string{t.key}, t.extra...)
	quoted := make([]string, len(cols))
	for i, col := range cols {
		quoted[i] = pgx.Identifier{col}.Sanitize()
	}

	ids := map[string]int32{}
	seen := map[string]bool{}
	batch := &pgx.Batch{}
	for _, r := range recs {
		lk := strings.ToLower(r.key)
		if seen[lk] {
			continue
		}
		seen[lk] = true
		vals := append([]any{r.key}, r.extra...)

		if id, ok := existing[lk]; ok {
			ids[r.key] = id
			set := make([]string, len(cols))
			changed := make([]string, len(cols))
			for i := range cols {
				set[i] = fmt.Sprintf("%s = $%d", quoted[i], i+1)
				changed[i] = fmt.Sprintf("%s IS DISTINCT FROM $%d", quoted[i], i+1)
			}
			sql := fmt.Sprintf("UPDATE %s SET %s, updated_at = NOW() WHERE id = $%d AND (%s)",
				ident, strings.Join(set, ", "), len(cols)+1, strings.Join(changed, " OR "))
			batch.Queue(sql, append(vals, id)...).Exec(func(tag pgconn.CommandTag) error {
				if tag.RowsAffected() > 0 {
					c.updated++
				} else {
					c.unchanged++
				}
				return nil
			})
			continue
		}

		insCols, insVals := quoted, vals
		if t.parent != "" {
			insCols = append(append([]string{}, quoted...), pgx.Identifier{t.parent}.Sanitize())
			insVals = append(append([]any{}, vals...), parentID)
		}
		ph := make([]string, len(insVals))
		for i := range ph {
			ph[i] = fmt.Sprintf("$%d", i+1)
		}
		key := r.key
		sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) RETURNING id",
			ident, strings.Join(insCols, ", "), strings.Join(ph, ", "))
		batch.Queue(sql, insVals...).QueryRow(func(row pgx.Row) error {
			var id int32
			if err := row.Scan(&id); err != nil {
				return err
			}
			ids[key] = id
			c.created++
			return nil
		})
	}

	if batch.Len() > 0 {
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return nil, fmt.Errorf("%s: write: %w", t.name, err)
		}
	}
	return ids, nil
}
