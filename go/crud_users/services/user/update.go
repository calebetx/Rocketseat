package userservice

import (
	transport "crud_users/services"
	store "crud_users/types"
	model "crud_users/types/user"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/oklog/ulid/v2"
)

type userUpdateReq struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

func Update(db store.UserStore) http.HandlerFunc {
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

		var body userUpdateReq
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: "Invalid request body"},
				http.StatusBadRequest,
			)
			return
		}

		_, ok := db[parsedId]

		if !ok {
			transport.SendJSON(
				w,
				transport.Response{Error: "User not found"},
				http.StatusNotFound,
			)
			return
		}

		if err := validateUserUpdateReq(body); err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: err.Error()},
				http.StatusBadRequest,
			)
			return
		}

		db[parsedId] = model.User{
			ID:        parsedId,
			FirstName: body.FirstName,
			LastName:  body.LastName,
			Biography: body.Biography,
		}

		transport.SendJSON(
			w,
			transport.Response{Data: db[parsedId]},
			http.StatusOK,
		)
	}
}

func validateUserUpdateReq(req userUpdateReq) error {
	var errors []string

	if req.FirstName == "" || len(req.FirstName) < 2 || len(req.FirstName) > 20 {
		errors = append(errors, "first_name must be between 2 and 20 characters")
	}

	if req.LastName == "" || len(req.LastName) < 2 || len(req.LastName) > 20 {
		errors = append(errors, "last_name must be between 2 and 20 characters")
	}

	if req.Biography == "" || len(req.Biography) < 20 || len(req.Biography) > 450 {
		errors = append(errors, "biography must be between 20 and 450 characters")
	}

	if len(errors) > 0 {
		return fmt.Errorf("validation failed: %s", strings.Join(errors, ", "))
	}

	return nil
}
