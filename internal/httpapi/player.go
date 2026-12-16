package httpapi

import (
	"log"
	"net/http"
	"strings"
	"time"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/quiz"
	"quaquaquiz/internal/session"
)

// ParticipantCookie carries `<quizID>.<participantID>`. It is httpOnly, so the
// browser cannot read it and the WebSocket handshake sends it automatically
// (specs/20 §2, D-47).
const ParticipantCookie = "qq_participant"

const participantCookieAge = 12 * time.Hour

// NameLen bounds the player name (C-31: 2 to 20 characters).
const (
	MinNameLen = 2
	MaxNameLen = 20
)

// room returns the live room for a store entry, creating it on first use.
func (d Deps) room(entry admin.Entry) *session.Room {
	room := d.Hub.GetOrCreate(entry.ID, entry.File, entry.Name(), entry.Quiz.Config, entry.Quiz.Questions)
	// When the timer (leaderboardTime, ADR-0105) ends the match, the report is
	// written by the same path as the manual "next" (L-5/D-42).
	room.OnAutoFinish(func() {
		if _, err := d.saveResult(entry, room, true); err != nil {
			// Never log the path or the player data here; the admin sees the
			// failure on the next panel poll (D-32).
			log.Print("quaquaquiz: avanço automático não conseguiu gravar o resultado")
		}
	})
	return room
}

// publicEntry loads an entry that players are allowed to see. A quiz that is not
// enabled answers exactly like a missing one (D-33).
func (d Deps) publicEntry(r *http.Request) (admin.Entry, bool) {
	id, ok := quizID(r)
	if !ok {
		return admin.Entry{}, false
	}
	entry, found := d.Store.Lookup(id)
	if !found || entry.Quiz == nil || entry.Err != "" {
		return admin.Entry{}, false
	}
	if entry.State != admin.StateEnabled && entry.State != admin.StateRunning {
		return admin.Entry{}, false
	}
	return entry, true
}

// registerPlayer mounts the public endpoints (specs/05 §4).
func (d Deps) registerPlayer(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/q/{id}", d.quizMeta)
	mux.HandleFunc("POST /api/q/{id}/join", d.joinQuiz)
}

func (d Deps) quizMeta(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.publicEntry(r)
	if !ok {
		writeProblem(w, http.StatusNotFound, "QUIZ_NOT_FOUND",
			"Não encontramos um quiz com esse código.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":            entry.ID,
		"name":          entry.Name(),
		"questionCount": len(entry.Quiz.Questions),
		"state":         string(entry.State),
	})
}

type joinRequest struct {
	Name string `json:"name"`
}

func (d Deps) joinQuiz(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.publicEntry(r)
	if !ok {
		writeProblem(w, http.StatusNotFound, "QUIZ_NOT_FOUND",
			"Não encontramos um quiz com esse código.")
		return
	}

	var req joinRequest
	if err := decodeJSON(r, &req); err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Corpo inválido.")
		return
	}
	name := strings.TrimSpace(req.Name)
	length := len([]rune(name))
	if length < MinNameLen || length > MaxNameLen {
		writeValidation(w, []FieldError{{
			Path:    "name",
			Message: "o nome precisa ter de 2 a 20 caracteres",
		}})
		return
	}

	room := d.room(entry)
	pid, _, err := room.Join(name)
	if err != nil {
		writeJoinError(w, err)
		return
	}
	setParticipantCookie(w, entry.ID, pid)
	writeJSON(w, http.StatusOK, map[string]any{
		"participantId": pid,
		"quizId":        entry.ID,
		"name":          name,
		"state":         string(entry.State),
	})
}

func writeJoinError(w http.ResponseWriter, err error) {
	switch err {
	case session.ErrBanned, session.ErrKicked:
		writeProblem(w, http.StatusForbidden, "BANNED", "Você foi removido desta partida.")
	case session.ErrAlreadyStarted:
		writeProblem(w, http.StatusConflict, "INVALID_STATE",
			"Esta partida já começou. Peça ao apresentador para entrar na próxima.")
	case session.ErrNotEnabled:
		writeProblem(w, http.StatusNotFound, "QUIZ_NOT_FOUND",
			"Não encontramos um quiz com esse código.")
	default:
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Erro interno.")
	}
}

func setParticipantCookie(w http.ResponseWriter, quizID int, pid string) {
	http.SetCookie(w, &http.Cookie{
		Name:     ParticipantCookie,
		Value:    itoa(quizID) + "." + pid,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(participantCookieAge.Seconds()),
	})
}

// readParticipantCookie parses `<quizID>.<participantID>`.
func readParticipantCookie(r *http.Request) (int, string, bool) {
	cookie, err := r.Cookie(ParticipantCookie)
	if err != nil || cookie.Value == "" {
		return 0, "", false
	}
	parts := strings.SplitN(cookie.Value, ".", 2)
	if len(parts) != 2 {
		return 0, "", false
	}
	id, ok := atoi(parts[0])
	if !ok {
		return 0, "", false
	}
	return id, parts[1], true
}

// quizForID loads any entry by id, regardless of state (panel view).
func (d Deps) quizForID(r *http.Request) (admin.Entry, bool) {
	id, ok := quizID(r)
	if !ok {
		return admin.Entry{}, false
	}
	return d.Store.Lookup(id)
}

// quizFromBody parses a quiz sent as JSON. YAML is a superset of JSON, so the
// same parser validates both (specs/18).
func quizFromBody(r *http.Request) (*quiz.Quiz, quiz.Errors, error) {
	body, err := readAll(r, 1<<20)
	if err != nil {
		return nil, nil, err
	}
	parsed, errs := quiz.Parse(body)
	return parsed, errs, nil
}
