// Package repository
package repository

import (
	"context"

	"github.com/nujabuz/go-delivery/internal/entity"
)

type Food interface {
	Store(ctx context.Context, food *entity.Food) error
	Update(ctx context.Context, food *entity.Food) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (entity.Food, error)
}
