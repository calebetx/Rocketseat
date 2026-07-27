package userservice

import (
	transport "crud_users/services"
	store "crud_users/types"
	model "crud_users/types/user"
	"net/http"
)

func FindAll(db store.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := make([]model.User, 0, len(db))

		for _, user := range db {
			users = append(users, user)
		}

		transport.SendJSON(
			w,
			transport.Response{Data: users},
			http.StatusOK,
		)
	}
}
