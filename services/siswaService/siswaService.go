package siswaService

import (
	"fmt"
	"go-sample/constants"
	"go-sample/helpers"
	"go-sample/models"
	"go-sample/services"
	. "go-sample/utils"
	"log"
	"net/http"
	"strconv"

	"github.com/labstack/echo"
)

type siswaService struct {
	Service services.UsecaseService
}

func NewSiswaService(service services.UsecaseService) siswaService {
	return siswaService{
		Service: service,
	}
}

func (svc siswaService) AddSiswa(ctx echo.Context) error {
	var result models.Response

	request := new(models.RequestAddSiswa)
	if err := helpers.BindValidateStruct(ctx, request); err != nil {
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, err.Error(), nil)
		log.Println("Error Validate Request AddSiswa", err.Error())
		return ctx.JSON(http.StatusBadRequest, result)
	}
	log.Println("Incoming Request AddSiswa", ToString(request))

	siswa := models.Siswa{
		Nama:    request.Nama,
		Kelas:   request.Kelas,
		Umur:    request.Umur,
		JurusanID: request.JurusanID,
		GuruID: request.GuruID,
	}

	_, err := svc.Service.SiswaRepo.AddSiswa(siswa)
	if err != nil {
		log.Println("Error AddSiswa - AddSiswa : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.SYSTEM_ERROR_CODE, err.Error(), nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	log.Println("Response AddSiswa ", "Success Create Data")
	result = helpers.ResponseJSON(constants.TRUE_VALUE, constants.SUCCESS_CODE, constants.EMPTY_VALUE, "Success Create Data")
	return ctx.JSON(http.StatusOK, result)
}

func (svc siswaService) UpdateSiswa(ctx echo.Context) error {
	var result models.Response

	request := new(models.RequestUpdateSiswa)
	if err := helpers.BindValidateStruct(ctx, request); err != nil {
		log.Println("Error Validate Request UpdateSiswa", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, err.Error(), nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	siswa := models.Siswa{
		ID:      request.ID,
		Nama:    request.Nama,
		Kelas:   request.Kelas,
		Umur:    request.Umur,
		JurusanID: request.JurusanID,
		GuruID: request.GuruID,
	}

	_, err := svc.Service.SiswaRepo.FindSiswaByID(siswa.ID)
	if err != nil {
		log.Println("Error UpdateSiswa - FindSiswaByID : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, fmt.Sprintf("Failed Update Data Cannot Find Siswa ID of %v", siswa.ID), nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	err = svc.Service.SiswaRepo.UpdateSiswa(siswa)
	if err != nil {
		log.Println("Error UpdateSiswa - UpdateSiswa : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.SYSTEM_ERROR_CODE, "Failed Update Data", nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	log.Println("Response UpdateSiswa ", "Success Update Data")
	result = helpers.ResponseJSON(constants.TRUE_VALUE, constants.SUCCESS_CODE, constants.EMPTY_VALUE, "Success Update Data")
	return ctx.JSON(http.StatusOK, result)
}

func (svc siswaService) RemoveSiswa(ctx echo.Context) error {
	var result models.Response

	idStr := ctx.QueryParam("id")
	if idStr == "" {
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, "id is required", nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, "id must be a number", nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	_, err = svc.Service.SiswaRepo.FindSiswaByID(id)
	if err != nil {
		log.Println("Error RemoveSiswa - FindSiswaByID : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.VALIDATE_ERROR_CODE, fmt.Sprintf("Failed Remove Data Cannot Find Siswa ID of %v", id), nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	err = svc.Service.SiswaRepo.RemoveSiswa(id)
	if err != nil {
		log.Println("Error RemoveSiswa - RemoveSiswa : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.SYSTEM_ERROR_CODE, "Failed Remove Data", nil)
		return ctx.JSON(http.StatusInternalServerError, result)
	}

	log.Println("Response RemoveSiswa ", "Success Remove Data")
	result = helpers.ResponseJSON(constants.TRUE_VALUE, constants.SUCCESS_CODE, "", "Success Remove Data")
	return ctx.JSON(http.StatusOK, result)
}


func (svc siswaService) GetAllSiswa(ctx echo.Context) error {
	var result models.Response

	resSiswa, err := svc.Service.SiswaRepo.GetAllSiswa()
	if err != nil {
		log.Println("Error GetAllSiswa : ", err.Error())
		result = helpers.ResponseJSON(constants.FALSE_VALUE, constants.SYSTEM_ERROR_CODE, "Failed Get Data", nil)
		return ctx.JSON(http.StatusBadRequest, result)
	}

	log.Println("Response GetAllSiswa ", "Success Get Data")
	result = helpers.ResponseJSON(constants.TRUE_VALUE, constants.SUCCESS_CODE, constants.EMPTY_VALUE, resSiswa)
	return ctx.JSON(http.StatusOK, result)
}
