package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"quaquaquiz/internal/admin"
)

// requireAdmin wraps panel handlers with the boot token check.
func (d Deps) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if d.Token == "" || !admin.Authorized(r, d.Token) {
			writeProblem(w, http.StatusForbidden, "FORBIDDEN",
				"Token do painel ausente ou inválido. Use o link impresso no terminal.")
			return
		}
		next(w, r)
	}
}

// quizID parses the {id} path parameter.
func quizID(r *http.Request) (int, bool) {
	raw := r.PathValue("id")
	if raw == "" {
		return 0, false
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id < admin.MinID || id > admin.MaxID {
		return 0, false
	}
	return id, true
}

// storeError maps store errors to stable problem codes (specs/05 §3).
func storeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, admin.ErrNotFound):
		writeProblem(w, http.StatusNotFound, "QUIZ_NOT_FOUND",
			"Não encontramos um quiz com esse código.")
	case errors.Is(err, admin.ErrInvalidState), errors.Is(err, admin.ErrAlreadyStated):
		writeProblem(w, http.StatusConflict, "INVALID_STATE", err.Error())
	case errors.Is(err, admin.ErrQuizInvalid):
		writeProblem(w, http.StatusConflict, "QUIZ_INVALID",
			"Corrija os erros do arquivo antes de habilitar o quiz.")
	case errors.Is(err, admin.ErrFileExists):
		writeProblem(w, http.StatusConflict, "FILE_EXISTS", err.Error())
	case errors.Is(err, admin.ErrNotRunning):
		writeProblem(w, http.StatusConflict, "INVALID_STATE", err.Error())
	default:
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Erro interno.")
	}
}

// registerAdmin mounts the panel API. Only the routes each milestone needs are
// added here; the milestone that owns the feature extends this function.
func (d Deps) registerAdmin(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/quizzes", d.requireAdmin(d.listQuizzes))
}

func (d Deps) listQuizzes(w http.ResponseWriter, r *http.Request) {
	if err := d.Store.Refresh(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "SCAN_FAILED",
			"Não consegui ler o diretório de quizzes.")
		return
	}
	items := d.Store.Snapshots()
	out := make([]map[string]any, 0, len(items))
	for _, it := range items {
		item := map[string]any{
			"id":            it.ID,
			"file":          it.File,
			"name":          it.Name,
			"questionCount": it.QuestionCount,
			"state":         string(it.State),
		}
		if it.Error != "" {
			item["error"] = it.Error
		}
		if len(it.Warnings) > 0 {
			item["warnings"] = it.Warnings
		}
		out = append(out, item)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out})
}
