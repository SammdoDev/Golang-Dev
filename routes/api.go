package routes

import (
	"go-sample/config"
	"go-sample/constants"
	"go-sample/services"
	"go-sample/services/siswaService"
	"net/http"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"
)

// RoutesApi
func RoutesApi(e echo.Echo, usecaseSvc services.UsecaseService) {

	public := e.Group("")
	private := e.Group("")
	private.Use(middleware.JWT([]byte(config.GetEnv("JWT_KEY"))))
	private.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowCredentials: constants.TRUE_VALUE,
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
	}))

	siswaGroup := public.Group("/siswa")
	siswaSvc := siswaService.NewSiswaService(usecaseSvc)
	siswaGroup.POST("/add", siswaSvc.AddSiswa)
	siswaGroup.GET("/list", siswaSvc.GetAllSiswa)
	siswaGroup.POST("/edit", siswaSvc.UpdateSiswa)
	siswaGroup.POST("/remove", siswaSvc.RemoveSiswa)
}

