package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"quaquaquiz/internal/admin"
	"quaquaquiz/internal/config"
	"quaquaquiz/internal/httpapi"
	"quaquaquiz/web"
)

// version is injected at build time (see Makefile) and reported by /healthz.
var version = "dev"

// shutdownGrace is how long open connections get to finish.
const shutdownGrace = 5 * time.Second

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalf("quaquaquiz: %v", err)
	}
}

func run(args []string) error {
	opts, err := config.ParseFlags(args)
	if err != nil {
		return fmt.Errorf("%w (uso: quaquaquiz [-p PORTA] | [--port=PORTA])", err)
	}

	chosen, err := config.Listen(opts, config.TCPBinder)
	if err != nil {
		return err
	}
	defer chosen.Close()

	token, err := admin.NewToken()
	if err != nil {
		return err
	}

	handler := httpapi.Server(httpapi.Deps{
		Assets:  web.FS(),
		Version: version,
	})

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	printBanner(chosen, token)

	// Graceful shutdown: the product loses state on restart by design (memory
	// only), but it must not drop in-flight requests.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		if err := srv.Serve(chosen.Listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("servir: %w", err)
	case <-ctx.Done():
		fmt.Println("\nencerrando…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func printBanner(chosen config.Chosen, token string) {
	host := config.HostForLink()
	base := fmt.Sprintf("http://%s:%d", host, chosen.Port)

	fmt.Println("quaquaquiz " + version)
	fmt.Println(chosen.PortNote())
	fmt.Println()
	fmt.Printf("  Painel:  %s/admin?token=%s\n", base, token)
	fmt.Printf("  Jogador: %s\n", base)
	fmt.Printf("  Local:   http://127.0.0.1:%d/healthz\n", chosen.Port)

	if ips := config.LANIPs(); len(ips) > 1 {
		fmt.Println()
		fmt.Println("  Outros endereços desta máquina:")
		for _, ip := range ips[1:] {
			fmt.Printf("    http://%s:%d\n", ip, chosen.Port)
		}
	}
	fmt.Println()
	fmt.Println("  O token muda a cada inicialização. Ele é a única credencial do painel.")
	fmt.Println("  Ctrl+C para encerrar.")
}
