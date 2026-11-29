package repository

import (
	"catalog-service/internal/domain"
	"context"
	"fmt"
)

func (r *postgresMediaRepo) GetStreamByID(ctx context.Context, id string) (*domain.Stream, error) {
	query := `
	SELECT id, episode_id, translation_id, master_playlist_url, status
	FROM media.video_streams
	WHERE id = $1`

	row := r.db.QueryRowContext(ctx, query, id)
	if row.Err() != nil {
		return nil, row.Err()
	}

	stream := &domain.Stream{}
	row.Scan(&stream.ID, &stream.EpisodeID, &stream.TranslationID, &stream.MasterPlaylistURL, &stream.Status)

	return stream, nil
}

func (r *postgresMediaRepo) CreateStream(ctx context.Context, input *domain.Stream) (string, error) {
	var streamID string
	query := `
		INSERT INTO media.video_streams (id, episode_id, translation_id, master_playlist_url, status) 
		VALUES ($1, $2, $3, '', $4)
		ON CONFLICT (episode_id, translation_id) 
		DO UPDATE SET status = EXCLUDED.status, master_playlist_url = '' 
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, query, input.ID, input.EpisodeID, input.TranslationID, input.Status).Scan(&streamID)
	if err != nil {
		return "", err
	}

	return streamID, nil
}

func (r *postgresMediaRepo) UpdateStreamStatus(ctx context.Context, streamID string, status string, playlistURL string) error {
	query := `
		UPDATE media.video_streams 
		SET status = $1, master_playlist_url = $2 
		WHERE id = $3
	`

	res, err := r.db.ExecContext(ctx, query, status, playlistURL, streamID)
	if err != nil {
		return fmt.Errorf("помилка оновлення статусу потоку: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrStreamNotFound
	}

	return nil
}

func (r *postgresMediaRepo) UpdateStream(ctx context.Context, input *domain.Stream) error {
	query := `
		UPDATE media.video_streams 
		SET episode_id = $1, translation_id = $2,  master_playlist_url = $3, status = $4
		WHERE id = $5
	`

	res, err := r.db.ExecContext(ctx, query, input.EpisodeID, input.TranslationID, input.MasterPlaylistURL, input.Status, input.ID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrStreamNotFound
	}

	return nil
}

func (r *postgresMediaRepo) DeleteStream(ctx context.Context, streamID string) error {
	query := `
		DELETE FROM media.video_streams
		WHERE id = $1
		`

	res, err := r.db.ExecContext(ctx, query, streamID)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrStreamNotFound
	}

	return nil
}
