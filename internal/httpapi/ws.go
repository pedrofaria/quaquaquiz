package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/session"
)

// WebSocket close codes used by the panel contract (specs/05 §7.1).
const (
	closeUnauthorized websocket.StatusCode = 4403
	closeNoSession    websocket.StatusCode = 4401
	closeReplaced     websocket.StatusCode = 4409
	closeBadFrame     websocket.StatusCode = 4400
)

// maxFrameBytes is the frame ceiling from specs/05 §7.2.
const maxFrameBytes = 64 << 10

// socket is one connected client (player or panel).
type socket struct {
	conn  *websocket.Conn
	room  *session.Room
	pid   string
	admin bool
	write sync.Mutex
}

// registry tracks live sockets so a reconnection can close the previous one
// (one socket per identity, C-36).
type registry struct {
	mu sync.Mutex
	m  map[string]*socket
}

func newRegistry() *registry { return &registry{m: make(map[string]*socket)} }

func (r *registry) put(key string, s *socket) (previous *socket) {
	r.mu.Lock()
	defer r.mu.Unlock()
	prev := r.m[key]
	r.m[key] = s
	return prev
}

func (r *registry) remove(key string, s *socket) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m[key] == s {
		delete(r.m, key)
	}
}

// handleWS upgrades the connection, identifies the caller and pumps events.
func (d Deps) handleWS(w http.ResponseWriter, r *http.Request) {
	// Origin is checked by the library (same host only). Keep it enabled: a page
	// on another origin must not open a socket with the participant cookie.
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		CompressionMode: websocket.CompressionDisabled,
	})
	if err != nil {
		return
	}
	conn.SetReadLimit(maxFrameBytes)
	defer conn.CloseNow()

	s, code, reason := d.identify(r, conn)
	if s == nil {
		_ = conn.Close(code, reason)
		return
	}
	defer s.close()

	key := s.key()
	if previous := d.sockets.put(key, s); previous != nil {
		_ = previous.conn.Close(closeReplaced, "outra conexão deste jogador")
	}
	defer d.sockets.remove(key, s)

	// Subscribe before the hello, so no event is missed between the two.
	unsubscribe := s.room.AddListener(func(ev session.Event) { s.sendEvent(ev) })
	defer unsubscribe()

	s.sendHello()

	d.pump(r.Context(), s)
}

// identify decides who is on the other side of the socket.
func (d Deps) identify(r *http.Request, conn *websocket.Conn) (*socket, websocket.StatusCode, string) {
	quizParam := r.URL.Query().Get("quiz")
	tokenOK := d.Token != "" && admin.Authorized(r, d.Token)
	cookieQuiz, pid, cookieOK := readParticipantCookie(r)

	if tokenOK && quizParam != "" {
		id, ok := atoi(quizParam)
		if !ok {
			return nil, closeUnauthorized, "quiz inválido"
		}
		entry, found := d.Store.Lookup(id)
		if !found || entry.Quiz == nil {
			return nil, closeUnauthorized, "quiz não encontrado"
		}
		return &socket{conn: conn, room: d.room(entry), admin: true}, 0, ""
	}
	if tokenOK {
		return nil, closeUnauthorized, "informe ?quiz=<id>"
	}
	if cookieOK {
		room, found := d.Hub.Get(cookieQuiz)
		if !found {
			return nil, closeNoSession, "sessão expirada"
		}
		if _, ok := room.Participant(pid); !ok {
			return nil, closeNoSession, "jogador não encontrado"
		}
		if _, err := room.AttachSocket(pid); err != nil {
			return nil, closeNoSession, "você foi removido da sala"
		}
		return &socket{conn: conn, room: room, pid: pid}, 0, ""
	}
	return nil, closeUnauthorized, "sem sessão"
}

func (s *socket) key() string {
	if s.admin {
		return "admin:" + itoa(s.room.QuizID)
	}
	return "player:" + s.pid
}

func (s *socket) close() {
	if s.admin {
		return
	}
	s.room.DetachSocket(s.pid)
}

