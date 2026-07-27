package userservice

import (
	transport "crud_users/services"
	store "crud_users/types"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/oklog/ulid/v2"
)

func Delete(db store.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		parsedId, err := ulid.Parse(id)
		if err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: "Invalid user ID"},
				http.StatusBadRequest,
			)
			return
		}

		user, ok := db[parsedId]

		if !ok {
			transport.SendJSON(
				w,
				transport.Response{Error: "User not found"},
				http.StatusNotFound,
			)
			return
		}

		delete(db, parsedId)

		transport.SendJSON(
			w,
			transport.Response{Data: user},
			http.StatusOK,
		)
	}
}
