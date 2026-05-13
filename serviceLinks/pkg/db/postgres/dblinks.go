package postgres

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5"
	"linshorterapp/pkg/db"
)

// AddLink сохраняет новую ссылку в БД
func (p *DB) AddLink(link db.Link) error {
	query := `INSERT INTO links (original_url, short_code) VALUES ($1, $2)`
	_, err := p.pool.Exec(context.Background(), query, link.Url, link.ShortUrl)
	if err != nil {
		p.log.Error().Err(err).Str("short_code", link.ShortUrl).
			Str("original_url", link.Url).Msg("failed to insert link")
		return err
	}

	p.log.Debug().Str("short_code", link.ShortUrl).Str("original_url", link.Url).
		Msg("link inserted successfully")
	return err
}

// GetLink получает оригинальный URL по короткому коду
func (p *DB) GetLink(shortUrl string) (db.Link, error) {
	var originalUrl string
	query := `SELECT original_url FROM links WHERE short_code = $1`

	err := p.pool.QueryRow(context.Background(), query, shortUrl).Scan(&originalUrl)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p.log.Warn().Str("short_code", shortUrl).Msg("link not found")
			return db.Link{}, nil
		}
		p.log.Error().Err(err).Str("short_code", shortUrl).Msg("query failed")
		return db.Link{}, err
	}

	p.log.Debug().Str("short_code", shortUrl).Msg("link found")
	return db.Link{
		Url:      originalUrl,
		ShortUrl: shortUrl,
	}, nil
}
