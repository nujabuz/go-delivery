package usecase

import (
	"context"

	"github.com/nujabuz/go-delivery/internal/entity"
)

type Food interface {
	Create(ctx context.Context, name string, description string) error
	Update(ctx context.Context, id int64, name *string, description *string) error
	Delete(ctx context.Context, id int64) error
	Get(ctx context.Context, id int64) (entity.Food, error)
}
