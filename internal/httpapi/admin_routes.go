package httpapi

import (
	"errors"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/quiz"
	"quaquaquiz/internal/result"
	"quaquaquiz/internal/session"
)

// registerAdminRoutes mounts the endpoints that change state (specs/05 §5–§6).
// It extends what registerAdmin already does in M2.
func (d Deps) registerAdminRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/admin/quizzes/{id}", d.requireAdmin(d.getQuiz))
	mux.HandleFunc("PUT /api/admin/quizzes/{id}", d.requireAdmin(d.putQuiz))
	mux.HandleFunc("POST /api/admin/quizzes", d.requireAdmin(d.createQuiz))
	mux.HandleFunc("POST /api/admin/import", d.requireAdmin(d.importQuiz))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/enable", d.requireAdmin(d.setState(admin.StateEnabled)))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/disable", d.requireAdmin(d.setState(admin.StateLoaded)))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/start", d.requireAdmin(d.startQuiz))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/stop", d.requireAdmin(d.stopQuiz))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/next", d.requireAdmin(d.nextQuestion))
	mux.HandleFunc("GET /api/admin/quizzes/{id}/participants", d.requireAdmin(d.participants))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/participants/{pid}/kick", d.requireAdmin(d.kick))
	mux.HandleFunc("POST /api/admin/quizzes/{id}/participants/{pid}/ban", d.requireAdmin(d.ban))
	mux.HandleFunc("GET /api/admin/quizzes/{id}/results", d.requireAdmin(d.liveResults))
}

// quizPayload renders a quiz for the panel, including the answer key (the
// player endpoints never do this).
func quizPayload(entry admin.Entry) map[string]any {
	q := entry.Quiz
	cfg := q.Config
	questions := make([]map[string]any, 0, len(q.Questions))
	for _, question := range q.Questions {
		questions = append(questions, map[string]any{
			"prompt":  question.Prompt,
			"correct": question.Correct,
			"choices": question.Choices,
		})
	}
	out := map[string]any{
		"id":    entry.ID,
		"file":  entry.File,
		"name":  q.Name,
		"state": string(entry.State),
		"config": map[string]any{
			"randomizeQuestions": cfg.RandomizeQuestions,
			"randomizeChoices":   cfg.RandomizeChoices,
			"showLeaderboard":    cfg.ShowLeaderboard,
			"allowLateJoin":      cfg.AllowLateJoin,
			"speedScoring":       cfg.SpeedScoring,
			"questionTime":       cfg.QuestionTime.String(),
			"leaderboardTime":    cfg.LeaderboardTime.String(),
			"lockOnFirstTap":     cfg.LockOnFirstTap,
		},
		"questions": questions,
	}
	if entry.Err != "" {
		out["error"] = entry.Err
	}
	if warnings := entry.Warnings(); len(warnings) > 0 {
		out["warnings"] = warnings
	}
	return out
}

func (d Deps) getQuiz(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok || entry.Quiz == nil {
		storeError(w, admin.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, quizPayload(entry))
}

func (d Deps) putQuiz(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	if entry.State != admin.StateLoaded && entry.State != admin.StateFinished {
		storeError(w, admin.ErrInvalidState)
		return
	}

	parsed, errs, err := quizFromBody(r)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Corpo inválido.")
		return
	}
	if len(errs) > 0 {
		writeValidation(w, toValidationErrors(errs))
		return
	}

	data, werr := parsed.Write()
	if werr != nil {
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Não consegui gerar o YAML.")
		return
	}
	if err := writeQuizFile(d.Store.Dir(), entry.File, data); err != nil {
		writeProblem(w, http.StatusInternalServerError, "WRITE_FAILED", err.Error())
		return
	}
	if err := d.Store.Scan(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "SCAN_FAILED", "Erro ao reler o diretório.")
		return
	}

	updated, ok := d.Store.Lookup(entry.ID)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	writeJSON(w, http.StatusOK, quizPayload(updated))
}

func (d Deps) createQuiz(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Corpo inválido.")
		return
	}
	name := strings.TrimSpace(req.Name)
	if len([]rune(name)) < 3 {
		writeValidation(w, []ValidationError{{Path: "name", Message: "mínimo de 3 caracteres"}})
		return
	}

	cfg := quiz.DefaultConfig()
	fresh := &quiz.Quiz{
		Name:   name,
		Config: cfg,
		Questions: []quiz.Question{
			{Prompt: "Primeira pergunta?", Correct: 0, Choices: []string{"Alternativa A", "Alternativa B"}},
		},
	}
	data, err := fresh.Write()
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Não consegui gerar o YAML.")
		return
	}

	file := slugify(name) + ".qqq.yaml"
	path := filepath.Join(d.Store.Dir(), file)
	if _, statErr := os.Stat(path); statErr == nil {
		storeError(w, admin.ErrFileExists)
		return
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		writeProblem(w, http.StatusInternalServerError, "WRITE_FAILED", err.Error())
		return
	}
	if err := d.Store.Scan(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "SCAN_FAILED", "Erro ao reler o diretório.")
		return
	}

	for _, entry := range d.Store.List() {
		if entry.File == file {
			writeJSON(w, http.StatusCreated, quizPayload(entry))
			return
		}
	}
	writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Quiz criado mas não encontrado.")
}

