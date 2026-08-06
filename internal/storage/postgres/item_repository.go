package postgres

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemRepository struct {
	db *pgxpool.Pool
}

func NewItemRepository(db *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) Create(ctx context.Context, id, name, category string, price float64, stock int) (*models.Item, error) {
	const query = `
		INSERT INTO items (id,name, category, price, stock)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, category, price, stock, created_at, updated_at`
	
	var item models.Item
	err := r.db.QueryRow(ctx, query, id, name, category, price, stock).Scan(
		&item.ID, &item.Name, &item.Category, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
			return nil, ErrDuplicateKey
		}
		return nil, fmt.Errorf("postgres: insert item: %w", err)
	}
	return &item, nil
}

func (r *ItemRepository) GetByID(ctx context.Context, id string) (*models.Item, error) {
	const query = `
		SELECT id, name, category, price, stock, created_at, updated_at
		FROM items
		WHERE id = $1`
	
	var item models.Item
	err := r.db.QueryRow(ctx, query, id).Scan(
		&item.ID, &item.Name, &item.Category, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: get item by id: %w", err)
	}
	return &item, nil
}

func (r *ItemRepository) Update(ctx context.Context, id, name, category string, price float64, stock int) (*models.Item, error) {
	const query = `
		UPDATE items
		SET name = $2, category = $3, price = $4, stock = $5, updated_at = now()
		WHERE id = $1
		RETURNING id, name, category, price, stock, created_at, updated_at`
	
	var item models.Item
	err := r.db.QueryRow(ctx, query, id, name, category, price, stock).Scan(
		&item.ID, &item.Name, &item.Category, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: update item: %w", err)
	}
	return &item, nil
}

func (r *ItemRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM items WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres: delete item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (r *ItemRepository) List(ctx context.Context, category, sortBy string) ([]*models.Item, error) {
	query := `SELECT id, name, category, price, stock, created_at, updated_at FROM items`
	args := []any{}
	
	if category != "" {
		query += ` WHERE category ILIKE $1`
		args = append(args, category)
	}
	
	switch sortBy {
	case "price":
		query += ` ORDER BY price ASC, id ASC`
	case "-price":
		query += ` ORDER BY price DESC, id ASC`
	default:
		query += ` ORDER BY id ASC`
	}
	
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres: list items query: %w", err)
	}
	defer rows.Close()
	
	items := make([]*models.Item, 0)
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres: scan list item: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate items rows: %w", err)
	}
	return items, nil
}
func (r *ItemRepository) Patch(ctx context.Context, id string, name, category *string, price *float64, stock *int) (*models.Item, error) {
	const query = `
		UPDATE items
		SET
			name = COALESCE($2, name),
			category = COALESCE($3, category),
			price = COALESCE($4, price),
			stock = COALESCE($5, stock),
			updated_at = now()
		WHERE id = $1
		RETURNING
			id,
			name,
			category,
			price,
			stock,
			created_at,
			updated_at`
	
	var item models.Item
	
	err := r.db.QueryRow(
		ctx,
		query,
		id,
		name,
		category,
		price,
		stock,
	).Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&item.Price,
		&item.Stock,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	
	if err != nil {
		return nil, fmt.Errorf("postgres: patch item: %w", err)
	}
	
	return &item, nil
}
