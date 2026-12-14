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

	"library/catalog/config"
	"library/catalog/handler"
	"library/catalog/log"
	"library/catalog/model"
	api "library/catalog/ogen"
	"library/catalog/repository"
	"library/catalog/service"
)

func main() {
	cfg := config.Load()
	log.Init("catalog", cfg.RabbitURL)
	db := initializeDatabase(cfg)
	server := startServer(cfg, db)
	run(server)
}

func initializeDatabase(cfg config.Config) *gorm.DB {
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		log.Fatal("create database directory", err)
	}

	dsn := cfg.DBPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		TranslateError: true,
		Logger:         logger.New(slog.NewLogLogger(log.Logger.Handler(), slog.LevelWarn), logger.Config{LogLevel: logger.Warn, IgnoreRecordNotFoundError: true}),
	})
	if err != nil {
		log.Fatal("open database", err)
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(
		&model.Genre{},
		&model.Book{},
	); err != nil {
		log.Fatal("migrate database", err)
	}

	return db
}

func startServer(cfg config.Config, db *gorm.DB) *http.Server {
	catalogRepo := repository.NewBookRepository(db)
	genreRepo := repository.NewGenreRepository(db)

	catalogService := service.NewCatalogService(catalogRepo, genreRepo)

	h := handler.NewHandler(catalogService, []byte(cfg.JWTSecret))

	apiServer, err := api.NewServer(h, h, api.WithDocs("/docs"))
	if err != nil {
		log.Fatal("create ogen server", err)
	}

	return &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           log.Middleware(apiServer),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

func run(server *http.Server) {
	go func() {
		log.Logger.Info("catalog listening", "addr", server.Addr)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("listen", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(ctx)
}
