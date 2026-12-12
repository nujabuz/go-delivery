// Package app
package app

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/nujabuz/go-delivery/config"
	"github.com/nujabuz/go-delivery/internal/delivery/restapi"
	"github.com/nujabuz/go-delivery/pkg/httpserver"
	"github.com/nujabuz/go-delivery/pkg/logger"
	"github.com/nujabuz/go-delivery/pkg/postgresql"
)

func Run(cfg *config.Config) {
	log := logger.New(cfg.Logger.Level)
	log.Info("App - Run: Starting App")

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	pg, err := postgresql.New(log, postgresql.URL(cfg.PostgreSQL.URL))
	if err != nil {
		log.Fatal("app - Run - postgresql.New: %v", err)
		os.Exit(1)
	}

	httpServer := httpserver.New(log, httpserver.AppName(cfg.App.Name), httpserver.Host(cfg.HTTPServer.Host), httpserver.Port(cfg.HTTPServer.Port))
	restapi.NewRouter(log, httpServer.App)
	httpServer.Start()

	select {
	case signal := <-interrupt:
		log.Error("pp - Run - signal.Notify: %s", signal.String())
	case err = <-httpServer.Notify():
		log.Error("app - Run - httpServer.Notify: %v", err)
	case err = <-pg.Notify():
		log.Error("app - Run - pg.Notify: %v", err)
	}

	err = httpServer.Shutdown()
	if err != nil {
		log.Error("app - Run - httpServer.Shutdown: %v", err)
	}

	err = pg.Close()
	if err != nil {
		log.Error("app - Run - pg.Close: %v", err)
	}
}
