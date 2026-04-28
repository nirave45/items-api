package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/nischitha/items-api/internal/domain"
)

// ItemRepository defines the data access contract.
// The service layer depends on this interface, not the concrete type —
// this makes the repository easy to mock in tests.
type ItemRepository interface {
	GetAll(ctx context.Context) ([]domain.Item, error)
	GetByID(ctx context.Context, id string) (*domain.Item, error)
	Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error)
	Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error)
	Delete(ctx context.Context, id string) error
}

// postgresRepository is the PostgreSQL-backed implementation.
type postgresRepository struct {
	db *sqlx.DB
}

// NewPostgresRepository returns a new ItemRepository backed by PostgreSQL.
func NewPostgresRepository(db *sqlx.DB) ItemRepository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) GetAll(ctx context.Context) ([]domain.Item, error) {
	items := []domain.Item{}
	query := `SELECT id, name, description, quantity, price, created_at, updated_at
	          FROM items ORDER BY created_at DESC`
	if err := r.db.SelectContext(ctx, &items, query); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *postgresRepository) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	item := &domain.Item{}
	query := `SELECT id, name, description, quantity, price, created_at, updated_at
	          FROM items WHERE id = $1`
	if err := r.db.GetContext(ctx, item, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *postgresRepository) Create(ctx context.Context, req domain.CreateItemRequest) (*domain.Item, error) {
	item := &domain.Item{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Quantity:    req.Quantity,
		Price:       req.Price,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	query := `INSERT INTO items (id, name, description, quantity, price, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, query,
		item.ID, item.Name, item.Description,
		item.Quantity, item.Price, item.CreatedAt, item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *postgresRepository) Update(ctx context.Context, id string, req domain.UpdateItemRequest) (*domain.Item, error) {
	// Fetch existing first to apply partial update
	existing, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		existing.Name = req.Name
	}
	if req.Description != "" {
		existing.Description = req.Description
	}
	if req.Quantity != 0 {
		existing.Quantity = req.Quantity
	}
	if req.Price != 0 {
		existing.Price = req.Price
	}
	existing.UpdatedAt = time.Now().UTC()

	query := `UPDATE items SET name=$1, description=$2, quantity=$3, price=$4, updated_at=$5
	          WHERE id=$6`
	_, err = r.db.ExecContext(ctx, query,
		existing.Name, existing.Description,
		existing.Quantity, existing.Price,
		existing.UpdatedAt, id,
	)
	if err != nil {
		return nil, err
	}
	return existing, nil
}

func (r *postgresRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM items WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrNotFound
	}
	return nil
}
