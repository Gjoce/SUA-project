package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"library/reservations/client"
	"library/reservations/config"
	"library/reservations/handler"
	"library/reservations/log"
	"library/reservations/model"
	api "library/reservations/ogen"
	"library/reservations/repository"
	"library/reservations/service"
)

func main() {
	cfg := config.Load()
	db := initializeDatabase(cfg)
	server := initializeHTTPServer(cfg, db)
	run(server)
}

func initializeDatabase(cfg config.Config) *gorm.DB {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatal("create database directory", err)
	}

	dsn := cfg.DBPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger:         logger.New(slog.NewLogLogger(log.Logger.Handler(), slog.LevelWarn), logger.Config{LogLevel: logger.Warn, IgnoreRecordNotFoundError: true}),
	})
	if err != nil {
		log.Fatal("open database", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal("initialize database", err)
	}
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(&model.Reservation{}); err != nil {
		log.Fatal("migrate database", err)
	}

	return db
}

func initializeHTTPServer(cfg config.Config, db *gorm.DB) *http.Server {
	app := service.NewReservationService(
		repository.NewReservationRepository(db),
		client.NewLibraryClient(cfg.CatalogURL, cfg.InventoryURL),
	)

	apiServer, err := api.NewServer(handler.NewHandler(app), api.WithDocs("/docs"), api.WithMiddleware(log.Middleware))
	if err != nil {
		log.Fatal("create ogen server", err)
	}

	return &http.Server{Addr: ":" + cfg.Port, Handler: apiServer, ReadHeaderTimeout: 5 * time.Second}
}

func run(server *http.Server) {
	go func() {
		log.Logger.Info("reservations listening", "addr", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listen", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Logger.Error("shutdown", "error", err)
	}
}
