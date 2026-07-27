package api

import (
	userservice "crud_users/services/user"
	store "crud_users/types"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewHandler(db store.UserStore) http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	r.Route("/api/users", func(r chi.Router) {
		r.Get("/", userservice.FindAll(db))
		r.Get("/{id}", userservice.FindById(db))
		r.Post("/", userservice.Insert(db))
		r.Put("/{id}", userservice.Update(db))
		r.Delete("/{id}", userservice.Delete(db))
	})

	return r
}
