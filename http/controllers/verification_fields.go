package controllers

// Type-specific verification columns (verification_fields_list.go) on top of the
// shared sqlc queries: validated from the raw request body, written in the same
// transaction as the base row, and read back into the resource.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"backend_bgv/http/requests"
	"backend_bgv/http/resources"
	"backend_bgv/utils"
)

// rowQuerier is a pool or a transaction.
type rowQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type fieldKind int

const (
	fText      fieldKind = iota // string, at most max characters
	fBool                       // NOT NULL DEFAULT FALSE: null stores false
	fDate                       // DD-MM-YYYY, like every other date in the API
	fTimestamp                  // YYYY-MM-DDTHH:MM:SS
	fNumeric                    // amount >= 0, two decimals
	fYear                       // four-digit year
	fRef                        // <name>_id: id of a row in refTable; read back as <name>: {id, name} too
	fFile                       // path returned by POST /api/uploads
	fFiles                      // array of such paths (JSONB, NOT NULL DEFAULT '[]': null stores [])
	fSecret                     // encrypted at rest; returned only by show
)

type fieldDef struct {
	col      string
	kind     fieldKind
	max      int
	refTable string
}

const maxFilesPerField = 20

// filePathPattern matches what UploadController returns.
var filePathPattern = regexp.MustCompile(`^uploads/[A-Za-z0-9][A-Za-z0-9._-]{0,200}$`)

// refName strips `_id`: state_id -> state.
func (f fieldDef) refName() string { return strings.TrimSuffix(f.col, "_id") }

// parseFields validates the type-specific keys present in body and returns
// column -> value for an UPDATE. Keys that are absent are left untouched.
func parseFields(table string, body map[string]json.RawMessage, secrets *utils.Cipher) (map[string]any, map[string]string, error) {
	values := map[string]any{}
	errs := map[string]string{}
	for _, f := range verificationFields[table] {
		raw, ok := body[f.col]
		if !ok {
			continue
		}
		isNull := bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
		switch f.kind {
		case fBool:
			var b bool
			if !isNull && json.Unmarshal(raw, &b) != nil {
				errs[f.col] = f.col + " must be true or false"
				continue
			}
			values[f.col] = b
		case fFiles:
			paths := []string{}
			if !isNull && json.Unmarshal(raw, &paths) != nil {
				errs[f.col] = f.col + " must be a list of uploaded file paths"
				continue
			}
			if len(paths) > maxFilesPerField {
				errs[f.col] = fmt.Sprintf("%s may hold at most %d files", f.col, maxFilesPerField)
				continue
			}
			bad := false
			for _, p := range paths {
				bad = bad || !filePathPattern.MatchString(p)
			}
			if bad {
				errs[f.col] = f.col + " must only hold paths returned by /api/uploads"
				continue
			}
			js, _ := json.Marshal(paths)
			values[f.col] = string(js)
		case fRef:
			if isNull {
				values[f.col] = nil
				continue
			}
			var n float64
			if json.Unmarshal(raw, &n) != nil || n <= 0 || n != math.Trunc(n) || n > math.MaxInt32 {
				errs[f.col] = f.col + " must be a positive integer"
				continue
			}
			values[f.col] = int32(n)
		case fNumeric:
			if isNull {
				values[f.col] = nil
				continue
			}
			var n float64
			if json.Unmarshal(raw, &n) != nil || n < 0 || n >= 1e10 {
				errs[f.col] = f.col + " must be a number from 0 to 9999999999.99"
				continue
			}
			values[f.col] = math.Round(n*100) / 100
		case fYear:
			if isNull {
				values[f.col] = nil
				continue
			}
			var n float64
			if json.Unmarshal(raw, &n) != nil || n != math.Trunc(n) || n < 1900 || n > 2100 {
				errs[f.col] = f.col + " must be a year between 1900 and 2100"
				continue
			}
			values[f.col] = int16(n)
		default: // text-like kinds arrive as strings
			if isNull {
				values[f.col] = nil
				continue
			}
			var s string
			if json.Unmarshal(raw, &s) != nil {
				errs[f.col] = f.col + " must be a string"
				continue
			}
			s = strings.TrimSpace(s)
			if s == "" {
				values[f.col] = nil
				continue
			}
			switch f.kind {
			case fDate:
				t, err := time.Parse(requests.DateFormat, s)
				if err != nil {
					errs[f.col] = f.col + " must be a date in DD-MM-YYYY format"
					continue
				}
				values[f.col] = t
			case fTimestamp:
				t, err := requests.ParseDateTime(s)
				if err != nil {
					errs[f.col] = f.col + " must be a date-time in YYYY-MM-DDTHH:MM:SS format"
					continue
				}
				values[f.col] = t
			case fFile:
				if !filePathPattern.MatchString(s) {
					errs[f.col] = f.col + " must be a path returned by /api/uploads"
					continue
				}
				values[f.col] = s
			case fSecret:
				if len([]rune(s)) > f.max {
					errs[f.col] = fmt.Sprintf("%s must be at most %d characters", f.col, f.max)
					continue
				}
				enc, err := secrets.Encrypt(s)
				if err != nil {
					return nil, nil, err
				}
				values[f.col] = enc
			default:
				if len([]rune(s)) > f.max {
					errs[f.col] = fmt.Sprintf("%s must be at most %d characters", f.col, f.max)
					continue
				}
				values[f.col] = s
			}
		}
	}
	return values, errs, nil
}

