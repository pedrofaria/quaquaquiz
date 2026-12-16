package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/session"
)

// gameEnv is a running server with one valid quiz and a hub.
type gameEnv struct {
	server  *httptest.Server
	handler http.Handler
	dir     string
	quizID  int
	token   string
	hub     *session.Hub
}

func newGameEnv(t *testing.T, mutate func(*string)) *gameEnv {
	t.Helper()
	dir := t.TempDir()

	content := `name: Teste de jogo
config:
  questionTime: 20s
  randomizeChoices: false

  speedScoring: true
questions:
  - prompt: Qual é a capital da França?
    correct: 0
    choices: [Paris, Londres, Berlim]
  - prompt: Qual é a capital do Canadá?
    correct: 1
    choices: [Toronto, Ottawa, Vancouver]
`
	if mutate != nil {
		mutate(&content)
	}
	path := filepath.Join(dir, "teste.qqq.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("fixture: %v", err)
	}

	store := admin.NewStore(dir)
	if err := store.Scan(); err != nil {
		t.Fatalf("scan: %v", err)
	}
	hub := session.NewHub()
	deps := Deps{
		Assets:  testAssets(),
		Version: "test",
		Token:   testToken,
		Store:   store,
		Hub:     hub,
	}
	handler := Server(deps)
	srv := httptest.NewServer(handler)

	id := 0
	for _, entry := range store.List() {
		id = entry.ID
	}
	return &gameEnv{
		server: srv, handler: handler, dir: dir, quizID: id, token: testToken, hub: hub,
	}
}

func (g *gameEnv) close() { g.server.Close() }

func (g *gameEnv) adminPOST(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, g.server.URL+path+"?token="+g.token, nil)
	rec := httptest.NewRecorder()
	g.handler.ServeHTTP(rec, req)
	return rec
}

type playerClient struct {
	client *http.Client
	cookie *http.Cookie
	pid    string
}

