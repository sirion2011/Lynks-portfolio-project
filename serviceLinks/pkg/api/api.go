package api

import (
	"github.com/gorilla/mux"
	"github.com/rs/zerolog"
	"linshorterapp/pkg/cache"
	"linshorterapp/pkg/db"
	"net/http"
)

// API предоставляет интерфейс программного взаимодействия.
type API struct {
	router      *mux.Router
	db          db.Interface
	cacheClient *cache.Client
	log         zerolog.Logger
}

// New создаёт объект API.
func New(database db.Interface, client *cache.Client, log zerolog.Logger) *API {
	api := API{
		router:      mux.NewRouter(),
		db:          database,
		cacheClient: client,
		log:         log,
	}

	api.endpoints()

	log.Info().Msg("Create API Endpoints")

	return &api
}

func (api *API) Router() *mux.Router {
	return api.router
}

func (api *API) endpoints() {
	// GET /{shortCode} — редирект на оригинальную ссылку
	api.router.HandleFunc("/{shortCode}", api.redirectHandler).Methods(http.MethodGet)

	// POST /link — создание короткой ссылки
	api.router.HandleFunc("/link", api.newLink).Methods(http.MethodPost)
}
