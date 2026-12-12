// Package postgresql
package postgresql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/nujabuz/go-delivery/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type Server struct {
	log logger.Interface

	DB *sql.DB

	url             string
	maxIdleConns    int
	maxOpenConns    int
	maxLifetimeConn int
	maxIdleTimeConn int

	connAttempts int
	connTimeout  int

	ctx        context.Context
	errorGroup *errgroup.Group
	notify     chan error
}

const (
	defaultURL = "postgresql://root:@127.0.0.1:5432/postgresql?sslmode=disable"

	defaultMaxIdleConn     = 10
	defaultMaxOpenConn     = 10
	defaultMaxLifetimeConn = 120 // seconds
	defaultMaxIdleTimeConn = 60  // seconds

	defaultConnAttempts = 3
	defaultConnTimeout  = 3 // seconds
)

func New(log logger.Interface, opts ...Option) (*Server, error) {
	group, ctx := errgroup.WithContext(context.Background())

	s := &Server{
		log: log,

		DB: nil,

		url:             defaultURL,
		maxOpenConns:    defaultMaxOpenConn,
		maxIdleConns:    defaultMaxIdleConn,
		maxLifetimeConn: defaultMaxLifetimeConn,
		maxIdleTimeConn: defaultMaxIdleTimeConn,

		connAttempts: defaultConnAttempts,
		connTimeout:  defaultConnTimeout,

		ctx:        ctx,
		errorGroup: group,
		notify:     make(chan error, 1),
	}

	for _, opt := range opts {
		opt(s)
	}

	db, err := sql.Open("pgx", s.url)
	if err != nil {
		return nil, fmt.Errorf("postgresql - Start - sql.Open: %w", err)
	}

	db.SetMaxOpenConns(s.maxOpenConns)
	db.SetMaxIdleConns(s.maxIdleConns)
	db.SetConnMaxIdleTime(time.Duration(s.maxIdleTimeConn) * time.Second)
	db.SetConnMaxLifetime(time.Duration(s.maxLifetimeConn) * time.Second)

	s.errorGroup.Go(func() error {
		for s.connAttempts > 0 {
			s.log.Info("postgresql - Start - trying to connect: attempts left %d", s.connAttempts)

			err = db.PingContext(s.ctx)
			if err == nil {
				s.log.Info("postgresql - Start - Success to connect")

				s.DB = db

				return nil
			}

			time.Sleep(time.Duration(s.connTimeout) * time.Second)

			s.connAttempts--
		}

		_ = db.Close()

		s.notify <- err

		close(s.notify)

		return err
	})

	return s, nil
}

func (s *Server) Close() error {
	var closeErrors []error

	if s.DB != nil {
		if err := s.DB.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("postgresql - Close - s.DB.Close: %w", err))
		}
	}

	err := s.errorGroup.Wait()
	if err != nil {
		closeErrors = append(closeErrors, err)
	}

	return errors.Join(closeErrors...)
}

func (s *Server) Notify() <-chan error {
	return s.notify
}
