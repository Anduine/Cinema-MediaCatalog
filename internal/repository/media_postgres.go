package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"catalog-service/internal/domain"
)

type postgresMediaRepo struct {
	db *sql.DB
}

func NewPostgresMediaRepo(db *sql.DB) domain.IMediaRepository {
	return &postgresMediaRepo{db: db}
}

func (r *postgresMediaRepo) GetMediaBySlug(ctx context.Context, slug string) (*domain.MediaDetail, error) {
	query := `
		SELECT 
			m.id, m.title, m.slug, 
			m.release_year, m.rating, m.countries,
			m.age_restriction, m.status, m.poster_url, 
			m.created_at, m.updated_at, m.description,
			m.category_id, c.name, c.slug,
			COALESCE
			(
				json_agg
				(
					json_build_object('id', g.id, 'name', g.name, 'slug', g.slug)
				) FILTER (WHERE g.id IS NOT NULL), '[]'
			) AS genres
		FROM media.media m
		JOIN media.categories c ON m.category_id = c.id
		LEFT JOIN media.media_genres mg ON m.id = mg.media_id
		LEFT JOIN media.genres g ON mg.genre_id = g.id
		WHERE m.slug = $1
		GROUP BY m.id, c.id
	`

	m := &domain.MediaDetail{}
	var genresJSON []byte

	err := r.db.QueryRowContext(ctx, query, slug).Scan(
		&m.ID, &m.Title, &m.Slug,
		&m.ReleaseYear, &m.Rating, &m.Countries,
		&m.AgeRestriction, &m.Status, &m.PosterURL,
		&m.CreatedAt, &m.UpdatedAt, &m.Description,
		&m.Category.ID, &m.Category.Name, &m.Category.Slug,
		&genresJSON,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrMediaNotFound
		}
		// slog.Debug("Запит у БД:", "query", query)
		return nil, err
	}

	if err := json.Unmarshal(genresJSON, &m.Genres); err != nil {
		return nil, err
	}

	return m, nil
}

func (r *postgresMediaRepo) GetMediaByID(ctx context.Context, id string) (*domain.MediaDetail, error) {
	query := `
		SELECT 
			m.id, m.title, m.slug, 
			m.release_year, m.rating, m.countries,
			m.age_restriction, m.status, m.poster_url, 
			m.created_at, m.updated_at, m.description,
			m.category_id, c.name, c.slug,
			COALESCE
			(
				json_agg
				(
					json_build_object('id', g.id, 'name', g.name, 'slug', g.slug)
				) FILTER (WHERE g.id IS NOT NULL), '[]'
			) AS genres
		FROM media.media m
		JOIN media.categories c ON m.category_id = c.id
		LEFT JOIN media.media_genres mg ON m.id = mg.media_id
		LEFT JOIN media.genres g ON mg.genre_id = g.id
		WHERE m.id = $1
		GROUP BY m.id, c.id
	`

	m := &domain.MediaDetail{}
	var genresJSON []byte

	row := r.db.QueryRowContext(ctx, query, id)

	err := row.Scan(
		&m.ID, &m.Title, &m.Slug,
		&m.ReleaseYear, &m.Rating, &m.Countries,
		&m.AgeRestriction, &m.Status, &m.PosterURL,
		&m.CreatedAt, &m.UpdatedAt, &m.Description,
		&m.Category.ID, &m.Category.Name, &m.Category.Slug,
		&genresJSON,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrMediaNotFound
		}
		// slog.Debug("Запит у БД:", "query", query)
		return nil, err
	}

	if err := json.Unmarshal(genresJSON, &m.Genres); err != nil {
		return nil, err
	}

	return m, nil
}

