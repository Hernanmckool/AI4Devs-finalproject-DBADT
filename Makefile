# Atajos de desarrollo local (SPEC-E2-01). Requiere Docker, Go y Node.js.
# Las variables salen de .env (cp .env.example .env).
-include .env
export

# Puerto del frontend Next.js. Se puede fijar en .env (WEB_PORT=3002) si el 3000 está ocupado.
WEB_PORT ?= 3000

COMPOSE := docker compose
PSQL    := $(COMPOSE) exec -T db psql -v ON_ERROR_STOP=1 -U $(POSTGRES_USER) -d $(POSTGRES_DB)

.PHONY: db-up db-down db-migrate db-rollback db-seed db-reset api web web-prod test-unit test-integration test-e2e

db-up:            ## Arranca PostgreSQL y espera a que esté sano
	$(COMPOSE) up -d --wait db

db-down:          ## Detiene PostgreSQL (conserva el volumen)
	$(COMPOSE) down

db-migrate:       ## Aplica las migraciones *.up.sql en orden
	@for f in $$(ls database/migrations/*.up.sql | sort); do \
		echo "-> $$f"; $(PSQL) -f /$$f || exit 1; done

db-rollback:      ## Revierte las migraciones *.down.sql en orden inverso (DESTRUCTIVO)
	@for f in $$(ls database/migrations/*.down.sql | sort -r); do \
		echo "-> $$f"; $(PSQL) -f /$$f || exit 1; done

db-seed:          ## Carga los datos sintéticos (idempotente)
	@for f in $$(ls database/seeds/*.sql | sort); do \
		echo "-> $$f"; $(PSQL) -f /$$f || exit 1; done

db-reset: db-rollback db-migrate db-seed  ## Base de desarrollo desde cero (DESTRUCTIVO)

api:              ## Arranca la API Go en API_PORT
	cd backend && go run ./cmd/api

web-prod:         ## Build de producción + next start en WEB_PORT. Camino verificado para E2E
	cd frontend && npm run build && npx next start -p $(WEB_PORT)

web:              ## Next.js en modo desarrollo en WEB_PORT; compila cada ruta en la primera visita
	cd frontend && npx next dev -p $(WEB_PORT)

test-unit:        ## Pruebas unitarias Go
	cd backend && go test ./internal/...

test-integration: ## Integración Go + PostgreSQL (recrea la base de TEST_DATABASE_URL)
	cd backend && go test -count=1 -v ./tests/integration/...

test-e2e:         ## Recorrido real en el navegador (requiere db, api y web en marcha)
	cd tests/e2e && npx playwright test