func (g *gameEnv) join(t *testing.T, name string) *playerClient {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	body := strings.NewReader(`{"name":"` + name + `"}`)
	res, err := client.Post(g.server.URL+"/api/q/"+itoa(g.quizID)+"/join", "application/json", body)
	if err != nil {
		t.Fatalf("join %s: %v", name, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("join %s: status %d", name, res.StatusCode)
	}
	var out struct {
		ParticipantID string `json:"participantId"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("join decode: %v", err)
	}
	u, _ := http.NewRequest(http.MethodGet, g.server.URL, nil)
	var cookie *http.Cookie
	for _, c := range jar.Cookies(u.URL) {
		cookie = c
	}
	return &playerClient{client: client, cookie: cookie, pid: out.ParticipantID}
}

// dial opens the WebSocket with the participant cookie.
func (g *gameEnv) dial(t *testing.T, p *playerClient) (*websocket.Conn, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	wsURL := "ws" + strings.TrimPrefix(g.server.URL, "http") + "/ws"
	opts := &websocket.DialOptions{}
	if p != nil && p.cookie != nil {
		opts.HTTPHeader = http.Header{"Cookie": []string{p.cookie.Name + "=" + p.cookie.Value}}
	}
	conn, _, err := websocket.Dial(ctx, wsURL, opts)
	if err != nil {
		cancel()
		t.Fatalf("dial: %v", err)
	}
	return conn, cancel
}

// readFrame reads one frame with the contract envelope.
func readFrame(t *testing.T, ctx context.Context, conn *websocket.Conn) (string, map[string]any) {
	t.Helper()
	_, data, err := conn.Read(ctx)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var frame struct {
		Type string         `json:"type"`
		Data map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &frame); err != nil {
		t.Fatalf("frame não é JSON: %v (%s)", err, data)
	}
	return frame.Type, frame.Data
}

// waitFor reads frames until one of the wanted types arrives.
func waitFor(t *testing.T, ctx context.Context, conn *websocket.Conn, want string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		kind, data := readFrame(t, ctx, conn)
		if kind == want {
			return data
		}
	}
	t.Fatalf("não recebi o evento %q", want)
	return nil
}

func TestGameFlow_EndToEnd(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()

	// Enabling is a prerequisite for players to join.
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable"); rec.Code != http.StatusOK {
		t.Fatalf("enable: %d %s", rec.Code, rec.Body.String())
	}

	ana := g.join(t, "Ana")
	bruno := g.join(t, "Bruno")

	// Players connect to the lobby before the game can start (D-28).
	conn, cancel := g.dial(t, ana)
	defer cancel()
	defer conn.CloseNow()
	ctx := context.Background()
	hello := waitFor(t, ctx, conn, "hello_ok")
	if hello["role"] != "player" {
		t.Fatalf("papel inesperado: %v", hello["role"])
	}

	bconn, bcancel := g.dial(t, bruno)
	defer bcancel()
	defer bconn.CloseNow()
	waitFor(t, ctx, bconn, "hello_ok")

	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/start"); rec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}

	// The question arrives; its payload must not carry the answer.
	question := waitFor(t, ctx, conn, "question")
	raw, _ := json.Marshal(question)
	if strings.Contains(string(raw), "correct") {
		t.Fatalf("o evento question não pode conter o gabarito: %s", raw)
	}

	// Answer the correct option (Paris is index 0 because shuffle is off).
	answer := map[string]any{"type": "answer", "data": map[string]any{"choice": 0}}
	frame, _ := json.Marshal(answer)
	if err := conn.Write(ctx, websocket.MessageText, frame); err != nil {
		t.Fatalf("write answer: %v", err)
	}
	accepted := waitFor(t, ctx, conn, "answer_accepted")
	if accepted["changed"] != false {
		t.Fatalf("primeira resposta não deveria ser troca: %v", accepted)
	}

	// Bruno answers too, so the question closes.
	waitFor(t, ctx, bconn, "question")
	brunoAnswer, _ := json.Marshal(map[string]any{"type": "answer", "data": map[string]any{"choice": 1}})
	if err := bconn.Write(ctx, websocket.MessageText, brunoAnswer); err != nil {
		t.Fatalf("write bruno answer: %v", err)
	}

	reveal := waitFor(t, ctx, conn, "reveal")
	if reveal["correct"] != float64(0) {
		t.Fatalf("resposta correta deveria ser 0 (Paris), veio %v", reveal["correct"])
	}
	// The personal fields must not be swapped: points is a score, myChoice is an
	// index (a real bug shipped once by assigning them in the wrong order).
	if got, _ := reveal["myChoice"].(float64); got != 0 {
		t.Fatalf("myChoice deveria ser 0 (Paris), veio %v", reveal["myChoice"])
	}
	if points, _ := reveal["points"].(float64); points < 500 {
		t.Fatalf("acerto deveria valer centenas de pontos, veio %v", reveal["points"])
	}

	counts, _ := reveal["counts"].([]any)
	if len(counts) != 3 {
		t.Fatalf("esperava 3 contagens, veio %v", counts)
	}
	if counts[0] != float64(1) {
		t.Fatalf("contagem de Paris deveria ser 1, veio %v", counts[0])
	}

	// Stopping writes the report and returns the path.
	rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/stop")
	if rec.Code != http.StatusOK {
		t.Fatalf("stop: %d %s", rec.Code, rec.Body.String())
	}
	var stopped struct {
		ResultFile string `json:"resultFile"`
		Partial    bool   `json:"partial"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &stopped); err != nil {
		t.Fatalf("stop decode: %v", err)
	}
	if !stopped.Partial {
		t.Fatal("parada no meio deveria ser parcial")
	}
	if !strings.HasSuffix(stopped.ResultFile, "-PARCIAL.md") {
		t.Fatalf("arquivo deveria ter sufixo de parcial: %s", stopped.ResultFile)
	}
	report, err := os.ReadFile(stopped.ResultFile)
	if err != nil {
		t.Fatalf("resultado não foi escrito em disco: %v", err)
	}
	for _, want := range []string{"# Resultado — Teste de jogo", "## Ranking final", "Ana", "parcial"} {
		if !strings.Contains(string(report), want) {
			t.Fatalf("relatório sem %q:\n%s", want, report)
		}
	}

	// A second stop must not write another file (idempotent).
	rec = g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/stop")
	if rec.Code == http.StatusOK {
		var again struct {
			ResultFile string `json:"resultFile"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &again)
		if again.ResultFile != stopped.ResultFile {
			t.Fatalf("segundo stop gerou outro arquivo: %s vs %s", again.ResultFile, stopped.ResultFile)
		}
	}
}

// playFullMatch enables the quiz, plays every question with one player and
// returns the report path the last advance reported. The player name must be
// unique per match, because enabling after a finished match starts a fresh
// lobby (D-41).
func (g *gameEnv) playFullMatch(t *testing.T, name string) string {
	t.Helper()
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable"); rec.Code != http.StatusOK {
		t.Fatalf("enable (%s): %d %s", name, rec.Code, rec.Body.String())
	}
	p := g.join(t, name)
	conn, cancel := g.dial(t, p)
	defer cancel()
	defer conn.CloseNow()
	ctx := context.Background()
	waitFor(t, ctx, conn, "hello_ok")

	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/start"); rec.Code != http.StatusOK {
		t.Fatalf("start (%s): %d %s", name, rec.Code, rec.Body.String())
	}

	resultFile := ""
	for i := 0; i < 2; i++ {
		waitFor(t, ctx, conn, "question")
		frame, _ := json.Marshal(map[string]any{"type": "answer", "data": map[string]any{"choice": i}})
		if err := conn.Write(ctx, websocket.MessageText, frame); err != nil {
			t.Fatalf("write answer %d: %v", i, err)
		}
		waitFor(t, ctx, conn, "reveal")
		rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/next")
		if rec.Code != http.StatusOK {
			t.Fatalf("next %d (%s): %d %s", i, name, rec.Code, rec.Body.String())
		}
		var out struct {
			ResultFile string `json:"resultFile"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("next decode: %v", err)
		}
		if out.ResultFile != "" {
			resultFile = out.ResultFile
		}
	}
	return resultFile
}

// TestNaturalFinish_WritesReport covers L-5: when the last question closes and
// the admin advances, the .md must be written (the automatic path) and the quiz
// must go back to `loaded`. The panel claims "resultado gravado", so a missing
// file is a lie shown to the presenter.
func TestNaturalFinish_WritesReport(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()

	report := g.playFullMatch(t, "Ana")
	if report == "" {
		t.Fatal("o último next deveria informar o arquivo de resultado")
	}
	if strings.Contains(report, "-PARCIAL") {
		t.Fatalf("a partida foi completa, o arquivo não pode ser parcial: %s", report)
	}
	body, err := os.ReadFile(report)
	if err != nil {
		t.Fatalf("resultado não foi escrito em disco: %v", err)
	}
	for _, want := range []string{"## Ranking final", "Ana"} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("relatório sem %q:\n%s", want, body)
		}
	}

	// The live panel keeps polling after the end: it must answer 200, not panic.
	req, _ := http.NewRequest(http.MethodGet, g.server.URL+"/api/admin/quizzes/"+itoa(g.quizID)+"/results?token="+g.token, nil)
	rec := httptest.NewRecorder()
	g.handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("results depois do fim: %d %s", rec.Code, rec.Body.String())
	}

	// And the quiz is back to `loaded`, ready to be enabled again (L-6/L-8).
	detail, _ := http.NewRequest(http.MethodGet, g.server.URL+"/api/admin/quizzes/"+itoa(g.quizID)+"?token="+g.token, nil)
	drec := httptest.NewRecorder()
	g.handler.ServeHTTP(drec, detail)
	if drec.Code != http.StatusOK {
		t.Fatalf("detalhe: %d %s", drec.Code, drec.Body.String())
	}
	var state struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(drec.Body.Bytes(), &state); err != nil {
		t.Fatalf("detalhe decode: %v", err)
	}
	if state.State != "loaded" {
		t.Fatalf("depois de finalizar o quiz volta para loaded, veio %q", state.State)
	}
}