// importQuiz accepts an uploaded .qqq.yaml, validates it and never overwrites.
func (d Deps) importQuiz(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		writeProblem(w, http.StatusRequestEntityTooLarge, "TOO_LARGE",
			"O arquivo precisa ter no máximo 1 MB.")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Envie o campo `file`.")
		return
	}
	defer file.Close()

	name := strings.TrimSpace(header.Filename)
	if !strings.HasSuffix(name, ".qqq.yaml") && !strings.HasSuffix(name, ".yaml") {
		writeProblem(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE",
			"Envie um arquivo .qqq.yaml.")
		return
	}
	if !strings.HasSuffix(name, ".qqq.yaml") {
		name = strings.TrimSuffix(name, ".yaml") + ".qqq.yaml"
	}
	name = filepath.Base(name)

	data, err := readMultipart(file)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "BAD_REQUEST", "Falha ao ler o arquivo.")
		return
	}
	parsed, errs := quiz.Parse(data)
	if len(errs) > 0 {
		writeValidation(w, toValidationErrors(errs))
		return
	}
	rendered, werr := parsed.Write()
	if werr != nil {
		writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Não consegui gerar o YAML.")
		return
	}

	path := filepath.Join(d.Store.Dir(), name)
	if _, statErr := os.Stat(path); statErr == nil {
		storeError(w, admin.ErrFileExists)
		return
	}
	if err := os.WriteFile(path, rendered, 0o644); err != nil {
		writeProblem(w, http.StatusInternalServerError, "WRITE_FAILED", err.Error())
		return
	}
	if err := d.Store.Scan(); err != nil {
		writeProblem(w, http.StatusInternalServerError, "SCAN_FAILED", "Erro ao reler o diretório.")
		return
	}
	for _, entry := range d.Store.Snapshots() {
		if entry.File == name {
			writeJSON(w, http.StatusCreated, entry)
			return
		}
	}
	writeProblem(w, http.StatusInternalServerError, "INTERNAL", "Importado, mas não encontrado.")
}

func (d Deps) setState(target admin.State) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		entry, ok := d.quizForID(r)
		if !ok {
			storeError(w, admin.ErrNotFound)
			return
		}
		if target == admin.StateEnabled && entry.State == admin.StateEnabled {
			// Idempotent: enabling twice is fine.
			writeJSON(w, http.StatusOK, map[string]any{"id": entry.ID, "state": string(entry.State)})
			return
		}
		state, err := d.Store.SetState(entry.ID, target)
		if err != nil {
			storeError(w, err)
			return
		}
		if target == admin.StateEnabled && entry.Quiz != nil {
			room := d.room(entry)
			if room.MatchFinished() {
				// A finished match leaves no players, answers or scores behind
				// (D-41) and the previous report must not be reused (L-8/D-42).
				room.Reopen()
				d.results.clear(entry.ID)
			}
			room.SetStatus(session.StatusEnabled)
		}
		if target == admin.StateLoaded {
			if room, found := d.Hub.Get(entry.ID); found {
				room.SetStatus(session.StatusLoaded)
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"id": entry.ID, "state": string(state)})
	}
}

