package config_test

import (
	"testing"

	"github.com/nujabuz/go-delivery/config"
	"github.com/stretchr/testify/assert"
)

func TestNewConfig(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		cfg, err := config.New("../config.example.yaml")

		assert.NoError(t, err)

		// Check App
		assert.Equal(t, "go-delivery", cfg.App.Name)
		assert.Equal(t, "1.0", cfg.App.Version)

		// Check HTTPServer
		assert.Equal(t, "127.0.0.1", cfg.HTTPServer.Host)
		assert.Equal(t, "8888", cfg.HTTPServer.Port)

		// Check PostgreSQL
		assert.Equal(t, "postgresql://user:password@127.0.0.1:5432/dbname?sslmode=disable", cfg.PostgreSQL.URL)

		// Check Logger
		assert.Equal(t, "debug", cfg.Logger.Level)
	})
}
