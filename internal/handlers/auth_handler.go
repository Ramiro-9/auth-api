package handlers

import (
	"net/http"

	"github.com/Ramiro-9/auth-api/internal/repository"
	"github.com/Ramiro-9/auth-api/internal/services"
	"github.com/gin-gonic/gin"
)

// Register godoc
// @Summary      Registrar usuario
// @Description  Crea un nuevo usuario en el sistema
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body services.RegisterInput true "Datos del usuario"
// @Success      201  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/register [post]
func Register(c *gin.Context) {
	var input services.RegisterInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := services.Register(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "usuario registrado exitosamente",
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}

// Login godoc
// @Summary      Iniciar sesión
// @Description  Login con email y contraseña, devuelve JWT tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body services.LoginInput true "Credenciales"
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/login [post]
func Login(c *gin.Context) {
	var input services.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, tokens, err := services.Login(input)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login exitoso",
		"user": gin.H{
			"id":           user.ID,
			"username":     user.Username,
			"email":        user.Email,
			"role":         user.Role,
			"totp_enabled": user.TOTPEnabled,
			"last_login":   user.LastLogin,
		},
		"tokens": tokens,
	})
}

// Me godoc
// @Summary      Perfil del usuario
// @Description  Devuelve los datos del usuario autenticado
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/me [get]
func Me(c *gin.Context) {
	userID, _ := c.Get("user_id")

	user, err := repository.FindUserByID(userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "usuario no encontrado"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":           user.ID,
			"username":     user.Username,
			"email":        user.Email,
			"role":         user.Role,
			"is_verified":  user.IsVerified,
			"totp_enabled": user.TOTPEnabled,
			"last_login":   user.LastLogin,
			"created_at":   user.CreatedAt,
		},
	})
}

// Refresh godoc
// @Summary      Renovar tokens
// @Description  Genera nuevos access y refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body map[string]string true "Refresh token"
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/refresh [post]
func Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token requerido"})
		return
	}

	tokens, err := services.RefreshTokens(body.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "tokens renovados",
		"tokens":  tokens,
	})
}

// Logout godoc
// @Summary      Cerrar sesión
// @Description  Invalida el refresh token del usuario
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/logout [post]
func Logout(c *gin.Context) {
	userID, _ := c.Get("user_id")

	if err := services.Logout(userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "sesión cerrada"})
}

// ChangePassword godoc
// @Summary      Cambiar contraseña
// @Description  Cambia la contraseña del usuario autenticado
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input body services.ChangePasswordInput true "Contraseñas"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/change-password [put]
func ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input services.ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.ChangePassword(userID.(uint), input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "contraseña actualizada exitosamente"})
}

// ForgotPassword godoc
// @Summary      Recuperar contraseña
// @Description  Envía un token de recuperación al email
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body services.ForgotPasswordInput true "Email"
// @Success      200  {object}  map[string]interface{}
// @Router       /auth/forgot-password [post]
func ForgotPassword(c *gin.Context) {
	var input services.ForgotPasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	services.ForgotPassword(input)

	c.JSON(http.StatusOK, gin.H{
		"message": "si el email existe, recibirás instrucciones para recuperar tu contraseña",
	})
}

// ResetPassword godoc
// @Summary      Resetear contraseña
// @Description  Restablece la contraseña usando el token de recuperación
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        input body services.ResetPasswordInput true "Token y nueva contraseña"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/reset-password [post]
func ResetPassword(c *gin.Context) {
	var input services.ResetPasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.ResetPassword(input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "contraseña restablecida exitosamente"})
}

// SetupTOTP godoc
// @Summary      Configurar 2FA
// @Description  Genera el secreto TOTP y devuelve la URL del QR
// @Tags         2fa
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}
// @Failure      401  {object}  map[string]interface{}
// @Router       /auth/totp/setup [get]
func SetupTOTP(c *gin.Context) {
	userID, _ := c.Get("user_id")

	secret, url, err := services.GenerateTOTP(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "escaneá el QR con Google Authenticator",
		"secret":  secret,
		"qr_url":  url,
	})
}

// EnableTOTP godoc
// @Summary      Activar 2FA
// @Description  Activa el 2FA confirmando con un código válido
// @Tags         2fa
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input body services.TOTPSetupInput true "Código TOTP"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/totp/enable [post]
func EnableTOTP(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input services.TOTPSetupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.EnableTOTP(userID.(uint), input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA activado exitosamente"})
}

// DisableTOTP godoc
// @Summary      Desactivar 2FA
// @Description  Desactiva el 2FA confirmando con un código válido
// @Tags         2fa
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        input body services.TOTPSetupInput true "Código TOTP"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Router       /auth/totp/disable [post]
func DisableTOTP(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input services.TOTPSetupInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := services.DisableTOTP(userID.(uint), input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "2FA desactivado"})
}

// AdminOnly godoc
// @Summary      Panel de admin
// @Description  Ruta exclusiva para administradores
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  map[string]interface{}
// @Failure      403  {object}  map[string]interface{}
// @Router       /admin/dashboard [get]
func AdminOnly(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "bienvenido al panel de admin",
	})
}