// send writes one frame. coder/websocket allows a single concurrent writer.
func (s *socket) send(payload []byte) {
	s.write.Lock()
	defer s.write.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = s.conn.Write(ctx, websocket.MessageText, payload)
}

// sendJSON wraps the contract envelope: {v, type, ts, data}.
func (s *socket) sendJSON(kind string, data any) {
	payload, err := json.Marshal(map[string]any{
		"v":    1,
		"type": kind,
		"ts":   time.Now().UnixMilli(),
		"data": data,
	})
	if err != nil {
		return
	}
	s.send(payload)
}

func (s *socket) sendHello() {
	out := map[string]any{
		"role":       roleOf(s),
		"serverTime": time.Now().UnixMilli(),
		"state":      s.room.Snapshot(s.pid),
		"quiz": map[string]any{
			"id":   s.room.QuizID,
			"name": s.room.Name,
		},
		"participants": s.room.Participants(),
	}
	if !s.admin {
		if profile, ok := s.room.Profile(s.pid); ok {
			out["me"] = profile
		}
	}
	s.sendJSON("hello_ok", out)
}

func roleOf(s *socket) string {
	if s.admin {
		return "admin"
	}
	return "player"
}

// sendEvent filters and personalizes events per role (specs/05 §7.4).
func (s *socket) sendEvent(ev session.Event) {
	switch ev.Type {
	case "reveal":
		reveal, ok := ev.Data.(session.RevealData)
		if !ok {
			return
		}
		if !s.admin {
			// PersonalOutcome returns (myChoice, points): keep the order right.
			reveal.MyChoice, reveal.Points = s.room.PersonalOutcome(s.pid)
		}
		s.sendJSON("reveal", reveal)
	case "leaderboard":
		if !s.admin && !s.room.Config.ShowLeaderboard {
			return
		}
		s.sendJSON("leaderboard", ev.Data)
	default:
		// question, lobby, finished reach both roles.
		s.sendJSON(ev.Type, ev.Data)
	}
}

// pump reads client frames until the socket closes.
func (d Deps) pump(ctx context.Context, s *socket) {
	for {
		typ, data, err := s.conn.Read(ctx)
		if err != nil {
			return
		}
		if typ != websocket.MessageText {
			s.sendJSON("error", map[string]any{"code": "BAD_FRAME", "message": "esperado texto"})
			_ = s.conn.Close(closeBadFrame, "frame inválido")
			return
		}
		var frame struct {
			Type string          `json:"type"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(data, &frame); err != nil {
			s.sendJSON("error", map[string]any{"code": "BAD_FRAME", "message": "JSON inválido"})
			continue
		}
		switch frame.Type {
		case "ping":
			s.sendJSON("pong", map[string]any{"serverTime": time.Now().UnixMilli()})
		case "answer":
			d.handleAnswer(s, frame.Data)
		case "hello":
			s.sendHello()
		default:
			s.sendJSON("error", map[string]any{
				"code": "UNKNOWN_EVENT", "message": "evento desconhecido: " + frame.Type,
			})
		}
	}
}

func (d Deps) handleAnswer(s *socket, raw json.RawMessage) {
	if s.admin {
		s.sendJSON("error", map[string]any{"code": "FORBIDDEN", "message": "admin não responde"})
		return
	}
	var body struct {
		Choice int `json:"choice"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		s.sendJSON("error", map[string]any{"code": "BAD_FRAME", "message": "resposta inválida"})
		return
	}
	res, err := s.room.Answer(s.pid, body.Choice, nowFunc(d))
	if err != nil {
		code := "ANSWER_REJECTED"
		switch err {
		case session.ErrLate:
			code = "LATE"
		case session.ErrQuestionClosed:
			code = "CLOSED"
		case session.ErrLocked:
			code = "LOCKED"
		case session.ErrInvalidChoice:
			code = "INVALID"
		}
		s.sendJSON("answer_rejected", map[string]any{"code": code})
		return
	}
	s.sendJSON("answer_accepted", map[string]any{
		"choice":  res.Choice,
		"changed": res.Changed,
	})
	if res.Locked {
		s.sendJSON("answer_locked", map[string]any{})
	}
}
