package main

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

	db "github.com/Hopertz/API-Starter/db/sqlc"
	"github.com/Hopertz/API-Starter/mail"
	"github.com/labstack/echo/v4"
)

type ActivateData struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type ResetData struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

func (app *application) loginHandler(c echo.Context) error {

	var input struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8"`
	}

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := app.validator.Struct(input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	user, err := app.store.GetUserByEmail(c.Request().Context(), input.Email)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			slog.Error("error fetching user by email", "error", err)
			return c.JSON(http.StatusNotFound, echo.Map{"error": "invalid email or password"})
		default:
			slog.Error("error fetching user by email", "error", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
		}
	}

	if !user.Activated {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "user not activated"})
	}

	pwd := db.Password{
		Hash:      user.PasswordHash,
		Plaintext: input.Password,
	}

	match, err := db.PasswordMatches(pwd)

	if err != nil {
		slog.Error("error matching password", "error", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})

	}

	if !match {
		slog.Error("error matching password", "error", err)
		return c.JSON(http.StatusUnauthorized, echo.Map{"error": "invalid email or password"})
	}

	expiry := time.Now().Add(3 * 24 * time.Hour)
	token, err := app.store.NewToken(user.ID, expiry, db.ScopeAuthentication)
	if err != nil {
		slog.Error("error generating new token", "error", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"name": user.Name, "email": user.Email, "phone": user.PhoneNumber, "token": token.Plaintext, "expiry": expiry.Unix()})
}

func (app *application) requestPasswordResetHandler(c echo.Context) error {

	var input struct {
		Email string `json:"email" validate:"required,email"`
	}

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := app.validator.Struct(input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	user, err := app.store.GetUserByEmail(c.Request().Context(), input.Email)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			slog.Error("error fetching user by email :createPasswordResetTokenHandler", "error", err)
			return c.JSON(http.StatusNotFound, echo.Map{"error": "user admin not found"})
		default:
			slog.Error("error fetching admin by email :createPasswordResetTokenHandler", "error", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
		}
	}

	if !user.Activated {
		return c.JSON(http.StatusForbidden, echo.Map{"errors": "account not activated"})
	}

	expiry := time.Now().Add(45 * time.Minute)

	token, err := app.store.NewToken(user.ID, expiry, db.ScopePasswordReset)
	if err != nil {
		slog.Error("error generating token :createPasswordResetTokenHandler", "error", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
	}

	app.background(func() {

		dt := mail.MailerData{
			Name:  user.Name,
			Email: user.Email,
			Token: token.Plaintext,
			Url: app.config.frontend_url,
		}

		if err := app.mailer.SendEmail("pwd_reset", dt); err != nil {
			slog.Error("error sending password reset email to user", "error", err, "email", user.Email)
		}

	})

	return c.JSON(http.StatusOK, nil)
}

func (app *application) resendActivationHandler(c echo.Context) error {

	var input struct {
		Email string `json:"email" validate:"required,email"`
	}

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := app.validator.Struct(input); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	user, err := app.store.GetUserByEmail(c.Request().Context(), input.Email)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			slog.Error("error fetching user by email", "error", err)
			return c.JSON(http.StatusNotFound, echo.Map{"error": "not found"})
		default:
			slog.Error("error fetching admin by email", "error", err)
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
		}
	}

	if user.Activated {
		return c.JSON(http.StatusForbidden, echo.Map{"errors": "account already activated"})
	}

	expiry := time.Now().Add(3 * 24 * time.Hour)

	token, err := app.store.NewToken(user.ID, expiry, db.ScopeActivation)
	if err != nil {
		slog.Error("error generating new token", "error", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "internal server error"})
	}

	app.background(func() {

		dt := mail.MailerData{
			Name: user.Name,
			Email: user.Email,
			Token: token.Plaintext,
			Url: app.config.frontend_url,
		}

		if err := app.mailer.SendEmail("activate", dt); err != nil {
			slog.Error("error sending reactivate email to user", "error", err, "email", user.Email)
		}
	})

	return c.JSON(http.StatusAccepted, nil)
}
