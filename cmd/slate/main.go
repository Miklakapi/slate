package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Miklakapi/lokislog"
	"github.com/Miklakapi/slate/internal/cli"
	"github.com/Miklakapi/slate/internal/config"
	"github.com/Miklakapi/slate/internal/store"
	"github.com/Miklakapi/slate/internal/version"
	"github.com/Miklakapi/slate/internal/web"
	"github.com/Miklakapi/weblogin"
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

	os.Exit(start(flags))
}

// start does what the flags ask for and returns the exit code.
func start(flags cli.CLI) int {
	closeLogging := setupLogging(flags.ConfigPath)
	defer closeLogging()

	cfg, err := config.Load(flags.ConfigPath)
	if err != nil {
		slog.Error("startup failed", "error", err)
		return exitError
	}

	if flags.ResetPassword || flags.DisableTOTP {
		if err := recoverAdmin(cfg, flags); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitError
		}
		return 0
	}

	if err := run(cfg); err != nil {
		slog.Error("run failed", "error", err)
		return exitError
	}

	return 0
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

// recoverAdmin takes away what keeps the admin from logging in, as the flags ask.
func recoverAdmin(cfg config.Config, flags cli.CLI) error {
	db, err := store.Open(cfg.Database)
	if err != nil {
		return err
	}
	defer db.Close()

	if flags.ResetPassword {
		if err := db.ResetAdmin(); err != nil {
			return err
		}
		fmt.Println("The admin has no password now. Open Slate to set a new one.")
	}

	if flags.DisableTOTP {
		if err := disableAdminTOTP(db); err != nil {
			return err
		}
		fmt.Println("The admin logs in without a code now.")
	}

	return nil
}

func disableAdminTOTP(db store.Store) error {
	logins, err := weblogin.NewSQLite(db.DB())
	if err != nil {
		return err
	}

	return logins.DeleteTOTP(context.Background(), strconv.Itoa(store.AdminID))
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

// The returned function sends the logs that still wait for Loki.
func setupLogging(configPath string) (closeLogging func()) {
	handlers := []slog.Handler{slog.NewTextHandler(os.Stderr, nil)}
	closeLogging = func() {}

	var lokiErr error
	if log := config.Log(configPath); log.Loki != nil {
		var level slog.Level
		_ = level.UnmarshalText([]byte(log.Level)) // Log returns only known levels.

		loki, err := lokislog.New(*log.Loki, "slate", level)
		if err == nil {
			handlers = append(handlers, loki)
			closeLogging = loki.Close
		}
		lokiErr = err
	}

	slog.SetDefault(slog.New(slog.NewMultiHandler(handlers...)))

	if lokiErr != nil {
		slog.Error("logs are not sent to Loki", "error", lokiErr)
	}

	return closeLogging
}

func printErrorAndExit(err error, code int) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
