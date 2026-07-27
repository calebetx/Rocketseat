package store

import (
	model "crud_users/types/user"

	"github.com/oklog/ulid/v2"
)

type UserStore map[ulid.ULID]model.User
