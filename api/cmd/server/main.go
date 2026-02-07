package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"log/slog"
	"net/http"
	"os/signal"
	"syscall"

	"com.tomerab1.mclawdog/internal/app"
	"com.tomerab1.mclawdog/internal/config"
	"com.tomerab1.mclawdog/internal/runner"
	"com.tomerab1.mclawdog/internal/server"
	"com.tomerab1.mclawdog/internal/service"
	"com.tomerab1.mclawdog/internal/storage"
	"golang.org/x/sync/errgroup"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Default()
	if err != nil {
		panic(fmt.Errorf("failed to load config: %s", err.Error()))
	}

	if err := cfg.EnsureDirs(); err != nil {
		panic(fmt.Errorf("failed to create directories: %s", err.Error()))
	}

	eg, ctx := errgroup.WithContext(context.Background())

	badgerStorage, err := storage.New(cfg.DataDir)
	if err != nil {
		panic(fmt.Errorf("failed to open badgerDb: %s", err.Error()))
	}

	execRunner := runner.NewExecRunner()
	ptyRunner := runner.NewPTYRunner()
	broker := service.NewLogBroker()

	sessionService := service.NewSessionService(
		badgerStorage,
		badgerStorage,
		execRunner,
		ptyRunner,
		logger,
		broker,
	)

	a := app.App{
		Logger:         logger,
		Store:          badgerStorage,
		SessionService: sessionService,
		UIDir:          cfg.UIDir,
	}

	srv := http.Server{
		Addr:    cfg.DaemonAddr(),
		Handler: server.NewRouter(&a),
	}

	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGABRT)

	defer func() {
		cancel()
	}()

	eg.Go(func() error {
		logger.Info("server is running...", "addr", srv.Addr)

		// Write PID file
		if err := os.WriteFile(cfg.PIDFile, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
			logger.Warn("failed to write PID file", "err", err)
		}

		err := srv.ListenAndServe()
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

		return nil
	})

	eg.Go(func() error {
		<-ctx.Done()
		logger.Info("shutting down the server")
		os.Remove(cfg.PIDFile)
		return srv.Shutdown(context.Background())
	})

	if err := eg.Wait(); err != nil {
		logger.Error("failed to shutdown server", "err", err.Error())
	}
}
