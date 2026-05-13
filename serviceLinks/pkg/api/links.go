package api

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"github.com/gorilla/mux"
	"linshorterapp/pkg/db"
	"net/http"
)

// POST /api/v1/link — добавление ссылки (JSON в теле)
func (api *API) newLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Destination string `json:"destination"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "неверный JSON", http.StatusBadRequest)
		api.log.Warn().Err(err).Msg("Incorrect JSON")
		return
	}

	if req.Destination == "" {
		http.Error(w, "поле destination обязательно", http.StatusBadRequest)
		api.log.Warn().Msg("destination is needed")
		return
	}

	shortUrl := generateShortUrl(req.Destination)
	api.log.Info().Str("shortUrl", shortUrl).Msg("Link created")

	err := api.db.AddLink(db.Link{
		Url:      req.Destination,
		ShortUrl: shortUrl,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		api.log.Warn().Err(err).Msg("Link creation failed")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"shortUrl":    "http://localhost:8080/" + shortUrl,
		"destination": req.Destination,
	})
}

func generateShortUrl(originalUrl string) string {
	hash := md5.Sum([]byte(originalUrl))
	return hex.EncodeToString(hash[:])[:8]
}

// GET /{shortCode} — перенаправление с кэшированием
func (api *API) redirectHandler(w http.ResponseWriter, r *http.Request) {
	shortCode := mux.Vars(r)["shortCode"]
	api.log.Debug().Str("shortCode", shortCode).Msg("shortCode")

	cachedURL, err := api.cacheClient.Get(r.Context(), shortCode)
	if err == nil && cachedURL != "" {
		http.Redirect(w, r, cachedURL, http.StatusMovedPermanently)
		api.log.Info().Str("cachedURL", cachedURL).Msg("got shortCode from cache")
		return
	}

	link, err := api.db.GetLink(shortCode)
	if err != nil || link.Url == "" {
		http.Error(w, "not found", http.StatusNotFound)
		api.log.Warn().Err(err).Msg("lin is not found in database")
		return
	}

	go func() {
		_ = api.cacheClient.Set(context.Background(), shortCode, link.Url, 86400)
	}()

	http.Redirect(w, r, link.Url, http.StatusMovedPermanently)
	api.log.Info().Str("shortCode", shortCode).Str("link.Url", link.Url).
		Msg("Redirect is completed successful")
}