// TestSecondMatch_WritesAnotherReport covers L-8/D-41: after a finished match the
// quiz can run again from a clean state, and each match leaves its own report.
func TestSecondMatch_WritesAnotherReport(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()

	first := g.playFullMatch(t, "Ana")
	if first == "" {
		t.Fatal("a primeira partida deveria gravar o resultado")
	}

	// Re-enabling after the end starts a fresh lobby: no players, no scores.
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable"); rec.Code != http.StatusOK {
		t.Fatalf("enable: %d %s", rec.Code, rec.Body.String())
	}
	preq, _ := http.NewRequest(http.MethodGet, g.server.URL+"/api/admin/quizzes/"+itoa(g.quizID)+"/participants?token="+g.token, nil)
	prec := httptest.NewRecorder()
	g.handler.ServeHTTP(prec, preq)
	var people struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(prec.Body.Bytes(), &people); err != nil {
		t.Fatalf("participants decode: %v", err)
	}
	if len(people.Items) != 0 {
		t.Fatalf("a nova partida começa sem jogadores da anterior, veio %v", people.Items)
	}

	second := g.playFullMatch(t, "Bruno")
	if second == "" {
		t.Fatal("a segunda partida deveria gravar o resultado")
	}
	if second == first {
		t.Fatalf("cada partida gera seu próprio arquivo, veio %s duas vezes", first)
	}
	body, err := os.ReadFile(second)
	if err != nil {
		t.Fatalf("ler segundo resultado: %v", err)
	}
	if !strings.Contains(string(body), "Bruno") || strings.Contains(string(body), "Ana") {
		t.Fatalf("o segundo relatório deve conter só os jogadores da segunda partida:\n%s", body)
	}
}

