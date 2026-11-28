package main

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"library/common/httpx"
	"library/reservations/client"
	"library/reservations/config"
	"library/reservations/handler"
	"library/reservations/model"
	api "library/reservations/ogen"
	"library/reservations/repository"
	"library/reservations/service"
)

func main() {
	cfg := config.Load()
	db := httpx.OpenDatabase(cfg.DBPath, &model.Reservation{})
	repo := repository.NewReservationRepository(db)
	dependency := client.NewLibraryClient(cfg.CatalogURL, cfg.InventoryURL)
	app := handler.NewHandler(service.NewReservationService(repo, dependency))

	apiServer, err := api.NewServer(app, api.WithDocs("/docs"))
	if err != nil {
		httpx.Fatal("create ogen server", err)
	}

	router := echo.New()
	router.Use(middleware.Logger(), middleware.Recover(), middleware.BodyLimit("64K"))
	router.Any("/*", echo.WrapHandler(apiServer))
	httpx.Run(cfg.Port, router)
}
