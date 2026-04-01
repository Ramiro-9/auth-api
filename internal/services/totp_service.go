package services

import (
	"errors"

	"github.com/Ramiro-9/auth-api/internal/repository"
	"github.com/pquerna/otp/totp"
)

type TOTPSetupInput struct {
	Code string `json:"code" binding:"required"`
}

type LoginTOTPInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Code     string `json:"code"`
}

func GenerateTOTP(userID uint) (string, string, error) {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return "", "", errors.New("usuario no encontrado")
	}

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "auth-api",
		AccountName: user.Email,
	})
	if err != nil {
		return "", "", errors.New("error generando TOTP")
	}

	// Guardar secreto temporalmente (sin activar todavía)
	if err := repository.SaveTOTPSecret(user, key.Secret()); err != nil {
		return "", "", errors.New("error guardando secreto TOTP")
	}

	// Devolvemos el secreto y la URL del QR
	return key.Secret(), key.URL(), nil
}

func EnableTOTP(userID uint, input TOTPSetupInput) error {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return errors.New("usuario no encontrado")
	}

	if user.TOTPSecret == "" {
		return errors.New("primero generá el TOTP con /auth/totp/setup")
	}

	// Validar que el código sea correcto antes de activar
	if !totp.Validate(input.Code, user.TOTPSecret) {
		return errors.New("código inválido")
	}

	return repository.EnableTOTP(user)
}

func DisableTOTP(userID uint, input TOTPSetupInput) error {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return errors.New("usuario no encontrado")
	}

	if !user.TOTPEnabled {
		return errors.New("el 2FA no está activo")
	}

	if !totp.Validate(input.Code, user.TOTPSecret) {
		return errors.New("código inválido")
	}

	return repository.DisableTOTP(user)
}

func ValidateTOTPCode(userID uint, code string) bool {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return false
	}

	return totp.Validate(code, user.TOTPSecret)
}
