package siswaRepository

import (
	"database/sql"
	"errors"
	"go-sample/models"
	"go-sample/repositories"
	. "go-sample/utils"
)

type siswaRepository struct {
	RepoDB repositories.Repository
}

func NewSiswaRepository(repoDB repositories.Repository) siswaRepository {
	return siswaRepository{
		RepoDB: repoDB,
	}
}



	const defineColumn = `
    s.nama,
    s.kelas,
    s.jurusan_id,
    j.nama_jurusan,
    s.umur,
    g.nama as guru_pembimbing
`

func (ctx siswaRepository) GetAllSiswa() ([]models.Siswa, error) {
	var result []models.Siswa

	query := `
		SELECT s.id, ` + defineColumn + `
		FROM siswa s
		JOIN jurusan j ON s.jurusan_id = j.id
		JOIN guru_pembimbing g ON j.guru_id = g.id
		ORDER BY s.id ASC
	`
	rows, err := ctx.RepoDB.DB.Query(query)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	return siswaDto(rows)
}

func (ctx siswaRepository) FindSiswaByID(id int) (models.Siswa, error) {
	var result models.Siswa

	query := `
		SELECT s.id, ` + defineColumn + `
		FROM siswa s
		INNER JOIN jurusan j ON s.jurusan_id = j.id
		LEFT JOIN guru_pembimbing g ON s.guru_id = g.id
		WHERE s.id = $1
	`
	rows, err := ctx.RepoDB.DB.Query(query, id)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	data, err := siswaDto(rows)
	if err != nil {
		return result, err
	}

	if len(data) == 0 {
		return result, errors.New("siswa not found")
	}

	return data[0], nil
}

func (ctx siswaRepository) AddSiswa(siswa models.Siswa) (int, error) {
	var id int
	query := `
		INSERT INTO siswa (nama, kelas, jurusan_id, umur)
		VALUES (?, ?, ?, ?)
		RETURNING id
	`
	query = ReplaceSQL(query, "?")

	err := ctx.RepoDB.DB.QueryRow(query,
		siswa.Nama,
		siswa.Kelas,
		siswa.JurusanID,
		siswa.Umur,
	).Scan(&id)

	if err != nil {
		return 0, err
	}

	return id, nil
}

func (ctx siswaRepository) UpdateSiswa(siswa models.Siswa) error {
	query := `
		UPDATE siswa
		SET nama = ?, kelas = ?, jurusan_id = ?, umur = ?
		WHERE id = ?
	`
	query = ReplaceSQL(query, "?")

	_, err := ctx.RepoDB.DB.Exec(query,
		siswa.Nama,
		siswa.Kelas,
		siswa.JurusanID,
		siswa.Umur,
		siswa.ID,
	)

	if err != nil {
		return err
	}

	return nil
}

func (ctx siswaRepository) RemoveSiswa(id int) error {
	_, err := ctx.RepoDB.DB.Exec(`DELETE FROM siswa WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return nil
}

func siswaDto(rows *sql.Rows) ([]models.Siswa, error) {
	var result []models.Siswa
	for rows.Next() {
		var val models.Siswa
		var GuruNama sql.NullString

		err := rows.Scan(
			&val.ID,
			&val.Nama,
			&val.Kelas,
			&val.JurusanID,
			&val.Jurusan,
			&val.Umur,
			&GuruNama,
		)
		if err != nil {
			return result, err
		}

		if GuruNama.Valid {
			val.GuruNama = GuruNama.String
		}

		result = append(result, val)
	}
	return result, nil
}
