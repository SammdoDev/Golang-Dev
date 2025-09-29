package repositories

import "go-sample/models"

type SiswaRepository interface {
	FindSiswaByID(id int) (models.Siswa, error)
	AddSiswa(siswa models.Siswa) (int, error)
	UpdateSiswa(siswa models.Siswa) error
	RemoveSiswa(id int) error
	GetAllSiswa() ([]models.Siswa, error)
}