func (r *postgresMediaRepo) GetMediaCount(ctx context.Context, filter domain.MediaFilter) (int, error) {
	whereString, args := r.buildWhere(filter)

	countQuery := fmt.Sprintf(`
		SELECT COUNT(m.id) 
		FROM media.media m
		JOIN media.categories c ON m.category_id = c.id
		%s
	`, whereString)

	// slog.Debug("Запит у БД:", "countQuery", countQuery)

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (r *postgresMediaRepo) GetMediaList(ctx context.Context, filter domain.MediaFilter) ([]*domain.MediaItem, error) {
	whereString, args := r.buildWhere(filter)
	orderClause := r.buildOrderBy(filter)

	offset := (filter.Page - 1) * filter.Limit
	limitOffsetClause := fmt.Sprintf("LIMIT %d OFFSET %d", filter.Limit, offset)

	query := fmt.Sprintf(`
		SELECT 
 	    m.id, m.title, m.slug, m.release_year,
			m.rating, m.status, m.poster_url, 
			c.name,
			(
				SELECT COALESCE(string_agg(g.name, ','), '')
				FROM media.media_genres mg
				JOIN media.genres g ON mg.genre_id = g.id
				WHERE mg.media_id = m.id
			) AS genres_str
		FROM media.media m
		JOIN media.categories c ON m.category_id = c.id
		%s
		%s
		%s
	`, whereString, orderClause, limitOffsetClause)

	// slog.Debug("Запит у БД:", "query", query)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// slog.Debug("rows Запиту:", "rows", rows)

	var mediaList []*domain.MediaItem
	for rows.Next() {
		m := &domain.MediaItem{}
		var genresStr string

		err := rows.Scan(
			&m.ID, &m.Title, &m.Slug, &m.ReleaseYear,
			&m.Rating, &m.Status, &m.PosterURL,
			&m.CategoryName,
			&genresStr,
		)
		if err != nil {
			return nil, err
		}

		if genresStr != "" {
			m.GenresNames = strings.Split(genresStr, ",")
		} else {
			m.GenresNames = []string{}
		}

		mediaList = append(mediaList, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mediaList, nil
}

func (r *postgresMediaRepo) buildWhere(filter domain.MediaFilter) (string, []any) {
	var conditions []string
	var args []any
	argID := 0

	if filter.Status != "" && filter.Status != domain.MediaStatusAll {
		argID++
		conditions = append(conditions, fmt.Sprintf("m.status = $%d", argID))
		args = append(args, filter.Status)
	}

	if filter.CategorySlug != "" {
		argID++
		conditions = append(conditions, fmt.Sprintf("c.slug = $%d", argID))
		args = append(args, filter.CategorySlug)
	}

	if filter.GenresSlug != "" {
		argID++
		conditions = append(conditions, fmt.Sprintf(`
			EXISTS (
				SELECT 1 FROM media.media_genres mg
				JOIN media.genres g ON mg.genre_id = g.id
				WHERE mg.media_id = m.id AND g.slug = ANY(string_to_array($%d, ','))
			)
		`, argID))
		args = append(args, filter.GenresSlug)
	}

	// пошук по назві ILIKE
	if filter.SearchQuery != "" {
		argID++
		conditions = append(conditions, fmt.Sprintf("m.title ILIKE $%d", argID))
		args = append(args, "%"+filter.SearchQuery+"%")
	}

	var whereString string
	if argID > 0 {
		whereString = "WHERE " + strings.Join(conditions, " AND ")
	} else {
		whereString = ""
	}

	return whereString, args
}

func (r *postgresMediaRepo) buildOrderBy(filter domain.MediaFilter) string {
	switch filter.Sort {
	case "oldest":
		return "ORDER BY m.release_year ASC"
	case "title":
		return "ORDER BY m.title ASC"
	case "rating":
		return "ORDER BY m.rating DESC"
	case "newest":
		fallthrough
	default:
		return "ORDER BY m.release_year DESC"
	}
}

func (r *postgresMediaRepo) GetMediaTree(ctx context.Context, mediaID string) (*domain.MediaTree, error) {
	query := `
		SELECT 
			m.id, c.name,
			s.id, s.season_number, s.title,
			e.id, e.episode_number, e.title, e.duration, e.thumbnail_url,
			vs.id, vs.status, vs.master_playlist_url,
			t.id, t.name, t.language, t.type
		FROM media.media m
		JOIN media.categories c ON c.id = m.category_id
		LEFT JOIN media.seasons s ON s.media_id = m.id
		LEFT JOIN media.episodes e ON e.season_id = s.id
		LEFT JOIN media.video_streams vs ON vs.episode_id = e.id
		LEFT JOIN media.translations t ON vs.translation_id = t.id
		WHERE m.id = $1
		ORDER BY s.season_number ASC, e.episode_number ASC, t.name ASC
	`

	rows, err := r.db.QueryContext(ctx, query, mediaID)
	if err != nil {
		return nil, fmt.Errorf("помилка виконання запиту: %w", err)
	}
	defer rows.Close()

	tree := &domain.MediaTree{
		MediaID: mediaID,
		Seasons: []domain.Season{},
	}

	seenTranslations := make(map[int]domain.Translation)

	var currentSeason *domain.Season
	var currentEpisode *domain.Episode

	for rows.Next() {
		var mID, category string
		var sID, sTitle sql.NullString
		var sNum, eNum sql.NullInt32
		var eID, eTitle, eThumbnail sql.NullString
		var eDuration sql.NullInt32
		var vsID, vsStatus, vsURL sql.NullString
		var tID sql.NullInt32
		var tName, tLang, tType sql.NullString

		err := rows.Scan(
			&mID, &category,
			&sID, &sNum, &sTitle,
			&eID, &eNum, &eTitle, &eDuration, &eThumbnail,
			&vsID, &vsStatus, &vsURL,
			&tID, &tName, &tLang, &tType,
		)
		if err != nil {
			return nil, fmt.Errorf("помилка сканування рядка: %w", err)
		}

		if !sID.Valid {
			continue
		}

		if currentSeason == nil || currentSeason.ID != sID.String {
			newSeason := domain.Season{
				ID:           sID.String,
				SeasonNumber: int(sNum.Int32),
				Title:        sTitle.String,
				Episodes:     []*domain.Episode{},
			}
			tree.Seasons = append(tree.Seasons, newSeason)
			currentSeason = &tree.Seasons[len(tree.Seasons)-1]
			currentEpisode = nil
		}

		if !eID.Valid {
			continue
		}

		if currentEpisode == nil || currentEpisode.ID != eID.String {
			newEpisode := &domain.Episode{
				ID:            eID.String,
				EpisodeNumber: int(eNum.Int32),
				Title:         eTitle.String,
				Duration:      int(eDuration.Int32),
				ThumbnailURL:  eThumbnail.String,
				Streams:       []*domain.Stream{},
			}
			currentSeason.Episodes = append(currentSeason.Episodes, newEpisode)
			currentEpisode = newEpisode
		}

		if !vsID.Valid {
			continue
		}

		stream := domain.Stream{
			ID:                vsID.String,
			TranslationID:     int(tID.Int32),
			TranslationName:   tName.String,
			Status:            vsStatus.String,
			MasterPlaylistURL: vsURL.String,
		}
		currentEpisode.Streams = append(currentEpisode.Streams, &stream)

		if _, exists := seenTranslations[int(tID.Int32)]; !exists {
			seenTranslations[int(tID.Int32)] = domain.Translation{
				ID:       int(tID.Int32),
				Name:     tName.String,
				Language: tLang.String,
				Type:     tType.String,
			}
		}
	}

	if err = rows.Err(); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrMediaNotFound
		}
		return nil, err
	}

	for _, t := range seenTranslations {
		tree.AvailableTranslations = append(tree.AvailableTranslations, t)
	}

	return tree, nil
}

func (r *postgresMediaRepo) CreateMedia(ctx context.Context, input *domain.MediaInput) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var newMediaID string

	query := `
		INSERT INTO media.media (
			id, title, slug, category_id, release_year, rating, countries, age_restriction, status, poster_url, description, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id
	`

	err = tx.QueryRowContext(ctx, query, input.ID, input.Title, input.Slug, input.CategoryID,
		input.ReleaseYear, input.Rating, input.Countries, input.AgeRestriction, input.Status, input.PosterURL,
		input.Description, time.Now().UTC(), time.Now().UTC()).Scan(&newMediaID)

	if err != nil {
		return "", fmt.Errorf("failed to insert media: %w", err)
	}

	if len(input.GenreIDs) > 0 {
		insertGenresQuery := "INSERT INTO media_genres (media_id, genre_id) VALUES "
		var args []any
		var placeholders []string

		argID := 1
		for _, genreID := range input.GenreIDs {
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d)", argID, argID+1))
			args = append(args, newMediaID, genreID)
			argID += 2
		}

		insertGenresQuery += strings.Join(placeholders, ", ")

		_, err = tx.ExecContext(ctx, insertGenresQuery, args...)
		if err != nil {
			return "", fmt.Errorf("failed to insert media_genres: %w", err)
		}
	}

	if err = tx.Commit(); err != nil {
		return "", err
	}

	return newMediaID, nil
}

