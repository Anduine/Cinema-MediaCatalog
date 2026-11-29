package repository

import (
	"catalog-service/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func (r *postgresMediaRepo) GetAllGenres(ctx context.Context) ([]*domain.Genre, error) {
	query := `
		SELECT
			id, name, slug
		FROM media.genres
		ORDER BY id ASC
	`

	var genres []*domain.Genre

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrGenreNotFound
		}
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		g := &domain.Genre{}
		err := rows.Scan(&g.ID, &g.Name, &g.Slug)
		if err != nil {
			return nil, err
		}
		genres = append(genres, g)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return genres, nil
}

func (r *postgresMediaRepo) GetAllGenresDictionary(ctx context.Context) ([]*domain.GenreDict, error) {
	query := `
		SELECT 
			c.slug, c.id, 
			g.id, g.name, g.slug 
		FROM media.categories c
		JOIN media.category_genres cg ON c.id = cg.category_id
		JOIN media.genres g ON cg.genre_id = g.id
		ORDER BY c.slug ASC, g.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dictionary := []*domain.GenreDict{}

	for rows.Next() {
		var categorySlug string
		var categoryID int
		g := &domain.Genre{}

		err := rows.Scan(&categorySlug, &categoryID, &g.ID, &g.Name, &g.Slug)
		if err != nil {
			return nil, err
		}

		found := false
		for i := range dictionary {
			if dictionary[i].CategorySlug == categorySlug {
				dictionary[i].Genres = append(dictionary[i].Genres, g)
				found = true
				break
			}
		}
		if !found {
			dictionary = append(dictionary, &domain.GenreDict{
				CategorySlug: categorySlug,
				Genres:       []*domain.Genre{g},
			})
		}
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return dictionary, nil
}

func (r *postgresMediaRepo) GetGenreByID(ctx context.Context, id int) (*domain.Genre, error) {
	query := `
		SELECT
			g.id, g.name, g.slug,
			COALESCE(
				(SELECT string_agg(cg.category_id::text, ',') 
				  FROM media.category_genres cg 
				  WHERE cg.genre_id = g.id), 
			'') as category_ids_str
		FROM media.genres g
		WHERE g.id = $1
	`

	g := &domain.Genre{}
	var catIDsStr string

	err := r.db.QueryRowContext(ctx, query, id).Scan(&g.ID, &g.Name, &g.Slug, &catIDsStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrGenreNotFound
		}
		return nil, err
	}

	if catIDsStr != "" {
		strIDs := strings.SplitSeq(catIDsStr, ",")
		for strID := range strIDs {
			if num, err := strconv.Atoi(strID); err == nil {
				g.CategoriesIDs = append(g.CategoriesIDs, num)
			}
		}
	} else {
		g.CategoriesIDs = []int{}
	}

	return g, nil
}

func (r *postgresMediaRepo) GetGenresByCategory(ctx context.Context, categorySlug string) ([]*domain.Genre, error) {
	query := `
		SELECT 
		 g.id, g.name, g.slug 
		FROM media.genres g
		JOIN media.category_genres cg ON g.id = cg.genre_id
		JOIN media.categories c ON c.id = cg.category_id
		WHERE c.slug = $1
		ORDER BY g.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, categorySlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []*domain.Genre
	for rows.Next() {
		g := &domain.Genre{}
		err := rows.Scan(&g.ID, &g.Name, &g.Slug)
		if err != nil {
			return nil, err
		}
		genres = append(genres, g)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return genres, nil
}

func (r *postgresMediaRepo) CreateGenre(ctx context.Context, genre *domain.GenreInput) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var newGenreID int
	err = tx.QueryRowContext(ctx, `
		INSERT INTO media.genres (name, slug) 
		VALUES ($1, $2) RETURNING id
	`, genre.Name, genre.Slug).Scan(&newGenreID)
	if err != nil {
		return 0, err
	}

	if len(genre.CategoriesIDs) > 0 {
		insertQuery := "INSERT INTO media.category_genres (category_id, genre_id) VALUES "
		var args []any
		var placeholders []string

		argID := 1
		for _, catID := range genre.CategoriesIDs {
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d)", argID, argID+1))
			args = append(args, catID, newGenreID)
			argID += 2
		}

		insertQuery += strings.Join(placeholders, ", ")

		_, err = tx.ExecContext(ctx, insertQuery, args...)
		if err != nil {
			return 0, err
		}
	}

	if err = tx.Commit(); err != nil {
		return 0, err
	}

	return newGenreID, nil
}

func (r *postgresMediaRepo) UpdateGenre(ctx context.Context, genre *domain.GenreInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE media.genres
		SET name = $1, slug = $2
		WHERE id = $3
	`

	res, err := tx.ExecContext(ctx, query, genre.Name, genre.Slug, genre.ID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrGenreNotFound
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM media.category_genres WHERE genre_id = $1`, genre.ID)
	if err != nil {
		return err
	}

	if len(genre.CategoriesIDs) > 0 {
		insertQuery := "INSERT INTO media.category_genres (category_id, genre_id) VALUES "
		var args []any
		var placeholders []string

		argID := 1
		for _, catID := range genre.CategoriesIDs {
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d)", argID, argID+1))
			args = append(args, catID, genre.ID)
			argID += 2
		}

		insertQuery += strings.Join(placeholders, ", ")

		_, err = tx.ExecContext(ctx, insertQuery, args...)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *postgresMediaRepo) DeleteGenre(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM media.genres WHERE id = $1`, id)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrGenreNotFound
	}

	return nil
}
