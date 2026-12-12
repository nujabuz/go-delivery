// Package httpserver
package httpserver

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/nujabuz/go-delivery/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	log logger.Interface

	App *fiber.App

	name            string
	host            string
	port            string
	shutdownTimeout int

	ctx        context.Context
	errorGroup *errgroup.Group
	notify     chan error
}

const (
	defaultName            = "go-delivery-development"
	defaultHost            = "127.0.0.1"
	defaultPort            = "8888"
	defaultShutdownTimeout = 10 // seconds
)

func New(log logger.Interface, opts ...Option) *Server {
	group, ctx := errgroup.WithContext(context.Background())

	server := &Server{
		log: log,

		App: nil,

		name:            defaultName,
		host:            defaultHost,
		port:            defaultPort,
		shutdownTimeout: defaultShutdownTimeout,

		ctx:        ctx,
		errorGroup: group,
		notify:     make(chan error, 1),
	}

	for _, opt := range opts {
		opt(server)
	}

	app := fiber.New(fiber.Config{
		AppName:     server.name,
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
	})
	server.App = app

	return server
}

func (s *Server) Start() {
	s.errorGroup.Go(func() error {
		s.log.Info("httpserver - Start - Starting http server")
		err := s.App.Listen(net.JoinHostPort(s.host, s.port), fiber.ListenConfig{
			DisableStartupMessage: true,
		})
		if err != nil {
			s.notify <- err
			close(s.notify)
			return err
		}

		return nil
	})
}

func (s *Server) Shutdown() error {
	var shutdownErrors []error

	err := s.App.ShutdownWithTimeout(time.Duration(s.shutdownTimeout) * time.Second)
	if err != nil {
		shutdownErrors = append(shutdownErrors, err)
	}

	err = s.errorGroup.Wait()
	if err != nil {
		shutdownErrors = append(shutdownErrors, err)
	}

	return errors.Join(shutdownErrors...)
}

func (s *Server) Notify() <-chan error {
	return s.notify
}
