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

	"github.com/mo-taki/kondate/backend/internal/httpapi"
	"github.com/mo-taki/kondate/backend/internal/store"
	"github.com/mo-taki/kondate/backend/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		slog.Error("サーバが異常終了", "err", err)
		os.Exit(1)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./kondate.db"
	}

	db, err := store.Open(dbPath)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("DBを閉じられない", "err", err)
		}
	}()
	if err := store.Migrate(context.Background(), db); err != nil {
		return err
	}
	slog.Info("DBを準備", "path", dbPath)

	srv := &http.Server{
		Addr: ":" + port,
		Handler: httpapi.NewRouter(httpapi.Deps{
			Ingredients: usecase.NewIngredients(db, time.Now),
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Docker の停止（SIGTERM）や Ctrl+C を受けたら、処理中のリクエストを待ってから終了する
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("サーバを起動", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	slog.Info("サーバを停止中")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
