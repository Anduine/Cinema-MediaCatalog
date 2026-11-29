package repository

import (
	"catalog-service/internal/domain"
	"context"
	"time"
)

func (r *postgresMediaRepo) CreateEpisode(ctx context.Context, input *domain.EpisodeInput) (string, error) {
	query := `
		INSERT INTO media.episodes (id, episode_number, title, duration, thumbnail_url, season_id, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`

	var newEpisodeID string
	err := r.db.QueryRowContext(ctx, query,
		input.ID, input.EpisodeNumber, input.Title, input.Duration, input.ThumbnailURL, input.SeasonID,
		time.Now().UTC(), time.Now().UTC(),
	).Scan(&newEpisodeID)

	if err != nil {
		return "", err
	}

	return newEpisodeID, nil
}

func (r *postgresMediaRepo) UpdateEpisode(ctx context.Context, input *domain.EpisodeInput) error {
	query := `
		UPDATE media.episodes 
		SET episode_number = $1, title = $2, duration = $3, thumbnail_url = $4, season_id = $5, updated_at = $6
		WHERE id = $7
	`

	res, err := r.db.ExecContext(ctx, query,
		input.EpisodeNumber, input.Title, input.Duration, input.ThumbnailURL, input.SeasonID, time.Now().UTC(), input.ID)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrEpisodeNotFound
	}

	return nil
}

func (r *postgresMediaRepo) DeleteEpisode(ctx context.Context, id string) error {
	query := `DELETE FROM media.episodes WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrEpisodeNotFound
	}

	return nil
}
