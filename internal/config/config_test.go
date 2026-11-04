package config

import (
	"errors"
	"fmt"
	"net"
	"strings"
	"syscall"
	"testing"
)

// fakeListener satisfies net.Listener without opening a real socket.
type fakeListener struct{ closed bool }

func (f *fakeListener) Accept() (net.Conn, error) { return nil, errors.New("fake") }
func (f *fakeListener) Close() error              { f.closed = true; return nil }
func (f *fakeListener) Addr() net.Addr            { return &net.TCPAddr{IP: net.IPv4zero, Port: 0} }

// fakeBinder occupies a set of ports and records the order of attempts.
func fakeBinder(busy ...int) (Binder, *[]int) {
	blocked := make(map[int]bool, len(busy))
	for _, p := range busy {
		blocked[p] = true
	}
	var tries []int
	bind := func(port int) (net.Listener, error) {
		tries = append(tries, port)
		if blocked[port] {
			return nil, errors.New("address already in use")
		}
		return &fakeListener{}, nil
	}
	return bind, &tries
}

func TestPortScan_TriesEightyFirst(t *testing.T) {
	bind, tries := fakeBinder()
	chosen, err := Listen(Options{}, bind)
	if err != nil {
		t.Fatalf("esperava sucesso, veio erro: %v", err)
	}
	if chosen.Port != 80 {
		t.Fatalf("esperava porta 80, veio %d", chosen.Port)
	}
	if chosen.FallbackFrom != 0 {
		t.Fatalf("não deveria registrar fallback, veio %d", chosen.FallbackFrom)
	}
	if len(*tries) != 1 || (*tries)[0] != 80 {
		t.Fatalf("esperava tentar só a 80, tentou %v", *tries)
	}
	if note := chosen.PortNote(); note != "porta 80" {
		t.Fatalf("nota inesperada: %q", note)
	}
}

func TestPortScan_FallsBackTo8000WhenEightyBusy(t *testing.T) {
	bind, tries := fakeBinder(80)
	chosen, err := Listen(Options{}, bind)
	if err != nil {
		t.Fatalf("esperava sucesso, veio erro: %v", err)
	}
	if chosen.Port != 8000 {
		t.Fatalf("esperava 8000, veio %d", chosen.Port)
	}
	if chosen.FallbackFrom != 80 {
		t.Fatalf("esperava fallback de 80, veio %d", chosen.FallbackFrom)
	}
	if note := chosen.PortNote(); note != "porta 8000 (80 em uso)" {
		t.Fatalf("nota inesperada: %q", note)
	}
	if chosen.FallbackReason != "em uso" {
		t.Fatalf("motivo inesperado: %q", chosen.FallbackReason)
	}
	if len(*tries) != 2 {
		t.Fatalf("esperava 2 tentativas, veio %v", *tries)
	}
}

func TestPortScan_ReportsPermissionDeniedInsteadOfInUse(t *testing.T) {
	// Port 80 without root: the fallback reason is "no permission", not "in use".
	bind := func(port int) (net.Listener, error) {
		if port == 80 {
			return nil, fmt.Errorf("listen tcp :80: bind: %w", syscall.EACCES)
		}
		return &fakeListener{}, nil
	}
	chosen, err := Listen(Options{}, bind)
	if err != nil {
		t.Fatalf("esperava sucesso, veio %v", err)
	}
	if chosen.FallbackReason != "sem permissão" {
		t.Fatalf("motivo deveria ser 'sem permissão', veio %q", chosen.FallbackReason)
	}
	if note := chosen.PortNote(); note != "porta 8000 (80 sem permissão)" {
		t.Fatalf("nota inesperada: %q", note)
	}
}

func TestPortScan_SkipsBusyFallbackPorts(t *testing.T) {
	bind, _ := fakeBinder(80, 8000, 8001)
	chosen, err := Listen(Options{}, bind)
	if err != nil {
		t.Fatalf("esperava sucesso, veio erro: %v", err)
	}
	if chosen.Port != 8002 {
		t.Fatalf("esperava 8002, veio %d", chosen.Port)
	}
}

