package services

import (
	"database/sql"
	"go-sample/repositories"
)

type UsecaseService struct {
	RepoDB          *sql.DB
	SiswaRepo       repositories.SiswaRepository
}

func NewUsecaseService(
	repoDB *sql.DB,
	SiswaRepo repositories.SiswaRepository,
) UsecaseService {
	return UsecaseService{
		RepoDB:          repoDB,
		SiswaRepo:       SiswaRepo,
	}
}
