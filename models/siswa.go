package models

type Siswa struct {
	ID        int    `json:"id" db:"id"`
	Nama      string `json:"nama" db:"nama"`
	Kelas     int    `json:"kelas" db:"kelas"`
	JurusanID int    `json:"-" db:"jurusan_id,omitempty"`
	Jurusan   string `json:"jurusan" db:"nama_jurusan,omitempty"`
	Umur      int    `json:"umur" db:"umur"`
	GuruID    *int   `json:"guruId,omitempty" db:"guru_id"`
	GuruNama  string `json:"guruPembimbing,omitempty" db:"guru_nama"`
}

type RequestAddSiswa struct {
	Nama      string `json:"nama" validate:"required"`
	Kelas     int    `json:"kelas" validate:"required,gt=0"`
	JurusanID int    `json:"jurusanId" validate:"required,omitempty"`
	Umur      int    `json:"umur" validate:"required,gt=0"`
	GuruID    *int   `json:"guruId,omitempty"`
}

type RequestUpdateSiswa struct {
	ID        int    `json:"id" validate:"required"`
	Nama      string `json:"nama" validate:"required"`
	Kelas     int    `json:"kelas" validate:"required,gt=0"`
	JurusanID int    `json:"jurusanId,omitempty"`
	Umur      int    `json:"umur" validate:"required,gt=0"`
	GuruID    *int   `json:"guruId,omitempty"`
}

type RequestRemoveSiswa struct {
	ID int `json:"id" validate:"required"`
}
