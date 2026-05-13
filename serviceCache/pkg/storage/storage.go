package storage

import "context"

type Link struct {
	Key   string
	Value string
}

type Interface interface {
	Set(ctx context.Context, key, value string, ttl int) error
	Get(ctx context.Context, key string) (string, error)
	Close() error
}