func (d Deps) startQuiz(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	if entry.State != admin.StateEnabled {
		storeError(w, admin.ErrInvalidState)
		return
	}
	room := d.room(entry)
	if _, err := room.Start(); err != nil {
		if errors.Is(err, session.ErrNoPlayers) {
			writeProblem(w, http.StatusConflict, "NO_PLAYERS",
				"Ninguém conectado para iniciar. Peça para entrarem na sala.")
			return
		}
		writeProblem(w, http.StatusConflict, "INVALID_STATE", err.Error())
		return
	}
	state, err := d.Store.SetState(entry.ID, admin.StateRunning)
	if err != nil {
		storeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": entry.ID, "state": string(state)})
}

// nextQuestion opens the next question after the reveal (specs/19 §2). When the
// last question closes, this same call finishes the match and writes the report
// (L-5/L-9 — the automatic path must behave like the manual one).
func (d Deps) nextQuestion(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	room, found := d.Hub.Get(entry.ID)
	if !found || room.Status() != session.StatusRunning {
		storeError(w, admin.ErrNotRunning)
		return
	}
	if _, err := room.Next(); err != nil {
		// The timer may have finished the match a moment ago (ADR-0105).
		if errors.Is(err, session.ErrNotRunning) {
			storeError(w, admin.ErrNotRunning)
			return
		}
		writeProblem(w, http.StatusConflict, "QUESTION_OPEN",
			"Aguarde o tempo acabar antes de seguir.")
		return
	}
	state := string(admin.StateRunning)
	out := map[string]any{"id": entry.ID}
	if room.Status() == session.StatusFinished {
		saved, err := d.saveResult(entry, room, true)
		if err != nil {
			writeProblem(w, http.StatusInternalServerError, "RESULT_WRITE_FAILED",
				"Não consegui gravar o resultado: "+err.Error())
			return
		}
		state = string(admin.StateLoaded)
		out["resultFile"] = saved.Path
		out["partial"] = saved.Partial
	}
	out["state"] = state
	writeJSON(w, http.StatusOK, out)
}

// saveResult finishes the room and writes the .md once (D-42). A repeated call
// returns the file already written for this quiz instead of writing another.
func (d Deps) saveResult(entry admin.Entry, room *session.Room, complete bool) (savedResult, error) {
	if previous, done := d.results.get(entry.ID); done {
		return previous, nil
	}
	res, _, err := room.Finish(nowFunc(d), complete)
	if err != nil {
		return savedResult{}, err
	}
	path, err := result.Save(filepath.Join(d.Store.Dir(), result.DirName), res)
	if err != nil {
		// The quiz stays running so the admin can try again (D-32).
		return savedResult{}, err
	}
	_, _ = d.Store.SetState(entry.ID, admin.StateFinished)
	_, _ = d.Store.SetState(entry.ID, admin.StateLoaded)
	room.SetStatus(session.StatusLoaded)
	saved := savedResult{Path: path, Partial: !res.Complete}
	d.results.set(entry.ID, saved)
	return saved, nil
}

func (d Deps) stopQuiz(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	room, found := d.Hub.Get(entry.ID)
	if !found {
		storeError(w, admin.ErrNotRunning)
		return
	}
	// A repeated stop returns the file already written (idempotent, D-42).
	complete := room.Status() != session.StatusRunning
	saved, err := d.saveResult(entry, room, complete)
	if err != nil {
		if errors.Is(err, session.ErrNotRunning) {
			storeError(w, admin.ErrNotRunning)
			return
		}
		writeProblem(w, http.StatusInternalServerError, "RESULT_WRITE_FAILED",
			"Não consegui gravar o resultado: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":         entry.ID,
		"state":      string(admin.StateLoaded),
		"resultFile": saved.Path,
		"partial":    saved.Partial,
	})
}

func (d Deps) participants(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	room, found := d.Hub.Get(entry.ID)
	if !found {
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}})
		return
	}
	views := room.Participants()
	items := make([]map[string]any, 0, len(views))
	ranking := room.Ranking()
	scores := map[string]int{}
	for _, row := range ranking {
		scores[row.Name] = row.Score
	}
	for _, v := range views {
		items = append(items, map[string]any{
			"id":        v.ID,
			"name":      v.Name,
			"connected": v.Connected,
			"state":     stateOf(v.Connected),
			"score":     scores[v.Name],
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (d Deps) kick(w http.ResponseWriter, r *http.Request) {
	d.moderate(w, r, false)
}

func (d Deps) ban(w http.ResponseWriter, r *http.Request) {
	d.moderate(w, r, true)
}

func (d Deps) moderate(w http.ResponseWriter, r *http.Request, ban bool) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	room, found := d.Hub.Get(entry.ID)
	if !found {
		storeError(w, admin.ErrNotFound)
		return
	}
	pid := r.PathValue("pid")
	var err error
	if ban {
		err = room.Ban(pid)
	} else {
		err = room.Kick(pid)
	}
	if err != nil {
		writeProblem(w, http.StatusNotFound, "PARTICIPANT_NOT_FOUND", "Jogador não encontrado.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (d Deps) liveResults(w http.ResponseWriter, r *http.Request) {
	entry, ok := d.quizForID(r)
	if !ok {
		storeError(w, admin.ErrNotFound)
		return
	}
	room, found := d.Hub.Get(entry.ID)
	if !found {
		writeJSON(w, http.StatusOK, map[string]any{"items": []any{}, "answered": 0, "participants": 0})
		return
	}
	ranking := room.Ranking()
	items := make([]map[string]any, 0, len(ranking))
	for _, row := range ranking {
		items = append(items, map[string]any{
			"rank":  row.Rank,
			"name":  row.Name,
			"score": row.Score,
			"state": row.State,
		})
	}
	answered, total := 0, 0
	if reveal, ok := room.RevealData(); ok {
		for _, c := range reveal.Counts {
			answered += c
		}
	}
	total = len(room.Participants())
	writeJSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"answered":     answered,
		"participants": total,
	})
}

func stateOf(connected bool) string {
	if connected {
		return "conectado"
	}
	return "desconectado"
}

func toValidationErrors(errs quiz.Errors) []ValidationError {
	out := make([]ValidationError, 0, len(errs))
	for _, e := range errs {
		out = append(out, ValidationError{Path: e.Path, Message: e.Message})
	}
	return out
}

func writeQuizFile(dir, name string, data []byte) error {
	path := filepath.Join(dir, name)
	// Keep a copy of the previous version (V-17).
	if previous, err := os.ReadFile(path); err == nil {
		if berr := os.WriteFile(path+".bak", previous, 0o644); berr != nil {
			return berr
		}
	}
	// A unique temp file per write: two saves of the same quiz must not share one.
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp) // no-op after a successful rename
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readMultipart(f multipart.File) ([]byte, error) {
	return readAllFromReader(f, 1<<20)
}
