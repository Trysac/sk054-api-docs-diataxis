package apidocsdiataxis

import "fmt"

// Size and depth limits enforced on untrusted input.
const (
	// MaxSpecBytes is the largest accepted OpenAPI document.
	MaxSpecBytes = 5 << 20
	// MaxDocBytes is the largest accepted Markdown page.
	MaxDocBytes = 2 << 20
	// MaxDocEntries is the largest number of files and folders scanned in a docs tree.
	MaxDocEntries = 5000
	maxDepth      = 64
)

// Stable machine-readable error codes.
const (
	CodeUsage = "usage"
	CodeSpec  = "spec_invalid"
	CodeLimit = "limit_exceeded"
	CodeIO    = "io_error"
)

// Error is the single error type of the library; Code is stable and machine readable.
type Error struct {
	Code    string
	Message string
}

// Error implements the error interface.
func (e *Error) Error() string { return e.Code + ": " + e.Message }

func newError(code, format string, args ...any) *Error {
	msg := fmt.Sprintf(format, args...)
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return &Error{Code: code, Message: msg}
}

func trunc(s string) string {
	if len(s) > 80 {
		return s[:80] + "..."
	}
	return s
}
