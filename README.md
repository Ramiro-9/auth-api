# Auth API

API de autenticación completa construida en Go con Gin. Implementa registro, login, manejo de tokens JWT, roles, recuperación de contraseña y autenticación de dos factores (2FA).

## Stack

- **Go** + **Gin** — servidor HTTP
- **PostgreSQL** + **GORM** — base de datos
- **JWT** — access token y refresh token
- **bcrypt** — hash de contraseñas
- **TOTP** — autenticación de dos factores
- **Swagger** — documentación interactiva

## Características

- Registro y login con validación
- Access token (24hs) y refresh token (7 días) con rotación
- Logout con invalidación real del token
- Roles de usuario (`user`, `admin`) con middleware de permisos
- Bloqueo de cuenta tras 5 intentos fallidos
- Recuperación de contraseña con token temporal
- Cambio de contraseña estando autenticado
- 2FA con TOTP compatible con Google Authenticator
- Rate limiting por IP

## Endpoints

| Método | Ruta | Autenticación |
|--------|------|---------------|
| POST | `/auth/register` | No |
| POST | `/auth/login` | No |
| POST | `/auth/refresh` | No |
| POST | `/auth/forgot-password` | No |
| POST | `/auth/reset-password` | No |
| GET | `/auth/me` | Bearer token |
| POST | `/auth/logout` | Bearer token |
| PUT | `/auth/change-password` | Bearer token |
| GET | `/auth/totp/setup` | Bearer token |
| POST | `/auth/totp/enable` | Bearer token |
| POST | `/auth/totp/disable` | Bearer token |
| GET | `/admin/dashboard` | Bearer token + rol admin |

## Instalación

### Requisitos

- Go 1.21+
- PostgreSQL

### Pasos

1. Cloná el repositorio
```bash
git clone https://github.com/Ramiro-9/auth-api.git
cd auth-api
```

2. Instalá las dependencias
```bash
go mod tidy
```

3. Creá el archivo `.env` en la raíz del proyecto
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=tu_password
DB_NAME=auth_api

JWT_SECRET=un_secreto_largo_y_random
JWT_EXPIRY_HOURS=24
REFRESH_TOKEN_EXPIRY_DAYS=7

SERVER_PORT=8080
```

4. Creá la base de datos `auth_api` en PostgreSQL

5. Corré el servidor
```bash
go run ./cmd/
```

Las tablas se crean automáticamente al iniciar.

## Documentación

Con el servidor corriendo, abrí en el navegador:
```
http://localhost:8080/swagger/index.html
```

Desde ahí podés explorar y probar todos los endpoints de forma interactiva.

https://rewards.bing.com/
https://www.alegio.com.ar/productos/celular-xiaomi-poco-c71-128gb-4gb-negro/?variant=1280154042&pf=mc&utm_source=chatgpt.com
https://www.serverwave.com/es
https://fps.ms/free-terraria-server-hosting/?utm_source=chatgpt.com
https://app.axenthost.com/credits
https://medium.com/@diego.coder/patr%C3%B3n-de-arquitectura-api-gateway-c941ba659907


https://github.com/itsFrankV22/TshockPlugins-Collect/blob/main/README_ES.md
https://github.com/UnrealMultiple/TShockPlugin
https://edutin.com/curso-de-ciberseguridad
https://qwen.ai/qwencode
https://edutin.com/curso-de-mediciones-e-instrumentacion-electronica-3476
https://4evergaming.com.ar/web-hosting
https://campus.educalabs.org/my/courses.php
https://github.com/RenderBr/Custom-Monsters-Plugin--Tshock-
https://www.instagram.com/?hl=es-la
https://www.epicwar.com/maps/350943/
https://www.epicwar.com/
https://mixkit.co/free-sound-effects/game/
https://freesound.org/
https://ai.invideo.io/workspace/d10de75d-57d2-4718-b9fc-5844cc0f4330/v45-copilot/agents-models/models/video
https://medium.com/@diego.coder/las-mejores-apis-p%C3%BAblicas-para-practicar-programaci%C3%B3n-a7419ecc968e
https://lumen5.com/app/?id=15791112
https://search.brave.com/search?q=ECS+simplificado+%28Entity-Component-System%29&source=web&summary=1&conversation=090fa20fca213e0ac790e64a7ad5b15b7cb1

