# Scanimal API

REST API backend para la plataforma Scanimal — gestión de animales en adopción, controles veterinarios y solicitudes de adopción.

## Stack

- **Go 1.25** + **Gin** — HTTP framework
- **MySQL** — base de datos relacional
- **Firebase Admin SDK** — autenticación con Google OAuth
- **JWT** — sesiones stateless
- **Arquitectura** — hexagonal (domain / infrastructure)

## Estructura del proyecto

```
scanimal-api/
├── cmd/api/main.go                  # Entry point
├── internal/
│   ├── domain/                      # Entidades y contratos
│   │   ├── animal/
│   │   ├── adoption/
│   │   ├── category/
│   │   ├── control/
│   │   └── user/
│   └── infrastructure/
│       ├── config/config.go         # Variables de entorno
│       ├── firebase/client.go       # Firebase Admin SDK
│       ├── http/
│       │   ├── router.go            # Rutas y middlewares
│       │   ├── handlers/            # Controladores HTTP
│       │   └── middleware/          # Auth JWT, roles
│       └── persistence/mysql/       # Repositorios MySQL
├── migrations/001_init.sql          # Schema inicial
├── pkg/
│   ├── jwt/                         # Generación y validación de tokens
│   └── password/                    # Hashing bcrypt
├── .env.example                     # Variables requeridas
└── go.mod
```

## Requisitos

- Go 1.21+
- MySQL 8+
- Cuenta Firebase (para Google OAuth y Storage)

## Instalación

```bash
git clone https://github.com/tu-usuario/scanimal-api.git
cd scanimal-api

# Instalar dependencias
go mod download

# Configurar variables de entorno
cp .env.example .env
# Editar .env con tus credenciales
```

## Configuración (.env)

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=scanimal_user
DB_PASSWORD=tu_password
DB_NAME=scanimal

JWT_SECRET=cadena_aleatoria_de_32_bytes
JWT_EXPIRATION=24h

FIREBASE_PROJECT_ID=tu-proyecto
FIREBASE_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----\n"
FIREBASE_CLIENT_EMAIL=firebase-adminsdk@tu-proyecto.iam.gserviceaccount.com
FIREBASE_STORAGE_BUCKET=tu-proyecto.firebasestorage.app

GOOGLE_CLIENT_ID=tu_client_id
GOOGLE_CLIENT_SECRET=tu_client_secret

PORT=8080
CORS_ORIGIN=http://localhost:5173

DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/...
```

## Base de datos

```bash
# Ejecutar migración inicial
mysql -u root -p < migrations/001_init.sql
```

La migración crea las tablas, índices, categorías base y un usuario administrador de prueba:
- **Admin:** `admin@scanimal.org` / `admin1234`
- **Demo:** `demo@scanimal.org` / `demo1234`

> Cambia estas contraseñas en producción.

## Ejecutar el servidor

```bash
go run cmd/api/main.go
```

El servidor inicia en `http://localhost:8080`.

## API Endpoints

### Públicos

| Método | Ruta | Descripción |
|--------|------|-------------|
| POST | `/api/auth/login` | Login con email y contraseña |
| POST | `/api/auth/google` | Login con token de Google |
| POST | `/api/contact` | Formulario de contacto |

### Protegidos (requieren JWT)

| Método | Ruta | Roles | Descripción |
|--------|------|-------|-------------|
| GET | `/api/auth/me` | todos | Datos del usuario autenticado |
| POST | `/api/auth/logout` | todos | Cerrar sesión |
| GET | `/api/dashboard` | todos | Estadísticas generales |
| GET/PUT | `/api/profile` | todos | Ver y actualizar perfil |
| GET/POST | `/api/animals` | animalista, admin | Listar y crear animales |
| GET/PUT/DELETE | `/api/animals/:id` | animalista, admin | CRUD de animal |
| GET/POST | `/api/categories` | animalista, admin | Categorías |
| PUT/DELETE | `/api/categories/:id` | animalista, admin | Actualizar/eliminar categoría |
| GET/POST | `/api/controls` | animalista, admin | Controles veterinarios |
| GET/DELETE | `/api/controls/:id` | animalista, admin | Ver/eliminar control |
| GET/POST | `/api/users` | admin | Gestión de usuarios |
| PUT/DELETE | `/api/users/:id` | admin | Actualizar/eliminar usuario |
| PUT | `/api/users/:id/role` | admin | Cambiar rol de usuario |
| GET/POST | `/api/adoptions` | todos | Solicitudes de adopción |
| GET | `/api/adoptions/:id` | todos | Ver solicitud |

### Roles

| Rol | Permisos |
|-----|----------|
| `usuario` | Ver dashboard, gestionar perfil, crear solicitudes de adopción |
| `animalista` | Todo lo anterior + CRUD de animales, categorías y controles |
| `administrador` | Acceso completo + gestión de usuarios |

## Tests

```bash
go test ./...
```

## Build

```bash
go build -o bin/scanimal-api cmd/api/main.go
./bin/scanimal-api
```
