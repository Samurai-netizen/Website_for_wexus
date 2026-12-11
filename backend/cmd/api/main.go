// Команда api — HTTP-сервер веб-платформы WEXUS.
// При запуске применяет миграции, создаёт администратора из переменных окружения
// и начинает обслуживать /api/*.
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

	"wexus/backend/internal/config"
	"wexus/backend/internal/httpapi"
	"wexus/backend/internal/notify"
	"wexus/backend/internal/service"
	"wexus/backend/internal/storage"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("остановка с ошибкой", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := connectWithRetry(ctx, log, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := store.Migrate(ctx); err != nil {
		return err
	}
	log.Info("миграции применены")

	if cfg.AdminEmail != "" && cfg.AdminPassword != "" {
		hash, err := service.HashPassword(cfg.AdminPassword)
		if err != nil {
			return err
		}
		created, err := store.EnsureAdmin(ctx, cfg.AdminEmail, hash)
		if err != nil {
			return err
		}
		if created {
			log.Info("создан администратор", "email", cfg.AdminEmail)
		}
	}

	var notifier notify.Notifier = notify.Log{L: log}
	if cfg.TelegramToken != "" && cfg.TelegramChatID != "" {
		notifier = notify.Telegram{Token: cfg.TelegramToken, ChatID: cfg.TelegramChatID, APIBase: cfg.TelegramAPIBase}
		log.Info("уведомления в Telegram включены")
	}

	api := httpapi.New(httpapi.Deps{
		Config: cfg, Log: log, Store: store,
		Requests: &service.Requests{
			Store: store, Notifier: notifier, Log: log, IPHashSalt: cfg.IPHashSalt,
			DedupWindow: cfg.DedupWindow, Now: time.Now,
		},
		Auth: &service.Auth{Store: store, SessionTTL: cfg.SessionTTL, Now: time.Now},
	})

	// Фоновая очистка: истёкшие сессии и неактивные записи ограничителя частоты.
	go func() {
		t := time.NewTicker(10 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if n, err := store.DeleteExpiredSessions(ctx); err == nil && n > 0 {
					log.Info("удалены истёкшие сессии", "count", n)
				}
				for _, l := range api.Limiters() {
					l.Cleanup()
				}
			}
		}
	}()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("API запущен", "addr", cfg.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Info("получен сигнал остановки")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// connectWithRetry ждёт готовности PostgreSQL при старте контейнеров.
func connectWithRetry(ctx context.Context, log *slog.Logger, url string) (*storage.Store, error) {
	var lastErr error
	for i := 0; i < 30; i++ {
		store, err := storage.Open(ctx, url)
		if err == nil {
			return store, nil
		}
		lastErr = err
		log.Warn("БД недоступна, повтор через 2 с", "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, lastErr
}
