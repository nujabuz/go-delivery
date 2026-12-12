// Package food
package food

import (
	"context"
	"fmt"
	"time"

	"github.com/nujabuz/go-delivery/internal/entity"
	"github.com/nujabuz/go-delivery/internal/repository"
	"github.com/nujabuz/go-delivery/internal/usecase"
)

type useCase struct {
	repo repository.Food
}

func New(repo repository.Food) usecase.Food {
	return &useCase{
		repo: repo,
	}
}

func (uc *useCase) Create(ctx context.Context, name string, description string) error {
	food := entity.Food{
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err := uc.repo.Store(ctx, &food)
	if err != nil {
		return fmt.Errorf("FoodUseCase - Create - uc.repo.Store: %w", err)
	}

	return nil
}

func (uc *useCase) Update(ctx context.Context, id int64, name *string, description *string) error {
	food, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("FoodUseCase - Update - uc.repo.GetByID: %w", err)
	}

	if name != nil && food.Name != *name {
		food.Name = *name
	}

	if description != nil && food.Description != *description {
		food.Description = *description
	}

	food.UpdatedAt = time.Now()

	err = uc.repo.Update(ctx, &food)
	if err != nil {
		return fmt.Errorf("FoodUseCase - Update - uc.repo.Update: %w", err)
	}

	return nil
}

func (uc *useCase) Delete(ctx context.Context, id int64) error {
	err := uc.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("FoodUseCase - Delete - uc.repo.Delete: %w", err)
	}

	return nil
}

func (uc *useCase) Get(ctx context.Context, id int64) (entity.Food, error) {
	food, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return entity.Food{}, fmt.Errorf("FoodUseCase - Get - uc.repo.GetByID: %w", err)
	}

	return food, nil
}
