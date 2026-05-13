package memsql

import "linshorterapp/pkg/db"

func (dab *DB) AddLink(link db.Link) error {
	dab.mu.Lock()
	defer dab.mu.Unlock()
	dab.links[link.ShortUrl] = link.Url
	return nil
}

func (dab *DB) GetLink(shortUrl string) (db.Link, error) {
	dab.mu.RLock()
	defer dab.mu.RUnlock()

	originalUrl, ok := dab.links[shortUrl]
	if !ok {
		return db.Link{}, nil
	}
	return db.Link{
		Url:      originalUrl,
		ShortUrl: shortUrl,
	}, nil
}
