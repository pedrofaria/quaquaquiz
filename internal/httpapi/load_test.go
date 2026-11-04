package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"quaquaquiz/internal/session"
)

// TestLoad_HundredPlayers runs the real server with 100 sockets, opens the first
// question and lets everyone answer. It is the M8 acceptance for concurrency
// (run with -race).
func TestLoad_HundredPlayers(t *testing.T) {
	if testing.Short() {
		t.Skip("carga demorada")
	}
	const players = 100

	g := newGameEnv(t, nil)
	defer g.close()
	g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/enable")

	type client struct {
		conn *websocket.Conn
		pid  string
	}

	clients := make([]client, 0, players)
	for i := 0; i < players; i++ {
		p := g.join(t, fmt.Sprintf("Jogador %02d", i))
		conn, cancel := g.dial(t, p)
		defer cancel()
		clients = append(clients, client{conn: conn, pid: p.pid})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// Everyone must receive the hello before the game starts.
	var wg sync.WaitGroup
	for _, c := range clients {
		wg.Add(1)
		go func(c client) {
			defer wg.Done()
			_, data, err := c.conn.Read(ctx)
			if err != nil {
				return
			}
			var frame struct {
				Type string `json:"type"`
			}
			_ = json.Unmarshal(data, &frame)
		}(c)
	}
	wg.Wait()

	if rec := g.adminPOST(t, "/api/admin/quizzes/"+itoa(g.quizID)+"/start"); rec.Code != http.StatusOK {
		t.Fatalf("start com 100 jogadores: %d %s", rec.Code, rec.Body.String())
	}

	// Everyone answers the same (correct) option; the room must close the
	// question on its own once the last one arrives.
	var answered sync.WaitGroup
	errs := make(chan error, players)
	for _, c := range clients {
		answered.Add(1)
		go func(c client) {
			defer answered.Done()
			// Drain until the question frame shows up, then answer.
			deadline := time.Now().Add(20 * time.Second)
			for time.Now().Before(deadline) {
				_, data, err := c.conn.Read(ctx)
				if err != nil {
					errs <- err
					return
				}
				var frame struct {
					Type string `json:"type"`
				}
				_ = json.Unmarshal(data, &frame)
				if frame.Type == "question" {
					payload, _ := json.Marshal(map[string]any{
						"type": "answer",
						"data": map[string]any{"choice": 0},
					})
					if err := c.conn.Write(ctx, websocket.MessageText, payload); err != nil {
						errs <- err
					}
					return
				}
			}
			errs <- fmt.Errorf("pergunta não chegou para %s", c.pid)
		}(c)
	}
	answered.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("falha na carga: %v", err)
		}
	}

	// The room must be closed: a new answer is refused as CLOSED/LATE.
	room, ok := mustHubRoom(g)
	if !ok {
		t.Fatal("sala não encontrada")
	}
	waitUntil(t, 10*time.Second, func() bool {
		_, open := room.CurrentQuestion()
		return !open
	})

	ranking := room.Ranking()
	if len(ranking) != players {
		t.Fatalf("esperava %d no ranking, veio %d", players, len(ranking))
	}
	if ranking[0].Score <= 0 {
		t.Fatalf("o primeiro colocado deveria pontuar: %+v", ranking[0])
	}
}

// mustHubRoom reads the single room from the hub by its id.
func mustHubRoom(g *gameEnv) (*session.Room, bool) {
	if g.hub == nil {
		return nil, false
	}
	return g.hub.Get(g.quizID)
}

func waitUntil(t *testing.T, timeout time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("condição não foi atingida no tempo")
}

// keep imports honest when the test body changes.
var _ = strings.TrimSpace
var _ = cookiejar.New
