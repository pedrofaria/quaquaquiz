package admin

import (
	"strings"
	"testing"
)

func TestNewToken_IsRandomPerBoot(t *testing.T) {
	seen := make(map[string]bool, 100)
	for i := 0; i < 100; i++ {
		tok, err := NewToken()
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		if seen[tok] {
			t.Fatalf("token repetido em %d sorteios: %q", i, tok)
		}
		seen[tok] = true
	}
}

func TestNewToken_Shape(t *testing.T) {
	tok, err := NewToken()
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if len(tok) < MinTokenChars {
		t.Fatalf("token curto demais: %d chars", len(tok))
	}
	if strings.ContainsAny(tok, "+/=") {
		t.Fatalf("token deveria ser base64url sem padding: %q", tok)
	}
}

func TestEqual(t *testing.T) {
	tok, _ := NewToken()
	if !Equal(tok, tok) {
		t.Fatal("token válido deveria comparar igual")
	}
	if Equal(tok, tok+"x") {
		t.Fatal("token diferente não pode comparar igual")
	}
	if Equal("", "") {
		t.Fatal("strings vazias não podem ser aceitas")
	}
	if Equal("curto", "curto") {
		t.Fatal("token abaixo do tamanho mínimo não pode ser aceito")
	}
	// Must not panic on very different lengths.
	long := strings.Repeat("a", 500)
	if Equal(long, tok) || Equal(tok, long) {
		t.Fatal("comparação de tamanhos diferentes deve ser falsa")
	}
}
