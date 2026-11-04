// Package config resolves everything that can be resolved before opening ports:
// command-line flags, port selection (with fallback) and LAN addresses.
//
// Rules (specs/17 §1.1): 80 -> 8000..8999, always bind 0.0.0.0, and the
// "-p/--port" flag disables the fallback (busy port = error, no improvisation).
package config

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"syscall"
)

// BindAddress is fixed by product decision: the class phones must reach the
// server over the local network (specs/17 §1.1, D-21).
const BindAddress = "0.0.0.0"

const (
	FirstFallbackPort = 8000
	LastFallbackPort  = 8999
	PreferredPort     = 80
)

// Options is the parsed command line.
type Options struct {
	// ExplicitPort is the port requested by -p. 0 means "not requested": use auto.
	ExplicitPort int
}

// ErrNoPortAvailable is returned when 80 and the whole 8000..8999 range fail.
var ErrNoPortAvailable = errors.New("nenhuma porta livre entre 8000 e 8999")

// ParseFlags reads only the flags this program knows.
// Accepts: -p 80, -p=80, --port 80, --port=80. Anything else is a usage error.
func ParseFlags(args []string) (Options, error) {
	var opts Options
	for i := 0; i < len(args); i++ {
		arg := args[i]
		value := ""
		hasInline := false

		switch {
		case arg == "-p" || arg == "--port":
			if i+1 >= len(args) {
				return Options{}, fmt.Errorf("%s: falta o valor da porta", arg)
			}
			i++
			value = args[i]
		case strings.HasPrefix(arg, "-p="):
			value, hasInline = strings.TrimPrefix(arg, "-p="), true
		case strings.HasPrefix(arg, "--port="):
			value, hasInline = strings.TrimPrefix(arg, "--port="), true
		default:
			return Options{}, fmt.Errorf("argumento desconhecido: %s", arg)
		}
		_ = hasInline

		port, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return Options{}, fmt.Errorf("porta inválida %q: use um número entre 1 e 65535", value)
		}
		if port < 1 || port > 65535 {
			return Options{}, fmt.Errorf("porta fora da faixa: %d (use 1..65535)", port)
		}
		opts.ExplicitPort = port
	}
	return opts, nil
}

// Binder opens (and returns) a listener. It is a function so tests can
// simulate busy ports without depending on the machine.
type Binder func(port int) (net.Listener, error)

// TCPBinder is the real binder: it listens on all interfaces.
func TCPBinder(port int) (net.Listener, error) {
	return net.Listen("tcp", net.JoinHostPort(BindAddress, strconv.Itoa(port)))
}

// Chosen describes how the port was obtained.
type Chosen struct {
	Listener net.Listener
	Port     int
	// FallbackFrom keeps the preferred port (80) when it failed, so the log can
	// explain to a human why it is not 80.
	FallbackFrom int
	// FallbackReason says *why* the preferred port failed: "in use" or
	// "no permission" (D-17/D-20: a human must understand the fallback).
	FallbackReason string
}

// Listen picks the port and returns the already open listener (bind-and-react,
// D-16: never "check availability then open").
//
// With ExplicitPort set, only that port is tried: on failure the boot fails
// (D-23/D-26). Without the flag it tries 80 and then 8000..8999.
func Listen(opts Options, bind Binder) (Chosen, error) {
	if opts.ExplicitPort != 0 {
		ln, err := bind(opts.ExplicitPort)
		if err != nil {
			return Chosen{}, fmt.Errorf("porta %d definida por -p indisponível "+
				"(o fallback automático está desligado): %w", opts.ExplicitPort, err)
		}
		return Chosen{Listener: ln, Port: opts.ExplicitPort}, nil
	}

	ln, err := bind(PreferredPort)
	if err == nil {
		return Chosen{Listener: ln, Port: PreferredPort}, nil
	}
	preferredErr := err

	reason := reasonFor(preferredErr)
	for port := FirstFallbackPort; port <= LastFallbackPort; port++ {
		ln, err := bind(port)
		if err == nil {
			return Chosen{
				Listener:       ln,
				Port:           port,
				FallbackFrom:   PreferredPort,
				FallbackReason: reason,
			}, nil
		}
	}
	return Chosen{}, fmt.Errorf("%w (porta %d: %v)", ErrNoPortAvailable, PreferredPort, preferredErr)
}

// PortNote is the short text the boot prints next to the port.
func (c Chosen) PortNote() string {
	if c.FallbackFrom == 0 {
		return "porta " + strconv.Itoa(c.Port)
	}
	reason := c.FallbackReason
	if reason == "" {
		reason = "indisponível"
	}
	return fmt.Sprintf("porta %d (%d %s)", c.Port, c.FallbackFrom, reason)
}

// reasonFor turns a bind error into a short explanation for a human.
// Port 80 fails in two very different ways: busy (IIS, another app) or
// permission denied (Linux/macOS forbid unprivileged ports below 1024).
func reasonFor(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM) ||
		strings.Contains(strings.ToLower(err.Error()), "permission denied") {
		return "sem permissão"
	}
	return "em uso"
}

// Close closes the listener when the caller gives up after opening it.
func (c Chosen) Close() error {
	if c.Listener == nil {
		return nil
	}
	return c.Listener.Close()
}

// LANIPs returns non-loopback IPv4 addresses of active interfaces, private
// ranges first (that is what the class can actually reach).
func LANIPs() []string {
	var priv, other []string
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.To4() == nil {
				continue
			}
			if ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if isPrivate(ip) {
				priv = append(priv, ip.String())
			} else {
				other = append(other, ip.String())
			}
		}
	}
	return append(priv, other...)
}

// PrimaryIP is the first private LAN IP, or "" when there is no network.
func PrimaryIP() string {
	if ips := LANIPs(); len(ips) > 0 {
		return ips[0]
	}
	return ""
}

// HostForLink returns the host used in printed URLs: the LAN IP when there is
// one (phones need it), otherwise 127.0.0.1.
func HostForLink() string {
	if ip := PrimaryIP(); ip != "" {
		return ip
	}
	return "127.0.0.1"
}

func isPrivate(ip net.IP) bool {
	v4 := ip.To4()
	if v4 == nil {
		return false
	}
	switch {
	case v4[0] == 10:
		return true
	case v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31:
		return true
	case v4[0] == 192 && v4[1] == 168:
		return true
	}
	return false
}

var _ io.Closer = Chosen{}
