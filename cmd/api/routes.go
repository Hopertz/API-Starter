package main

import (
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func (app *application) routes() *echo.Echo {

	e := echo.New()

	DefaultCORSConfig := middleware.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{echo.GET, echo.HEAD, echo.PUT, echo.PATCH, echo.POST, echo.DELETE},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
		MaxAge:           int((24 * time.Hour).Seconds()),
	}

	config := middleware.RateLimiterConfig{
		Skipper: middleware.DefaultSkipper,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{Rate: 10, Burst: 30, ExpiresIn: 3 * time.Minute},
		),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			id := ctx.RealIP()
			return id, nil
		},
		ErrorHandler: func(context echo.Context, err error) error {
			return context.JSON(http.StatusForbidden, nil)
		},
		DenyHandler: func(context echo.Context, identifier string, err error) error {
			return context.JSON(http.StatusTooManyRequests, nil)
		},
	}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RateLimiterWithConfig(config))
	e.Use(middleware.CORSWithConfig(DefaultCORSConfig))
	e.Use(middleware.BodyLimit("2K"))

	api := e.Group("/api")

	api.GET("/health", app.healthCheckHandler)

	api.POST("/users", app.registerUserHandler)
	api.PUT("/account/activate", app.activateUserHandler)

	api.POST("/auth/login", app.loginHandler)

	api.POST("/auth/tokens/activation", app.resendActivationHandler)
	api.POST("/auth/password-reset", app.requestPasswordResetHandler)
	api.PUT("/account/password-reset", app.resetPasswordHandler)

	auth := api.Group("")
	auth.Use(app.authenticate)

	auth.GET("/users/me", app.getUserProfileHandler)
	auth.PUT("/users/me", app.updateProfileHandler)


	return e
}