func (r *postgresMediaRepo) UpdateMedia(ctx context.Context, input *domain.MediaInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE media.media 
		SET title = $1, slug = $2, category_id = $3, release_year = $4, 
		    rating = $5, countries = $6, age_restriction = $7, status = $8, 
				poster_url = $9, description = $10, 
				updated_at = $11
		WHERE id = $12
	`

	res, err := tx.ExecContext(ctx, query,
		input.Title, input.Slug, input.CategoryID, input.ReleaseYear,
		input.Rating, input.Countries, input.AgeRestriction, input.Status,
		input.PosterURL, input.Description,
		time.Now().UTC(),
		input.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update media: %w", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrMediaNotFound
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM media.media_genres WHERE media_id = $1`, input.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old media_genres: %w", err)
	}

	if len(input.GenreIDs) > 0 {
		insertGenresQuery := "INSERT INTO media.media_genres (media_id, genre_id) VALUES "
		var args []any
		var placeholders []string

		argID := 1
		for _, genreID := range input.GenreIDs {
			placeholders = append(placeholders, fmt.Sprintf("($%d, $%d)", argID, argID+1))
			args = append(args, input.ID, genreID)
			argID += 2
		}

		insertGenresQuery += strings.Join(placeholders, ", ")

		_, err = tx.ExecContext(ctx, insertGenresQuery, args...)
		if err != nil {
			return fmt.Errorf("failed to insert new media_genres: %w", err)
		}
	}

	return tx.Commit()
}

func (r *postgresMediaRepo) DeleteMedia(ctx context.Context, id string) error {
	query := `DELETE FROM media.media WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return domain.ErrMediaNotFound
	}

	return nil
}
