package memsql

import (
	"sync"
)

type DB struct {
	mu    sync.RWMutex
	links map[string]string
}

func New() *DB {
	return &DB{
		links: make(map[string]string),
	}
}
