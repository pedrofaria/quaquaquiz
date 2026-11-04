package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"quaquaquiz/internal/admin"
)

const testToken = "0123456789abcdef0123456789abcdef"

func adminServer(t *testing.T) (http.Handler, string) {
	t.Helper()
	dir := t.TempDir()
	store := admin.NewStore(dir)
	return Server(Deps{
		Assets:  testAssets(),
		Version: "test",
		Token:   testToken,
		Store:   store,
	}), dir
}

func do(t *testing.T, h http.Handler, method, target string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func problemCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("resposta não é JSON: %v (%s)", err, rec.Body.String())
	}
	code, _ := body["code"].(string)
	return code
}

func TestTADM1_RejectsMissingOrWrongToken(t *testing.T) {
	h, _ := adminServer(t)

	rec := do(t, h, http.MethodGet, "/api/admin/quizzes", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("sem token: esperava 403, veio %d", rec.Code)
	}
	if code := problemCode(t, rec); code != "FORBIDDEN" {
		t.Fatalf("sem token: esperava code FORBIDDEN, veio %q", code)
	}

	rec = do(t, h, http.MethodGet, "/api/admin/quizzes?token=curto", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("token curto: esperava 403, veio %d", rec.Code)
	}

	rec = do(t, h, http.MethodGet, "/api/admin/quizzes?token="+testToken[:len(testToken)-1]+"X", nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("token errado: esperava 403, veio %d", rec.Code)
	}
}

func TestTADM1_AcceptsQueryAndHeaderToken(t *testing.T) {
	h, _ := adminServer(t)

	rec := do(t, h, http.MethodGet, "/api/admin/quizzes?token="+testToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("token na query: esperava 200, veio %d (%s)", rec.Code, rec.Body.String())
	}

	rec = do(t, h, http.MethodGet, "/api/admin/quizzes", map[string]string{admin.TokenHeader: testToken})
	if rec.Code != http.StatusOK {
		t.Fatalf("token no header: esperava 200, veio %d", rec.Code)
	}
}

func TestListQuizzes_EmptyDirCreatesExample(t *testing.T) {
	h, dir := adminServer(t)
	rec := do(t, h, http.MethodGet, "/api/admin/quizzes?token="+testToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", rec.Code)
	}

	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("esperava o quiz de exemplo, veio %d item(s)", len(body.Items))
	}
	if _, err := os.Stat(filepath.Join(dir, admin.ExampleFileName)); err != nil {
		t.Fatalf("o arquivo de exemplo deveria existir no diretório: %v", err)
	}
	item := body.Items[0]
	if item["state"] != "loaded" {
		t.Fatalf("estado inicial deveria ser loaded, veio %v", item["state"])
	}
	if _, hasErr := item["error"]; hasErr {
		t.Fatalf("o exemplo não deveria ter erro: %v", item)
	}
}

func TestListQuizzes_ReportsBrokenFileWithPath(t *testing.T) {
	h, dir := adminServer(t)
	broken := "name: X\nquestions:\n  - prompt: P?\n    correct: 9\n    choices: [a, b]\n"
	if err := os.WriteFile(filepath.Join(dir, "quebrado.qqq.yaml"), []byte(broken), 0o644); err != nil {
		t.Fatalf("escrever fixture: %v", err)
	}

	rec := do(t, h, http.MethodGet, "/api/admin/quizzes?token="+testToken, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200, veio %d", rec.Code)
	}
	var body struct {
		Items []struct {
			File  string `json:"file"`
			Error string `json:"error"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("JSON inválido: %v", err)
	}
	found := false
	for _, item := range body.Items {
		if item.File == "quebrado.qqq.yaml" {
			found = true
			if item.Error == "" {
				t.Fatal("item quebrado deveria trazer a mensagem de erro")
			}
		}
	}
	if !found {
		t.Fatalf("o arquivo quebrado deveria aparecer na lista: %s", rec.Body.String())
	}
}

func TestListQuizzes_DoesNotLeakAnswers(t *testing.T) {
	// The list endpoint must never expose the answer key: only the panel's
	// GET /api/admin/quizzes/{id} does that (specs/05 §5).
	h, _ := adminServer(t)
	rec := do(t, h, http.MethodGet, "/api/admin/quizzes?token="+testToken, nil)
	body := rec.Body.String()
	for _, forbidden := range []string{"correct", "isCorrect", "choices", "questions\""} {
		if contains(body, forbidden) {
			t.Fatalf("a lista não pode conter %q: %s", forbidden, body)
		}
	}
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && indexOf(haystack, needle) >= 0
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