func TestJoin_RequiresEnabledQuiz(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()

	body := strings.NewReader(`{"name":"Ana"}`)
	res, err := http.Post(g.server.URL+"/api/q/"+itoa(g.quizID)+"/join", "application/json", body)
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("quiz desabilitado deveria dar 404, veio %d", res.StatusCode)
	}
}

func TestJoin_ValidatesName(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()
	g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable")

	for _, name := range []string{"", "a", strings.Repeat("x", 21)} {
		body := strings.NewReader(`{"name":"` + name + `"}`)
		res, err := http.Post(g.server.URL+"/api/q/"+itoa(g.quizID)+"/join", "application/json", body)
		if err != nil {
			t.Fatalf("join: %v", err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnprocessableEntity {
			t.Fatalf("nome %q deveria dar 422, veio %d", name, res.StatusCode)
		}
	}
}

func TestStart_WithoutPlayers(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()
	g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable")

	rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/start")
	if rec.Code != http.StatusConflict {
		t.Fatalf("esperava 409, veio %d", rec.Code)
	}
	if code := problemCode(t, rec); code != "NO_PLAYERS" {
		t.Fatalf("esperava NO_PLAYERS, veio %q", code)
	}
}

func TestWS_AdminFootprint(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(g.server.URL, "http") + "/ws?token=" + g.token + "&quiz=" + itoa(g.quizID)
	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial admin: %v", err)
	}
	defer conn.CloseNow()

	hello := waitFor(t, ctx, conn, "hello_ok")
	if hello["role"] != "admin" {
		t.Fatalf("papel deveria ser admin, veio %v", hello["role"])
	}

	// Without the token the socket is refused with code 4403.
	badCtx, badCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer badCancel()
	badURL := "ws" + strings.TrimPrefix(g.server.URL, "http") + "/ws?quiz=" + itoa(g.quizID)
	badConn, _, err := websocket.Dial(badCtx, badURL, nil)
	if err == nil {
		// The handshake may succeed and then close; reading must fail.
		_, _, rerr := badConn.Read(badCtx)
		badConn.CloseNow()
		if rerr == nil {
			t.Fatal("socket sem token deveria ser fechado")
		}
	}
}

// A socket from a foreign Origin must be refused even with a valid participant
// cookie: the cookie is not a license for other sites to open the room.
func TestWS_RejectsForeignOrigin(t *testing.T) {
	g := newGameEnv(t, nil)
	defer g.close()
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable"); rec.Code != http.StatusOK {
		t.Fatalf("enable: %d %s", rec.Code, rec.Body.String())
	}
	p := g.join(t, "Ana")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	wsURL := "ws" + strings.TrimPrefix(g.server.URL, "http") + "/ws"
	opts := &websocket.DialOptions{HTTPHeader: http.Header{
		"Cookie": []string{p.cookie.Name + "=" + p.cookie.Value},
		"Origin": []string{"http://evil.example"},
	}}
	conn, res, err := websocket.Dial(ctx, wsURL, opts)
	if err == nil {
		conn.CloseNow()
		t.Fatalf("socket with foreign Origin was accepted")
	}
	if res == nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for foreign Origin, got res=%v err=%v", res, err)
	}
}

