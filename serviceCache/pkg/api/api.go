package api

import (
	"github.com/rs/zerolog"
	"net/http"

	"github.com/gorilla/mux"
	"lynks/service-cache/pkg/storage"
)

type API struct {
	router *mux.Router
	db     storage.Interface
	log    zerolog.Logger
}

func New(storage storage.Interface, log zerolog.Logger) *API {
	api := &API{
		router: mux.NewRouter(),
		db:     storage,
	}
	api.endpoints()
	log.Info().Msg("api endpoints are connected")
	return api
}

func (api *API) Router() *mux.Router {
	return api.router
}

func (api *API) endpoints() {
	api.router.HandleFunc("/cache/{key}", api.getHandler).Methods(http.MethodGet)
	api.router.HandleFunc("/cache", api.setHandler).Methods(http.MethodPost)
}
