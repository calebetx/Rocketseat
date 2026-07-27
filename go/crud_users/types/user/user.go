package model

import "github.com/oklog/ulid/v2"

type User struct {
	ID        ulid.ULID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}