// TestAutoNext_WritesReportAtEnd covers ADR-0105 with the real clock: with
// leaderboardTime set, the presenter never clicks "next". The server opens the
// last question by itself and must still write the .md and leave the quiz
// `loaded`, exactly like the manual path (L-5/D-42).
func TestAutoNext_WritesReportAtEnd(t *testing.T) {
	g := newGameEnv(t, func(c *string) {
		*c = strings.Replace(*c, "  questionTime: 20s\n", "  questionTime: 20s\n  leaderboardTime: 1s\n", 1)
	})
	defer g.close()
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable"); rec.Code != http.StatusOK {
		t.Fatalf("enable: %d %s", rec.Code, rec.Body.String())
	}
	p := g.join(t, "Ana")
	conn, cancel := g.dial(t, p)
	defer cancel()
	defer conn.CloseNow()
	ctx := context.Background()
	waitFor(t, ctx, conn, "hello_ok")
	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/start"); rec.Code != http.StatusOK {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}

	for i := 0; i < 2; i++ {
		waitFor(t, ctx, conn, "question") // opened by start (i=0) or by the timer (i=1)
		frame, _ := json.Marshal(map[string]any{"type": "answer", "data": map[string]any{"choice": i}})
		if err := conn.Write(ctx, websocket.MessageText, frame); err != nil {
			t.Fatalf("answer %d: %v", i, err)
		}
		waitFor(t, ctx, conn, "reveal")
	}
	waitFor(t, ctx, conn, "finished")

	reports, _ := filepath.Glob(filepath.Join(g.dir, "results", "*.md"))
	if len(reports) != 1 {
		t.Fatalf("esperava 1 relatório gravado pelo avanço automático, veio %v", reports)
	}
	if strings.Contains(reports[0], "-PARCIAL") {
		t.Fatalf("partida completa não pode gravar parcial: %s", reports[0])
	}
	detail, _ := http.NewRequest(http.MethodGet, g.server.URL+"/api/admin/quizzes/"+itoa(g.quizID)+"?token="+g.token, nil)
	drec := httptest.NewRecorder()
	g.handler.ServeHTTP(drec, detail)
	if !strings.Contains(drec.Body.String(), `"state":"loaded"`) {
		t.Fatalf("depois do fim automático o quiz deveria voltar a loaded: %s", drec.Body.String())
	}
}
