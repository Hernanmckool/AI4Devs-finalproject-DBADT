# Ejecutar el proyecto en una máquina nueva

Verificado en macOS 15 (Apple Silicon) con Docker Desktop. En Windows, ejecuta todo dentro de WSL2 y clona el repositorio en el disco de Linux (`~/`).

## 1. Requisitos

| Herramienta | Versión |
|---|---|
| Docker con Compose v2 | Compose ≥ 2.1 |
| Go | ≥ 1.21 con acceso a red. `backend/go.mod` fija `toolchain go1.26.12`, que `go` descarga sola en su caché la primera vez (`GOTOOLCHAIN=auto`, el valor por defecto). Con `GOTOOLCHAIN=local` hace falta Go 1.26.12 o posterior |
| Node.js / npm | Node 24 |
| GNU Make | 3.81 o posterior |
| `openssl` | Para generar el secreto |

## 2. Configuración

```bash
git clone https://github.com/Hernanmckool/AI4Devs-finalproject-DBADT.git
cd AI4Devs-finalproject-DBADT
git switch final-project-hppy
cp .env.example .env
```

Edita `.env`:

1. **Puertos.** Los valores por defecto son 5433, 8080 y 3000. Si están ocupados, cambia `POSTGRES_PORT`, `API_PORT` y `WEB_PORT` y los puertos de `DATABASE_URL`, `TEST_DATABASE_URL` y `API_URL`. No hay valores implícitos: `make` se detiene si falta alguno, para no usar por error los servicios de otro proyecto.
2. **`AUTH_SECRET`.** Genéralo con `openssl rand -base64 48` y pégalo. Sin él, la API no arranca.
3. **Cuenta de administración de demostración.** Para una instalación local aislada, usa los valores ficticios del README §1.4: `ADMIN_EMAIL=admin.demo@example.com` y `ADMIN_PASSWORD=Demo-Local-2026`. También puedes elegir otros, siempre con al menos 12 caracteres. La cuenta la crea `make admin-create`; el repositorio no incluye ninguna ya creada. **No uses estos valores en un despliegue público.**

Escribe los valores sin espacios ni comillas: este archivo lo leen tanto `make` como `set -a; . ./.env`.

## 3. Arranque

```bash
make db-up db-migrate db-seed   # PostgreSQL 16 en Docker, 3 migraciones (8 tablas) y datos
make admin-create               # crea el ADMIN con bcrypt (una sola vez)
make api                        # terminal 1: API Go en API_PORT
cd frontend && npm ci && cd ..
make web-prod                   # terminal 2: build y next start en WEB_PORT
```

Abre `http://localhost:<WEB_PORT>`. El panel está en `/admin/login`, enlazado en el pie como "Administración".

## 4. Pruebas

```bash
make test-unit                  # Go, sin base de datos
make test-integration           # Go + PostgreSQL; RECREA la base de TEST_DATABASE_URL (debe terminar en _test)
cd tests/e2e && npm ci && npx playwright install chromium && cd ../..
make test-e2e                   # requiere db, api y web-prod en marcha: 24 pasan y 1 se omite (E2E-A05)
(cd frontend && npm run typecheck)
(cd backend && go vet ./... && go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...)
```

**E2E-A05 (API caída), opcional:** arranca una segunda instancia con la API inaccesible y pasa su URL:

```bash
(cd frontend && API_URL=http://127.0.0.1:9 npx next start -p 3004) &
make test-e2e E2E_API_DOWN_URL=http://localhost:3004   # 25 de 25
```

Antes de cualquier test, `tests/e2e/global-setup.ts` comprueba, solo leyendo, que el frontend reenvía a la API de este proyecto y que `DATABASE_URL` tiene sus tablas.
