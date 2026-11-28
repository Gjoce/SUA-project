package main

import (
	"github.com/gin-gonic/gin"

	"library/common/httpx"
	"library/loans/client"
	"library/loans/config"
	"library/loans/handler"
	"library/loans/model"
	api "library/loans/ogen"
	"library/loans/repository"
	"library/loans/service"
)

func main() {
	cfg := config.Load()
	db := httpx.OpenDatabase(cfg.DBPath, &model.Loan{})
	repo := repository.NewLoanRepository(db)
	dependency := client.NewLibraryClient(cfg.MembersURL, cfg.InventoryURL)
	app := handler.NewHandler(service.NewLoanService(repo, dependency))

	apiServer, err := api.NewServer(app, handler.NewSecurity(cfg.ServiceToken), api.WithDocs("/docs"))
	if err != nil {
		httpx.Fatal("create ogen server", err)
	}

	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.Any("/*path", gin.WrapH(apiServer))
	httpx.Run(cfg.Port, router)
}
