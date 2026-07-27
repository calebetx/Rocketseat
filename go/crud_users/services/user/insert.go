package userservice

import (
	transport "crud_users/services"
	store "crud_users/types"
	model "crud_users/types/user"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

type userInsertReq struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

func Insert(db store.UserStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body userInsertReq
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: "Invalid request body"},
				http.StatusBadRequest,
			)
			return
		}

		if err := validateUserInsertReq(body); err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: err.Error()},
				http.StatusBadRequest,
			)
			return
		}

		newUlid, err := genUlid()

		if err != nil {
			transport.SendJSON(
				w,
				transport.Response{Error: "Failed to generate ULID"},
				http.StatusInternalServerError,
			)
			return
		}

		db[newUlid] = model.User{
			ID:        newUlid,
			FirstName: body.FirstName,
			LastName:  body.LastName,
			Biography: body.Biography,
		}

		transport.SendJSON(
			w,
			transport.Response{Data: db[newUlid]},
			http.StatusCreated,
		)
	}
}

func validateUserInsertReq(req userInsertReq) error {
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

func genUlid() (ulid.ULID, error) {
	timestamp := ulid.Timestamp(time.Now())

	id, err := ulid.New(timestamp, rand.Reader)
	if err != nil {
		return ulid.ULID{}, err
	}

	return id, nil
}
