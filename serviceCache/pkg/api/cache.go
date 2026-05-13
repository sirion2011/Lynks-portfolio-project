package api

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type setRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	TTL   int    `json:"ttl"`
}

func (api *API) getHandler(w http.ResponseWriter, r *http.Request) {
	key := mux.Vars(r)["key"]
	api.log.Debug().Str("key", key).Msg("got key")

	value, err := api.db.Get(r.Context(), key)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		api.log.Warn().Err(err).Msg("internal error")
		return
	}

	if value == "" {
		http.Error(w, "not found", http.StatusNotFound)
		api.log.Warn().Err(err).Msg("not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"key": key, "value": value})
}

func (api *API) setHandler(w http.ResponseWriter, r *http.Request) {
	var req setRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		api.log.Warn().Err(err).Msg("invalid JSON")
		return
	}

	if req.Key == "" || req.Value == "" {
		http.Error(w, "key and value required", http.StatusBadRequest)
		api.log.Warn().Msg("key and value required")
		return
	}

	ttl := req.TTL
	if ttl <= 0 {
		ttl = 86400 // 24 часа
	}

	if err := api.db.Set(r.Context(), req.Key, req.Value, ttl); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		api.log.Warn().Err(err).Msg("internal error")
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	api.log.Info().Msg("getter status: ok")
}