// writeFields stores values on one row. Column names come from verificationFields only.
func writeFields(ctx context.Context, tx pgx.Tx, table string, id int32, values map[string]any) error {
	if len(values) == 0 {
		return nil
	}
	sets := make([]string, 0, len(values))
	args := make([]any, 0, len(values)+1)
	for _, f := range verificationFields[table] {
		v, ok := values[f.col]
		if !ok {
			continue
		}
		args = append(args, v)
		if f.kind == fFiles {
			sets = append(sets, fmt.Sprintf("%s = $%d::jsonb", f.col, len(args)))
		} else {
			sets = append(sets, fmt.Sprintf("%s = $%d", f.col, len(args)))
		}
	}
	args = append(args, id)
	sql := fmt.Sprintf("UPDATE %s SET %s, updated_at = NOW() WHERE id = $%d", pgx.Identifier{table}.Sanitize(), strings.Join(sets, ", "), len(args))
	_, err := tx.Exec(ctx, sql, args...)
	return err
}

// readFields loads the type-specific columns of the given rows, keyed by row id,
// in the API's shapes: dates DD-MM-YYYY, relations as <col> plus <name>: {id, name}.
// The secret column is decrypted when withSecrets is set and left out otherwise.
func readFields(ctx context.Context, q rowQuerier, table string, ids []int32, withSecrets bool, secrets *utils.Cipher) (map[int32]map[string]any, error) {
	out := map[int32]map[string]any{}
	defs := verificationFields[table]
	if len(ids) == 0 || len(defs) == 0 {
		return out, nil
	}
	cols := make([]string, len(defs))
	for i, f := range defs {
		cols[i] = f.col
	}
	sql := fmt.Sprintf("SELECT id, jsonb_build_object(%s) FROM %s WHERE id = ANY($1)", jsonPairs(cols), pgx.Identifier{table}.Sanitize())
	rows, err := q.Query(ctx, sql, ids)
	if err != nil {
		return nil, err
	}
	refIDs := map[string]map[int32]bool{} // refTable -> ids
	for rows.Next() {
		var id int32
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return nil, err
		}
		m := map[string]any{}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&m); err != nil {
			rows.Close()
			return nil, err
		}
		for _, f := range defs {
			v := m[f.col]
			switch f.kind {
			case fDate:
				if s, ok := v.(string); ok {
					if t, err := time.Parse("2006-01-02", s); err == nil {
						m[f.col] = t.Format(requests.DateFormat)
					}
				}
			case fTimestamp:
				if s, ok := v.(string); ok && len(s) > 19 {
					m[f.col] = s[:19] // drop fractional seconds
				}
			case fSecret:
				if !withSecrets {
					delete(m, f.col)
				} else if s, ok := v.(string); ok {
					plain, err := secrets.Decrypt(s)
					if err != nil {
						rows.Close()
						return nil, err
					}
					m[f.col] = plain
				}
			case fRef:
				if n, ok := v.(json.Number); ok {
					ref, _ := n.Int64()
					if refIDs[f.refTable] == nil {
						refIDs[f.refTable] = map[int32]bool{}
					}
					refIDs[f.refTable][int32(ref)] = true
					m[f.col] = int32(ref)
				}
			}
		}
		out[id] = m
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	names, err := refNames(ctx, q, refIDs)
	if err != nil {
		return nil, err
	}
	for _, m := range out {
		for _, f := range defs {
			if f.kind != fRef {
				continue
			}
			var ref *resources.IDName
			if id, ok := m[f.col].(int32); ok {
				ref = &resources.IDName{ID: id, Name: names[f.refTable][id]}
			}
			m[f.refName()] = ref
		}
	}
	return out, nil
}

// refNames fetches name per id for each referenced table (states, districts, countries, companies).
func refNames(ctx context.Context, q rowQuerier, ids map[string]map[int32]bool) (map[string]map[int32]string, error) {
	out := map[string]map[int32]string{}
	for table, set := range ids {
		list := make([]int32, 0, len(set))
		for id := range set {
			list = append(list, id)
		}
		rows, err := q.Query(ctx, fmt.Sprintf("SELECT id, name FROM %s WHERE id = ANY($1)", pgx.Identifier{table}.Sanitize()), list)
		if err != nil {
			return nil, err
		}
		out[table] = map[int32]string{}
		for rows.Next() {
			var id int32
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				rows.Close()
				return nil, err
			}
			out[table][id] = name
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func jsonPairs(cols []string) string {
	parts := make([]string, len(cols))
	for i, c := range cols {
		parts[i] = fmt.Sprintf("'%s', %s", c, pgx.Identifier{c}.Sanitize())
	}
	return strings.Join(parts, ", ")
}

// verificationOut is the base resource plus the type-specific columns, flattened into one JSON object.
type verificationOut struct {
	base   resources.VerificationResource
	fields map[string]any
}

func (o verificationOut) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(o.base)
	if err != nil {
		return nil, err
	}
	m := map[string]any{}
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for k, v := range o.fields {
		m[k] = v
	}
	return json.Marshal(m)
}
