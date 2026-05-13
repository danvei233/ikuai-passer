package ikuai

import (
	"sync"

	"gorm.io/gorm"
)

type Factory struct {
	db      *gorm.DB
	mu      sync.Mutex
	clients map[uint]*client
}

func NewFactory(db *gorm.DB) *Factory {
	return &Factory{
		db:      db,
		clients: make(map[uint]*client),
	}
}
