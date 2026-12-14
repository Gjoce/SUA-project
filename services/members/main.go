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

	"library/members/config"
	"library/members/handler"
	"library/members/log"
	"library/members/model"
	api "library/members/ogen"
	"library/members/repository"
	"library/members/service"
)

func main() {
	cfg := config.Load()
	log.Init("members", cfg.RabbitURL)
	db := initializeDatabase(cfg)
	server := initializeHTTPServer(cfg, db)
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

	if err := db.AutoMigrate(&model.Member{}); err != nil {
		log.Fatal("migrate database", err)
	}

	return db
}

func initializeHTTPServer(cfg config.Config, db *gorm.DB) *http.Server {
	memberService := service.NewMemberService(repository.NewMemberRepository(db), []byte(cfg.JWTSecret))
	seedLibrarian(cfg, memberService)

	h := handler.NewHandler(memberService, []byte(cfg.JWTSecret))

	apiServer, err := api.NewServer(h, h, api.WithDocs("/docs"))
	if err != nil {
		log.Fatal("create ogen server", err)
	}

	return &http.Server{Addr: ":" + cfg.Port, Handler: log.Middleware(apiServer), ReadHeaderTimeout: 5 * time.Second}
}

func seedLibrarian(cfg config.Config, memberService *service.MemberService) {
	created, err := memberService.EnsureLibrarian(cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		log.Fatal("seed librarian", err)
	}
	if created {
		log.Logger.Info("created bootstrap librarian", "email", cfg.AdminEmail)
	}
}

func run(server *http.Server) {
	go func() {
		log.Logger.Info("members listening", "addr", server.Addr)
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
