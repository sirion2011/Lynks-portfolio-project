package db

// Interface определяет контракт для хранилища ссылок
type Interface interface {
	AddLink(link Link) error
	GetLink(shortUrl string) (Link, error)
}

// Link представляет одну ссылку
type Link struct {
	Url      string
	ShortUrl string
}
