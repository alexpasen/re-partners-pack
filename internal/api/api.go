package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"re-partners-test/internal/assets"
	"re-partners-test/internal/model"
)

type App interface {
	Pack(ctx context.Context) (*model.ProductPack, error)
	ChangePack(ctx context.Context, sizes []int64) (*model.ProductPack, error)
	CreateOrder(ctx context.Context, requestedCount int64) (*model.Order, error)
}

type API struct {
	mux *http.ServeMux
	app App
}

type Config struct {
	App App
}

func NewAPI(config Config) *API {
	a := API{
		mux: http.NewServeMux(),
		app: config.App,
	}

	a.mux.Handle("/", http.FileServer(http.FS(assets.FS())))
	a.mux.HandleFunc("GET /pack", a.pack)
	a.mux.HandleFunc("POST /pack", a.changePack)
	a.mux.HandleFunc("POST /order", a.createOrder)

	return &a
}

func (a *API) Http() *http.ServeMux {
	return a.mux
}

func (a *API) pack(w http.ResponseWriter, r *http.Request) {
	packs, err := a.app.Pack(r.Context())
	if err != nil {
		slog.Error("failed to get packs", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(packs); err != nil {
		slog.Error("failed to encode packs response", "error", err)
	}
}

func (a *API) changePack(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var pack model.ProductPack
	if err := json.NewDecoder(r.Body).Decode(&pack); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(pack.Sizes) == 0 {
		http.Error(w, "sizes list is required", http.StatusBadRequest)
		return
	}

	updated, err := a.app.ChangePack(r.Context(), pack.Sizes)
	if err != nil {
		slog.Error("failed to change pack sizes", "error", err)
		var constraintsErr *model.ConstraintsError
		if errors.As(err, &constraintsErr) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updated); err != nil {
		slog.Error("failed to encode changePack response", "error", err)
	}
}

func (a *API) createOrder(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if order.RequestedCount == nil {
		http.Error(w, "Requested count is required", http.StatusBadRequest)
		return
	}

	if *order.RequestedCount <= 0 {
		http.Error(w, "Requested count should be positive", http.StatusBadRequest)
		return
	}

	created, err := a.app.CreateOrder(r.Context(), *order.RequestedCount)
	if err != nil {
		slog.Error("failed to create order", "requestedCount", *order.RequestedCount, "error", err)
		var constraintsErr *model.ConstraintsError
		if errors.As(err, &constraintsErr) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(created); err != nil {
		slog.Error("failed to encode createOrder response", "error", err)
	}
}