func TestPortScan_StopsAt8999(t *testing.T) {
	all := make([]int, 0, 1001)
	all = append(all, 80)
	for p := FirstFallbackPort; p <= LastFallbackPort; p++ {
		all = append(all, p)
	}
	bind, tries := fakeBinder(all...)
	_, err := Listen(Options{}, bind)
	if !errors.Is(err, ErrNoPortAvailable) {
		t.Fatalf("esperava ErrNoPortAvailable, veio %v", err)
	}
	if got := len(*tries); got != 1001 {
		t.Fatalf("esperava 1001 tentativas (80 + 1000), veio %d", got)
	}
	if last := (*tries)[len(*tries)-1]; last != LastFallbackPort {
		t.Fatalf("última tentativa deveria ser %d, foi %d", LastFallbackPort, last)
	}
	if msg := err.Error(); !strings.Contains(msg, "8000 e 8999") {
		t.Fatalf("mensagem deveria citar a faixa, veio %q", msg)
	}
}

func TestExplicitPort_FailsWhenBusyWithoutFallback(t *testing.T) {
	bind, tries := fakeBinder(8123, 8000)
	_, err := Listen(Options{ExplicitPort: 8123}, bind)
	if err == nil {
		t.Fatal("esperava erro: porta forçada ocupada deve falhar o boot")
	}
	if !strings.Contains(err.Error(), "8123") {
		t.Fatalf("mensagem deveria citar a porta, veio %q", err.Error())
	}
	if len(*tries) != 1 {
		t.Fatalf("não deveria tentar fallback, tentou %v", *tries)
	}
}

func TestExplicitPort_UsesItWhenFree(t *testing.T) {
	bind, _ := fakeBinder()
	chosen, err := Listen(Options{ExplicitPort: 9100}, bind)
	if err != nil {
		t.Fatalf("esperava sucesso, veio %v", err)
	}
	if chosen.Port != 9100 || chosen.FallbackFrom != 0 {
		t.Fatalf("esperava 9100 sem fallback, veio %+v", chosen)
	}
}

func TestParseFlags(t *testing.T) {
	cases := []struct {
		args    []string
		want    int
		wantErr bool
	}{
		{args: nil, want: 0},
		{args: []string{"-p", "80"}, want: 80},
		{args: []string{"-p=8080"}, want: 8080},
		{args: []string{"--port", "8000"}, want: 8000},
		{args: []string{"--port=8999"}, want: 8999},
		{args: []string{"-p"}, wantErr: true},
		{args: []string{"-p", "abc"}, wantErr: true},
		{args: []string{"-p", "0"}, wantErr: true},
		{args: []string{"-p", "70000"}, wantErr: true},
		{args: []string{"--help"}, wantErr: true},
	}
	for _, tc := range cases {
		got, err := ParseFlags(tc.args)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("args %v: esperava erro, veio %+v", tc.args, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("args %v: erro inesperado: %v", tc.args, err)
		}
		if got.ExplicitPort != tc.want {
			t.Fatalf("args %v: esperava %d, veio %d", tc.args, tc.want, got.ExplicitPort)
		}
	}
}

func TestHostForLink_AlwaysReturnsSomething(t *testing.T) {
	if host := HostForLink(); host == "" {
		t.Fatal("HostForLink não pode devolver vazio")
	}
}

func TestIsPrivate(t *testing.T) {
	priv := []string{"10.0.0.1", "172.16.5.4", "172.31.255.254", "192.168.0.10"}
	pub := []string{"8.8.8.8", "172.32.0.1", "1.1.1.1"}
	for _, s := range priv {
		if !isPrivate(net.ParseIP(s)) {
			t.Fatalf("%s deveria ser privado", s)
		}
	}
	for _, s := range pub {
		if isPrivate(net.ParseIP(s)) {
			t.Fatalf("%s não deveria ser privado", s)
		}
	}
}
