package repository

import (
	"catalog-service/internal/domain"
	"context"
	"database/sql"
	"errors"
)

func (r *postgresMediaRepo) GetCategories(ctx context.Context) ([]*domain.Category, error) {
	query := `
		SELECT
			id, name, slug
		FROM categories
	`

	var categories []*domain.Category

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("categories not found in DB")
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		c := &domain.Category{}
		err := rows.Scan(&c.ID, &c.Name, &c.Slug)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
