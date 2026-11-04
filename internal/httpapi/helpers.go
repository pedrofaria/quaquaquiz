package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ValidationError is one entry of the `errors[]` array (specs/05 §3).
type ValidationError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// FieldError is the internal alias used by helpers.
type FieldError = ValidationError

// Helpers shared by the handlers. They exist so every response uses the same
// shape of error, which the SPA depends on.

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func readAll(r *http.Request, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r.Body, limit))
}

func readAllFromReader(r io.Reader, limit int64) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r, limit))
}

// nowFunc allows tests to freeze the clock used for the report timestamp.
func nowFunc(d Deps) time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

func writeValidation(w http.ResponseWriter, errs []ValidationError) {
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"type":   "about:blank",
		"title":  "Não foi possível validar o quiz",
		"status": http.StatusUnprocessableEntity,
		"code":   "YAML_INVALID",
		"detail": "Corrija os campos apontados e tente de novo.",
		"errors": errs,
	})
}

func itoa(v int) string { return strconv.Itoa(v) }

func atoi(s string) (int, bool) {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0, false
	}
	return v, true
}

func slugify(s string) string {
	out := make([]rune, 0, len(s))
	prevDash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
			prevDash = false
		case r == 'á' || r == 'à' || r == 'â' || r == 'ã':
			out = append(out, 'a')
			prevDash = false
		case r == 'é' || r == 'ê':
			out = append(out, 'e')
			prevDash = false
		case r == 'í':
			out = append(out, 'i')
			prevDash = false
		case r == 'ó' || r == 'ô' || r == 'õ':
			out = append(out, 'o')
			prevDash = false
		case r == 'ú' || r == 'ü':
			out = append(out, 'u')
			prevDash = false
		case r == 'ç':
			out = append(out, 'c')
			prevDash = false
		default:
			if !prevDash && len(out) > 0 {
				out = append(out, '-')
				prevDash = true
			}
		}
	}
	slug := strings.Trim(string(out), "-")
	if slug == "" {
		slug = "quiz"
	}
	return slug
}

var _ = fmt.Sprintf
