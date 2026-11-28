package main

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"library/common/httpx"
	"library/reviews/client"
	"library/reviews/config"
	"library/reviews/handler"
	"library/reviews/model"
	api "library/reviews/ogen"
	"library/reviews/repository"
	"library/reviews/service"
)

func main() {
	cfg := config.Load()
	db := httpx.OpenDatabase(cfg.DBPath, &model.Review{}, &model.Report{})
	repo := repository.NewReviewRepository(db)
	dependency := client.NewLoansClient(cfg.LoansURL, cfg.ServiceToken)
	app := handler.NewHandler(service.NewReviewService(repo, dependency))

	apiServer, err := api.NewServer(app, api.WithDocs("/docs"))
	if err != nil {
		httpx.Fatal("create ogen server", err)
	}

	router := fiber.New(fiber.Config{BodyLimit: 64 << 10})
	router.Use(logger.New(), recover.New())
	router.All("/*", adaptor.HTTPHandler(apiServer))
	httpx.Run(cfg.Port, adaptor.FiberApp(router))
}
