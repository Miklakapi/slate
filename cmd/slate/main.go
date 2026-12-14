package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Miklakapi/slate/internal/cli"
	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/logsink"
	"github.com/Miklakapi/slate/internal/store"
	"github.com/Miklakapi/slate/internal/version"
	"github.com/Miklakapi/slate/internal/web"
)

const (
	exitError = 1
	exitUsage = 2
)

func main() {
	flags, err := cli.ParseFlags()
	if err != nil {
		printErrorAndExit(err, exitUsage)
	}

	if flags.Version {
		fmt.Println(version.VersionString())
		return
	}

	setupLogging(flags.ConfigPath)

	cfg, err := config.Load(flags.ConfigPath)
	if err != nil {
		slog.Error("startup failed", "error", err)
		os.Exit(exitError)
	}

	if flags.ResetPassword {
		if err := resetPassword(cfg); err != nil {
			printErrorAndExit(err, exitError)
		}
		fmt.Println("The admin has no password now. Open Slate to set a new one.")
		return
	}

	if err := run(cfg); err != nil {
		slog.Error("run failed", "error", err)
		os.Exit(exitError)
	}
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	handler, err := web.New(cfg, db)
	if err != nil {
		return err
	}

	slog.Info("started", "version", version.VersionString(), "listen", cfg.Listen)

	return serve(ctx, cfg.Listen, handler)
}

func resetPassword(cfg config.Config) error {
	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	return db.ResetAdmin()
}

// serve answers until the context ends, and lets the requests in progress finish.
func serve(ctx context.Context, address string, handler http.Handler) error {
	// Requests are tiny, a slow one is not allowed to hold a connection.
	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		// The requests end with the program, so an open event stream does not hold up the stop.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return server.Shutdown(deadline)
}

func setupLogging(configPath string) {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stderr, nil)}

	var lokiErr error
	if log := config.Log(configPath); log.Loki != nil {
		host, _ := os.Hostname()

		loki, err := logsink.NewLoki(*log.Loki, log.Level, host)
		if err == nil {
			handlers = append(handlers, loki)
		}
		lokiErr = err
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)))

	if lokiErr != nil {
		slog.Error("logs are not sent to Loki", "error", lokiErr)
	}
}

func printErrorAndExit(err error, code int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
