package app

import (
	"database/sql"

	"go-sample/repositories"
	"go-sample/repositories/siswaRepository"

	"go-sample/services"
)

func SetupApp(DB *sql.DB, repo repositories.Repository) services.UsecaseService {
	siswaRepo := siswaRepository.NewSiswaRepository(repo)

	usecaseSvc := services.NewUsecaseService(
		DB, siswaRepo,
	)

	return usecaseSvc
}
