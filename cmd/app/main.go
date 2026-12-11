// Package main
package main

import (
	"log"

	"github.com/nujabuz/go-delivery/config"
	"github.com/nujabuz/go-delivery/internal/app"
)

func main() {
	cfg, err := config.New("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	app.Run(cfg)
}
