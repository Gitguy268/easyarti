// Easyarti runs the upstream Arti executable in the foreground.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const version = "1.0.0"

const help = `easyarti · local Tor proxy

  easyarti [start] [--port 9150]   Start Arti here. Ctrl+C stops it.
  easyarti doctor [--port 9150]    Check Arti and port availability offline
  easyarti status [--port 9150]    Test the local SOCKS5 handshake only
  easyarti check  [--port 9150]    Ask check.torproject.org via the proxy
  easyarti url    [--port 9150]    Print the SOCKS5 URL for your app
  easyarti --version              Show the launcher version

Only apps configured to use this proxy will use Tor. Enable proxy DNS.
Starting connects directly to Tor without loading your usual Arti config.`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "easyarti:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "start"
	if len(args) > 0 && args[0] != "" && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}
	flags := flag.NewFlagSet("easyarti", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	portText := flags.String("port", "9150", "SOCKS port")
	showVersion := flags.Bool("version", false, "show version")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Println(help)
		return nil
	} else if err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected argument, see easyarti --help")
	}
	if *showVersion {
		fmt.Println("easyarti", version)
		return nil
	}
	port, err := strconv.Atoi(*portText)
	if err != nil || port < 1024 || port > 65535 {
		return errors.New("use a port between 1024 and 65535")
	}
	addr := "127.0.0.1:" + strconv.Itoa(port)
	switch cmd {
	case "help":
		fmt.Println(help)
	case "url":
		fmt.Println("socks5h://" + addr)
	case "status":
		if err := handshake(addr); err != nil {
			return fmt.Errorf("no working SOCKS5 proxy at %s: %w", addr, err)
		}
		fmt.Printf("SOCKS5 answered at %s. Run easyarti check --port %d to verify Tor.\n", addr, port)
	case "check":
		if err := checkTor(addr); err != nil {
			return fmt.Errorf("Tor not verified via %s: %w", addr, err)
		}
		fmt.Println("Tor Project confirmed this request used Tor via", addr)
	case "doctor", "start":
		arti, err := exec.LookPath("arti")
		if err != nil || !filepath.IsAbs(arti) {
			return errors.New("cannot find arti in an absolute directory on PATH. Install with 'brew install arti' or 'cargo install --locked arti'")
		}
		listener, err := net.Listen("tcp4", addr)
		if err != nil {
			return fmt.Errorf("%s unavailable, try another --port: %w", addr, err)
		}
		listener.Close()
		if cmd == "doctor" {
			fmt.Printf("Port free   %s\nArti path   %s\n", addr, arti)
			probe := exec.Command(arti, "--version")
			probe.Stdout, probe.Stderr = os.Stdout, os.Stderr
			return probe.Run()
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		config, err := emptyConfig(home)
		if err != nil {
			return err
		}
		fmt.Printf(`
  easyarti   /   Starting a local Tor proxy

  Proxy      socks5h://%s
  Verify     easyarti check --port %d
  Stop       Ctrl+C in this terminal

  Wait for "proxy now functional" before connecting your app.
  Only configured apps use Tor. Enable DNS through the proxy.

`, addr, port)
		// Replace the launcher so signals go straight to Arti and no daemon is left behind.
		return syscall.Exec(arti, proxyArgs(config, addr), os.Environ())
	default:
		return errors.New("unknown command, see easyarti --help")
	}
	return nil
}

// An explicit empty file keeps Arti from loading unrelated listeners or services.
func emptyConfig(home string) (string, error) {
	if !filepath.IsAbs(home) {
		return "", errors.New("expected an absolute home directory")
	}
	dir := filepath.Join(home, ".easyarti")
	if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return "", fmt.Errorf("%s must be a private directory (mode 0700)", dir)
	}
	path := filepath.Join(dir, "empty.toml")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err == nil {
		return path, f.Close()
	}
	if !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err = os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != 0 {
		return "", fmt.Errorf("expected an empty regular file at %s", path)
	}
	return path, nil
}

func proxyArgs(config, addr string) []string {
	return []string{"arti", "proxy", "-c", config,
		"-o", `proxy.socks_listen="` + addr + `"`,
		"-o", `storage.state_dir="${USER_HOME}/.easyarti/state"`,
		"-o", `storage.cache_dir="${USER_HOME}/.easyarti/cache"`,
		"-o", `storage.port_info_file=""`,
		"-l", "warn,arti::subcommands::proxy=info,arti::proxy=info"}
}

func handshake(addr string) error {
	conn, err := net.DialTimeout("tcp4", addr, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	if _, err := conn.Write([]byte{5, 1, 0}); err != nil {
		return err
	}
	var reply [2]byte
	if _, err := io.ReadFull(conn, reply[:]); err != nil {
		return err
	}
	if reply != [2]byte{5, 0} {
		return errors.New("unexpected SOCKS5 greeting")
	}
	return nil
}
