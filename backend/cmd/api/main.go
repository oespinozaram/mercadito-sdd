package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mercadito-biker/backend/internal/app"
	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/db"
	"github.com/mercadito-biker/backend/internal/platform/mail"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/platform/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("error fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	gdb, err := db.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	if err := db.Migrate(gdb); err != nil {
		return err
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "seed-admin":
			return seedAdmin(gdb, cfg)
		case "seed-demo":
			return seedDemo(gdb, cfg, os.Args[2:])
		default:
			return errors.New("subcomando desconocido: " + os.Args[1])
		}
	}

	ca, err := cache.New(cfg.RedisURL)
	if err != nil {
		return err
	}
	store, err := storage.New(cfg.UploadsDir)
	if err != nil {
		return err
	}
	if cfg.GmailAddress != "" {
		slog.Info("correo", "modo", "gmail", "cuenta", cfg.GmailAddress) // FR-022; nunca la contraseña
	} else {
		slog.Info("correo", "modo", "registro")
	}
	mailer := &mail.Background{
		Next:    &mail.Mailer{Address: cfg.GmailAddress, AppPassword: cfg.GmailAppPassword, FromName: cfg.MailFromName, Env: cfg.Env},
		Timeout: 30 * time.Second,
	}
	router := app.New(app.Deps{
		Config: cfg, DB: gdb, Cache: ca, Clock: clock.Real{}, Store: store, Hub: realtime.NewHub(),
		Mailer: mailer,
	})

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		slog.Info("servidor iniciado", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("servidor", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}
