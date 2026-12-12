package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"sambista/internal/samba"
	"sambista/internal/version"
	"sambista/internal/web"
)

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fs.String("listen", "0.0.0.0:8080", "listen address")
	demo := fs.Bool("demo", false, "sample data, no system changes")
	common := addCommon(fs)
	_ = fs.Parse(args)

	stateDir := *common.stateDir
	if stateDir == "" {
		stateDir = defaultStateDir()
	}
	var mgr samba.Manager
	if *demo {
		mgr = samba.NewDemo()
	} else {
		mgr = samba.NewSystem(*common.config, stateDir)
	}
	auth, generated, err := web.NewAuth(filepath.Join(stateDir, "state.json"), *demo)
	if err != nil {
		fatal(err)
	}
	if generated != "" {
		fmt.Printf("Admin password: %s\nSave it. It will not be shown again.\n\n", generated)
	}
	if *demo {
		fmt.Println("Admin password: demo")
		fmt.Println("Demo mode: sample data, nothing is written.")
	}

	srv := &http.Server{
		Addr:              *listen,
		Handler:           web.NewServer(mgr, auth, *demo),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	fmt.Printf("Sambista %s\n", version.Version)
	if !*demo {
		fmt.Printf("Config   %s\n", *common.config)
		fmt.Printf("State    %s\n", stateDir)
	}
	for _, u := range urls(*listen) {
		fmt.Printf("Open     %s\n", u)
	}
	if !*demo {
		sys := samba.NewSystem(*common.config, stateDir)
		if !sys.Root {
			fmt.Println("Warning  not root; saves, users, and service actions will fail")
		}
	}
	fmt.Println()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fatal(err)
		}
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}
}

func urls(listen string) []string {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return []string{"http://" + listen}
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		out := []string{"http://127.0.0.1:" + port}
		for _, ip := range samba.LANAddresses() {
			out = append(out, "http://"+net.JoinHostPort(ip, port))
		}
		return out
	}
	return []string{"http://" + net.JoinHostPort(host, port)}
}

func readPassword(stdin, confirm bool) (string, error) {
	r := bufio.NewReader(os.Stdin)
	if stdin {
		line, err := r.ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	restore := hideInput()
	defer restore()
	fmt.Fprint(os.Stderr, "Password: ")
	first, err := r.ReadString('\n')
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	first = strings.TrimRight(first, "\r\n")
	if confirm {
		fmt.Fprint(os.Stderr, "Again: ")
		second, err := r.ReadString('\n')
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		if first != strings.TrimRight(second, "\r\n") {
			return "", errors.New("passwords do not match")
		}
	}
	return first, nil
}

func hideInput() func() {
	fi, err := os.Stdin.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return func() {}
	}
	off := exec.Command("stty", "-echo")
	off.Stdin = os.Stdin
	if err := off.Run(); err != nil {
		return func() {}
	}
	return func() {
		on := exec.Command("stty", "echo")
		on.Stdin = os.Stdin
		_ = on.Run()
	}
}
