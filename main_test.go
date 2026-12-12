package main

import (
	"bytes"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBadArguments(t *testing.T) {
	for _, args := range [][]string{{"url", "--port", "-1"}, {"url", "--port", "0"}, {"url", "--port", "80"}, {"url", "--port", "65536"}, {"start", "--host", "0.0.0.0"}, {"url", "extra"}, {"unknown"}} {
		if run(args) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}

func TestEmptyConfig(t *testing.T) {
	home := t.TempDir()
	path, err := emptyConfig(home)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := emptyConfig(home); err != nil || again != path {
		t.Fatal("cannot reuse empty configuration", err)
	}
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := emptyConfig(home); err == nil {
		t.Fatal("accepted existing settings")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "existing" {
		t.Fatal("modified existing settings")
	}
	other := t.TempDir()
	if err := os.Symlink(filepath.Dir(path), filepath.Join(other, ".easyarti")); err != nil {
		t.Fatal(err)
	}
	if _, err := emptyConfig(other); err == nil {
		t.Fatal("followed symlink")
	}
}

func TestVerdict(t *testing.T) {
	if err := verdict(strings.NewReader(`{"IsTor":true,"IP":"192.0.2.1"}`)); err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{`{"IsTor":false}`, `{}`, `{"IsTor":"true"}`, `{"IsTor":true}x`, strings.Repeat(" ", 4097) + `{"IsTor":true}`} {
		if verdict(strings.NewReader(input)) == nil {
			t.Fatal("accepted invalid or negative response")
		}
	}
}

func TestLocalSOCKS(t *testing.T) {
	t.Setenv("NO_PROXY", "*")
	for _, mode := range []string{"status", "rejected", "check"} {
		t.Run(mode, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			deadline := time.Now().Add(4 * time.Second)
			listener.SetDeadline(deadline)
			done := make(chan error, 1)
			go func() {
				if mode == "check" {
					done <- checkTor(listener.Addr().String())
				} else {
					done <- handshake(listener.Addr().String())
				}
			}()
			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			conn.SetDeadline(deadline)
			expect := func(want []byte) {
				t.Helper()
				got := make([]byte, len(want))
				if _, err := io.ReadFull(conn, got); err != nil || !bytes.Equal(got, want) {
					t.Fatalf("got %x, want %x (%v)", got, want, err)
				}
			}
			expect([]byte{5, 1, 0})
			if mode == "rejected" {
				conn.Write([]byte{5, 255})
			} else {
				conn.Write([]byte{5, 0})
			}
			if mode == "check" {
				// A domain in the SOCKS request means the proxy resolves the name.
				host := "check.torproject.org"
				expect([]byte{5, 1, 0, 3, byte(len(host))})
				expect([]byte(host))
				expect([]byte{1, 187}) // HTTPS port 443
				conn.Write([]byte{5, 2, 0, 1, 0, 0, 0, 0, 0, 0})
			}
			err = <-done
			if (err == nil) != (mode == "status") {
				t.Fatalf("unexpected result: %v", err)
			}
		})
	}
}
