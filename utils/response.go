package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
)

// Response is the common JSON envelope for every API response.
type Response struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Data    any               `json:"data,omitempty"`
	Meta    *PaginationMeta   `json:"meta,omitempty"`
	Errors  map[string]string `json:"errors,omitempty"`
}

// PaginationMeta is returned alongside list responses.
type PaginationMeta struct {
	Page     int32 `json:"page"`
	PerPage  int32 `json:"per_page"`
	Total    int64 `json:"total"`
	LastPage int64 `json:"last_page"`
}

func NewPaginationMeta(page, perPage int32, total int64) *PaginationMeta {
	last := (total + int64(perPage) - 1) / int64(perPage)
	if last < 1 {
		last = 1
	}
	return &PaginationMeta{Page: page, PerPage: perPage, Total: total, LastPage: last}
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Println("write response:", err)
	}
}

func Success(w http.ResponseWriter, status int, message string, data any) {
	WriteJSON(w, status, Response{Success: true, Message: message, Data: data})
}

// Paginated writes a list response with pagination metadata.
func Paginated(w http.ResponseWriter, message string, data any, meta *PaginationMeta) {
	WriteJSON(w, http.StatusOK, Response{Success: true, Message: message, Data: data, Meta: meta})
}

func Error(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, Response{Success: false, Message: message})
}

func ValidationError(w http.ResponseWriter, errs map[string]string) {
	WriteJSON(w, http.StatusUnprocessableEntity, Response{Success: false, Message: "validation failed", Errors: errs})
}

const maxBodyBytes = 1 << 20

// DecodeJSON reads a JSON body (max 1MB) into dst.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is empty")
		}
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field != "" {
			return fmt.Errorf("field %q has an invalid type", typeErr.Field)
		}
		var fieldErr *FieldError
		if errors.As(err, &fieldErr) {
			return fieldErr
		}
		return errors.New("request body must be valid JSON")
	}
	return nil
}

// FieldError is returned by custom JSON unmarshalers for a bad value.
type FieldError struct{ Msg string }

func (e *FieldError) Error() string { return e.Msg }
