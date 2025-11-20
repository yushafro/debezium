package main

import (
	"context"
	"debezium_client/internal/user"
	"debezium_client/pkg/logger"
	"debezium_client/pkg/postgres"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"go.uber.org/zap"
)

const (
	shutdownTimeout = 30 * time.Second
)

func main() {
	cfg := initEnv()
	ctx := context.Background()
	log := logger.New(cfg.app.Environment)

	db, err := postgres.New(ctx, cfg.pg)
	if err != nil {
		panic("main.db.New" + err.Error())
	}

	repo := user.NewPGRepository(db)
	service := user.NewService(repo)
	server := user.NewServer(cfg.app, service)

	wg := &sync.WaitGroup{}
	wg.Add(1)

	go func() {
		defer wg.Done()

		err = server.Start()
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error(ctx, "server error", zap.Error(err))
		}
	}()

	graceSh := make(chan os.Signal, 1)
	signal.Notify(graceSh, os.Interrupt, syscall.SIGTERM)
	<-graceSh

	shCtx, cancel := context.WithTimeout(ctx, shutdownTimeout)
	defer cancel()

	if err := server.Stop(shCtx); err != nil {
		log.Fatal(shCtx, "server shutdown error", zap.Error(err))
	}

	db.Close()
	log.Info(shCtx, "database connection pool closed")

	wg.Wait()
	log.Info(shCtx, "server shutdown gracefully")
}
