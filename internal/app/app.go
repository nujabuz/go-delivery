// Package app
package app

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/nujabuz/go-delivery/config"
	"github.com/nujabuz/go-delivery/pkg/httpserver"
	"github.com/nujabuz/go-delivery/pkg/logger"
)

func Run(cfg *config.Config) {
	log := logger.New(cfg.Logger.Level)
	log.Info("App - Run: Starting App")

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	httpServer := httpserver.New(log, httpserver.AppName(cfg.App.Name), httpserver.Host(cfg.HTTPServer.Host), httpserver.Port(cfg.HTTPServer.Port))
	httpServer.Start()

	var err error
	select {
	case signal := <-interrupt:
		log.Error("App - Run - signal.Notify: %s", signal.String())
	case err = <-httpServer.Notify():
		log.Error("App - Run - httpServer.Notify: %v", err)
	}

	err = httpServer.Shutdown()
	if err != nil {
		log.Error("App - Run - httpServer.Shutdown: %v", err)
	}
}
