// Package food
package food

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/nujabuz/go-delivery/internal/entity"
	"github.com/nujabuz/go-delivery/internal/repository"
)

type repo struct {
	db *sql.DB
}

func New(db *sql.DB) repository.Food {
	return &repo{
		db: db,
	}
}

func (r *repo) Store(ctx context.Context, food *entity.Food) error {
	query := "INSERT INTO foods (name, description, created_at, updated_at) VALUES ($1, $2, $3, $4)"

	result, err := r.db.ExecContext(ctx, query, food.Name, food.Description, food.CreatedAt, food.UpdatedAt)
	if err != nil {
		return fmt.Errorf("FoodRepository - Store - r.db.ExecContext: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("FoodRepository - Store - result.RowsAffected: %w", err)
	}

	if affected != 1 {
		return fmt.Errorf("FoodRepository - Store - affected not equal 1: affected=%d", affected)
	}

	return nil
}

func (r *repo) Update(ctx context.Context, food *entity.Food) error {
	query := "UPDATE foods SET name = $2, description = $3, updated_at = $4 WHERE id = $1"

	result, err := r.db.ExecContext(ctx, query, food.ID, food.Name, food.Description, food.UpdatedAt)
	if err != nil {
		return fmt.Errorf("FoodRepository - Update - r.db.ExecContext: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("FoodRepository - Update - result.RowsAffected: %w", err)
	}

	if affected != 1 {
		return fmt.Errorf("FoodRepository - Update - affected not equal 1: affected=%d", affected)
	}

	return nil
}

func (r *repo) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM foods WHERE id = $1"

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("FoodRepository - Delete - r.db.ExecContext: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("FoodRepository - Delete - result.RowsAffected: %w", err)
	}

	if affected != 1 {
		return fmt.Errorf("FoodRepository - Delete - affected not equal 1: affected=%d", affected)
	}

	return nil
}

func (r *repo) GetByID(ctx context.Context, id int64) (entity.Food, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM foods WHERE id = $1"

	var food entity.Food
	row := r.db.QueryRow(query, id)
	if err := row.Scan(&food.ID, &food.Name, &food.Description, &food.CreatedAt, &food.UpdatedAt); err != nil {
		return entity.Food{}, fmt.Errorf("FoodRepository - GetByID - row.Scan: %w", err)
	}

	return food, nil
}
