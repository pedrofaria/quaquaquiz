package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"dist/index.html":      {Data: []byte("<!doctype html><div id=app class=isolate></div>")},
		"dist/assets/app-1.js": {Data: []byte("console.log('qq')")},
	}
}

func newTestServer() http.Handler {
	return Server(Deps{Assets: testAssets(), Version: "test"})
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	newTestServer().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf(`esperava status "ok", veio %v`, body["status"])
	}
	if body["version"] != "test" {
		t.Fatalf("esperava version test, veio %v", body["version"])
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "no-referrer",
		"X-Frame-Options":        "DENY",
	}
	for k, v := range want {
		if got := rec.Header().Get(k); got != v {
			t.Fatalf("%s: esperava %q, veio %q", k, v, got)
		}
	}
	if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Fatalf("CSP ausente ou inesperada: %q", csp)
	}
}

func TestEmbed_ServesIndexOnUnknownPath(t *testing.T) {
	for _, p := range []string{"/", "/admin", "/q/4821", "/qualquer/coisa"} {
		rec := httptest.NewRecorder()
		newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: esperava 200 (fallback da SPA), veio %d", p, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "<div id=app") {
			t.Fatalf("%s: esperava index.html, veio %q", p, rec.Body.String())
		}
	}
}

func TestEmbed_ServesAssetsWithLongCache(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app-1.js", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("asset deveria ser cacheado como immutable, veio %q", cc)
	}
}

func TestAPINotFoundIsJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/nao-existe", nil))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("esperava 404, veio %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/problem+json") {
		t.Fatalf("esperava problem+json, veio %q", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("resposta não é JSON: %v", err)
	}
	if body["code"] != "NOT_FOUND" {
		t.Fatalf(`esperava code NOT_FOUND, veio %v`, body["code"])
	}
}

func TestWS_RequiresUpgrade(t *testing.T) {
	// A plain GET on /ws is not a WebSocket handshake: the library answers 426.
	rec := httptest.NewRecorder()
	newTestServer().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ws", nil))
	if rec.Code != http.StatusUpgradeRequired {
		t.Fatalf("esperava 426 (Upgrade Required), veio %d", rec.Code)
	}
}

func TestNoAssets_FailsLoudly(t *testing.T) {
	rec := httptest.NewRecorder()
	Server(Deps{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("esperava 500 sem assets, veio %d", rec.Code)
	}
	// The API keeps working without a frontend.
	rec = httptest.NewRecorder()
	Server(Deps{}).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz deveria funcionar mesmo sem assets, veio %d", rec.Code)
	}
	_, _ = io.Copy(io.Discard, rec.Body)
}
