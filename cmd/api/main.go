package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"effective-test/cmd/api/config"
	"effective-test/internal/app"
	subscriptionrepository "effective-test/internal/subscription/repository"
	subscriptionservice "effective-test/internal/subscription/service"
	"effective-test/pkg/logger"
	"effective-test/pkg/postgres"
)

type dependencies struct {
	config     *config.Config
	httpServer *http.Server
	dbClient   *postgres.DB
}

func main() {
	deps := dependencies{}

	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatal(err)
	}
	deps.config = cfg

	if err = logger.InitLogger(deps.config.LoggerConfig); err != nil {
		log.Fatal(err)
	}

	dbClient, err := postgres.New(&deps.config.DBConfig)
	if err != nil {
		log.Fatal(err)
	}
	deps.dbClient = dbClient
	defer func() {
		if closeErr := deps.dbClient.Close(); closeErr != nil {
			log.Printf("close db: %v", closeErr)
		}
	}()

	deps.httpServer = &http.Server{
		Addr:              deps.config.HTTPConfig.Address(),
		Handler:           nil,
		ReadHeaderTimeout: deps.config.HTTPConfig.ReadHeaderTimeout,
		ReadTimeout:       deps.config.HTTPConfig.ReadTimeout,
		WriteTimeout:      deps.config.HTTPConfig.WriteTimeout,
		IdleTimeout:       deps.config.HTTPConfig.IdleTimeout,
	}

	subscriptionRepository := subscriptionrepository.New(deps.dbClient)
	subscriptionService := subscriptionservice.New(subscriptionRepository)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(signalChan)

	go func() {
		<-signalChan
		cancel()
	}()

	apiApp := app.New()
	apiApp.WithHTTPServer(deps.httpServer)
	apiApp.WithSubscriptionService(subscriptionService)

	if err = apiApp.IsReady(); err != nil {
		logger.Fatal(ctx, err)
	}

	if err = apiApp.Run(ctx, *deps.config); err != nil {
		logger.Fatal(ctx, err)
	}
}
