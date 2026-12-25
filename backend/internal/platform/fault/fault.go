// Package fault is the standard-library-only shared kernel for application
// errors. Domain packages may import it: it carries no transport, storage, or
// framework behavior, only a stable code and a safe Indonesian message.
package fault

import (
	"errors"
	"time"
)

// Kind classifies an error so an adapter can choose a transport status.
type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindRateLimited
	KindUnavailable
)

// Error is a safe, client-presentable application error.
type Error struct {
	Kind       Kind
	Code       string
	Message    string
	Fields     map[string]string
	RetryAfter time.Duration
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// Is matches errors by stable code so sentinel values work with errors.Is.
func (e *Error) Is(target error) bool {
	var other *Error
	return errors.As(target, &other) && other.Code == e.Code
}

func New(kind Kind, code, message string) *Error {
	return &Error{Kind: kind, Code: code, Message: message}
}

func Conflict(code, message string) *Error { return New(KindConflict, code, message) }

// Invalid builds a validation error with safe per-field messages.
func Invalid(fields map[string]string) *Error {
	return &Error{Kind: KindInvalid, Code: "VALIDATION_ERROR", Message: "Periksa kembali data yang diisi.", Fields: fields}
}

// InvalidField is Invalid for a single field.
func InvalidField(field, message string) *Error {
	return Invalid(map[string]string{field: message})
}

var (
	ErrNotFound     = New(KindNotFound, "RESOURCE_NOT_FOUND", "Data tidak ditemukan.")
	ErrForbidden    = New(KindForbidden, "FORBIDDEN", "Anda tidak memiliki izin untuk tindakan ini.")
	ErrUnauthorized = New(KindUnauthorized, "UNAUTHORIZED", "Sesi tidak valid. Silakan masuk kembali.")
)

// Fields accumulates validation problems.
type Fields map[string]string

func (f Fields) Add(field, message string) {
	if _, exists := f[field]; !exists {
		f[field] = message
	}
}

// Err returns nil when no problem was recorded.
func (f Fields) Err() error {
	if len(f) == 0 {
		return nil
	}
	return Invalid(f)
}
