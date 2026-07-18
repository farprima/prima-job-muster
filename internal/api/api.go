package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/farprima/prima-job-muster/internal/store"
)

type API struct {
	store *store.Store
}

func New(s *store.Store) *API {
	return &API{store: s}
}

func (a *API) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /listings", a.listListings)
}

func (a *API) listListings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	f := store.Filter{
		Tech:   q.Get("tech"),
		Source: q.Get("source"),
	}
	if v := q.Get("min_years_lte"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			http.Error(w, "min_years_lte must be an integer", http.StatusBadRequest)
			return
		}
		f.MaxMinYears = &n
	}

	listings, err := a.store.List(r.Context(), f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(listings)
}
