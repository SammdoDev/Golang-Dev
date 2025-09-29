package repositories

import (
	"database/sql"

)

type Repository struct {
	DB      *sql.DB
}

func NewRepository(conn *sql.DB) Repository {
	return Repository{
		DB:      conn,
	}
}
