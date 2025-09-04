package main

import (
	"net/http"
	"github.com/labstack/echo/v4"
)

func (app *application) healthCheckHandler(c echo.Context) error {

	env := echo.Map{
		"status": "available",
		"system_info": map[string]string{
			"environment": app.config.env,
		},
	}
	return c.JSON(http.StatusOK, env)

}