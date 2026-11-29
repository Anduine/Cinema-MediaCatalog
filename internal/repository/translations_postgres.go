package repository

import (
	"catalog-service/internal/domain"
	"context"
)

func (r *postgresMediaRepo) GetAllTranslations(ctx context.Context) ([]*domain.Translation, error) {
	query := `
		SELECT id, name, language, type
	  FROM media.translations 
	  ORDER BY id ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	translations := []*domain.Translation{}
	for rows.Next() {
		var t = &domain.Translation{}
		if err := rows.Scan(&t.ID, &t.Name, &t.Language, &t.Type); err != nil {
			return nil, err
		}
		translations = append(translations, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return translations, nil
}

func (r *postgresMediaRepo) GetTranslationByID(ctx context.Context, id int) (*domain.Translation, error) {
	query := `
		SELECT id, name, language, type
		FROM media.translations
		WHERE id = $1
	`

	t := &domain.Translation{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(&t.ID, &t.Name, &t.Language, &t.Type)
	if err != nil {
		return nil, err
	}

	return t, nil
}

func (r *postgresMediaRepo) CreateTranslation(ctx context.Context, input *domain.TranslationInput) (int, error) {
	query := `
		INSERT INTO media.translations (name, language, type)
		VALUES ($1, $2, $3) 
		RETURNING id
	`

	var id int
	err := r.db.QueryRowContext(ctx, query, input.Name, input.Language, input.Type).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *postgresMediaRepo) UpdateTranslation(ctx context.Context, input *domain.TranslationInput) error {
	query := `
		UPDATE media.translations
		SET name = $1, language = $2, type = $3
		WHERE id = $4
	`

	res, err := r.db.ExecContext(ctx, query, input.Name, input.Language, input.Type, input.ID)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrTranslationNotFound
	}

	return nil
}

func (r *postgresMediaRepo) DeleteTranslation(ctx context.Context, id int) error {
	query := `DELETE FROM media.translations WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrTranslationNotFound
	}

	return nil
}
