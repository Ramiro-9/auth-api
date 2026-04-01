package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"time"

	"github.com/Ramiro-9/auth-api/internal/models"
	"github.com/Ramiro-9/auth-api/internal/repository"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Username string `json:"username" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	TOTPCode string `json:"totp_code"`
}

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

type ForgotPasswordInput struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordInput struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func Register(input RegisterInput) (*models.User, error) {
	_, err := repository.FindUserByEmail(input.Email)
	if err == nil {
		return nil, errors.New("el email ya está registrado")
	}

	_, err = repository.FindUserByUsername(input.Username)
	if err == nil {
		return nil, errors.New("el username ya está en uso")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("error procesando la contraseña")
	}

	user := &models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashed),
		Role:     models.RoleUser,
	}

	if err := repository.CreateUser(user); err != nil {
		return nil, errors.New("error creando el usuario")
	}

	return user, nil
}

func Login(input LoginInput) (*models.User, *AuthTokens, error) {
	user, err := repository.FindUserByEmail(input.Email)
	if err != nil {
		return nil, nil, errors.New("credenciales inválidas")
	}

	if user.IsBlocked {
		return nil, nil, errors.New("cuenta bloqueada, contactá al administrador")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		repository.IncrementFailedAttempts(user)

		if user.FailedAttempts+1 >= 5 {
			repository.BlockUser(user)
			return nil, nil, errors.New("cuenta bloqueada por demasiados intentos fallidos")
		}

		return nil, nil, errors.New("credenciales inválidas")
	}

	// Si tiene 2FA activo, validar el código TOTP
	if user.TOTPEnabled {
		if input.TOTPCode == "" {
			return nil, nil, errors.New("se requiere el código 2FA")
		}
		if !totp.Validate(input.TOTPCode, user.TOTPSecret) {
			return nil, nil, errors.New("código 2FA inválido")
		}
	}

	accessToken, err := GenerateAccessToken(user)
	if err != nil {
		return nil, nil, errors.New("error generando access token")
	}

	refreshToken, err := GenerateRefreshToken(user)
	if err != nil {
		return nil, nil, errors.New("error generando refresh token")
	}

	now := time.Now()
	repository.UpdateLoginData(user, refreshToken, now)

	return user, &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func RefreshTokens(refreshToken string) (*AuthTokens, error) {
	_, err := ValidateToken(refreshToken)
	if err != nil {
		return nil, errors.New("refresh token inválido o expirado")
	}

	user, err := repository.FindUserByRefreshToken(refreshToken)
	if err != nil {
		return nil, errors.New("refresh token no reconocido")
	}

	if user.IsBlocked {
		return nil, errors.New("cuenta bloqueada")
	}

	newAccessToken, err := GenerateAccessToken(user)
	if err != nil {
		return nil, errors.New("error generando access token")
	}

	newRefreshToken, err := GenerateRefreshToken(user)
	if err != nil {
		return nil, errors.New("error generando refresh token")
	}

	now := time.Now()
	repository.UpdateLoginData(user, newRefreshToken, now)

	return &AuthTokens{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func Logout(userID uint) error {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return errors.New("usuario no encontrado")
	}

	return repository.ClearRefreshToken(user)
}

func ChangePassword(userID uint, input ChangePasswordInput) error {
	user, err := repository.FindUserByID(userID)
	if err != nil {
		return errors.New("usuario no encontrado")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.CurrentPassword)); err != nil {
		return errors.New("la contraseña actual es incorrecta")
	}

	if input.CurrentPassword == input.NewPassword {
		return errors.New("la nueva contraseña debe ser diferente a la actual")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando la contraseña")
	}

	return repository.UpdatePassword(user, string(hashed))
}

func ForgotPassword(input ForgotPasswordInput) error {
	user, err := repository.FindUserByEmail(input.Email)
	if err != nil {
		return nil
	}

	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return errors.New("error generando token")
	}
	token := hex.EncodeToString(bytes)

	expiry := time.Now().Add(1 * time.Hour)

	if err := repository.SaveResetToken(user, token, expiry); err != nil {
		return errors.New("error guardando token")
	}

	log.Printf("TOKEN DE RECUPERACIÓN para %s: %s", user.Email, token)

	return nil
}

func ResetPassword(input ResetPasswordInput) error {
	user, err := repository.FindUserByResetToken(input.Token)
	if err != nil {
		return errors.New("token inválido o expirado")
	}

	if user.ResetPasswordExpiry == nil || time.Now().After(*user.ResetPasswordExpiry) {
		return errors.New("token inválido o expirado")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("error procesando la contraseña")
	}

	if err := repository.UpdatePassword(user, string(hashed)); err != nil {
		return errors.New("error actualizando contraseña")
	}

	return repository.ClearResetToken(user)
}
