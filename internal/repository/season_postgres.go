package repository

import (
	"catalog-service/internal/domain"
	"context"
)

func (r *postgresMediaRepo) CreateSeason(ctx context.Context, input *domain.SeasonInput) (string, error) {
	query := `
		INSERT INTO seasons (id, media_id, season_number, title) 
		VALUES ($1, $2, $3, $4) RETURNING id
	`

	var newSeasonID string
	err := r.db.QueryRowContext(ctx, query, input.ID, input.MediaID, input.SeasonNumber, input.Title).Scan(&newSeasonID)

	if err != nil {
		return "", err
	}

	return newSeasonID, nil
}

func (r *postgresMediaRepo) UpdateSeason(ctx context.Context, input *domain.SeasonInput) error {
	query := `
		UPDATE seasons 
		SET media_id = $1, season_number = $2, title = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`

	res, err := r.db.ExecContext(ctx, query, input.MediaID, input.SeasonNumber, input.Title, input.ID)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrSeasonNotFound
	}

	return nil
}

func (r *postgresMediaRepo) DeleteSeason(ctx context.Context, id string) error {
	query := `DELETE FROM seasons WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrSeasonNotFound
	}

	return nil
}
