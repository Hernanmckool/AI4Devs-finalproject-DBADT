# Atajos de desarrollo local (SPEC-E2-01). Requiere Docker, Go y Node.js.
# Las variables salen de .env (cp .env.example .env).
-include .env
export

# Variables obligatorias, sin valores supuestos: un puerto por defecto podría ser
# el servicio de otro proyecto. $(call require,VAR) detiene make con un mensaje claro.
require = $(if $(strip $($(1))),,$(error Falta $(1). Copia .env.example a .env (cp .env.example .env) y complétalo))
# No se exporta: con `export` global, make la expandiría sin argumentos en cada receta.
unexport require

COMPOSE := docker compose
PSQL    := $(COMPOSE) exec -T db psql -v ON_ERROR_STOP=1 -U $(POSTGRES_USER) -d $(POSTGRES_DB)

.PHONY: db-up db-down db-migrate db-rollback db-seed db-reset api admin-create web web-prod test-unit test-integration test-e2e \
        directory-import directory-review directory-promote directory-report directory-load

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

api:              ## Arranca la API Go en API_PORT (exige AUTH_SECRET, D-EF-15)
	$(call require,DATABASE_URL)$(call require,API_PORT)$(call require,AUTH_SECRET)
	cd backend && go run ./cmd/api

admin-create:     ## Crea la cuenta ADMIN con ADMIN_NAME, ADMIN_EMAIL y ADMIN_PASSWORD de .env
	$(call require,DATABASE_URL)$(call require,ADMIN_EMAIL)$(call require,ADMIN_PASSWORD)
	cd backend && go run ./cmd/create-admin

# Directorio de alojamientos reales (SPEC-EF-04 §5.3). SIMULAN por defecto; APPLY=1 confirma.
DIRECTORY := cd backend && go run ./cmd/accommodations-directory
APPLY_FLAG = $(if $(filter 1,$(APPLY)),-apply,)
CANDIDATES_CSV   ?= ../database/data/accommodation-candidates.csv
VERIFICATION_CSV ?= ../database/data/accommodation-verification.csv

directory-import: ## Importa candidatos (CANDIDATES_CSV). Simula salvo APPLY=1
	$(call require,DATABASE_URL)
	$(DIRECTORY) import -file $(CANDIDATES_CSV) $(APPLY_FLAG)

directory-review: ## Aplica el registro de verificación (VERIFICATION_CSV). Simula salvo APPLY=1
	$(call require,DATABASE_URL)
	$(DIRECTORY) review -file $(VERIFICATION_CSV) $(APPLY_FLAG)

directory-promote: ## Publica los VERIFICADO como DIRECTORIO. Simula salvo APPLY=1
	$(call require,DATABASE_URL)
	$(DIRECTORY) promote $(APPLY_FLAG)

directory-report: ## Resumen de candidatos y verificaciones por vencer (solo lectura)
	$(call require,DATABASE_URL)
	$(DIRECTORY) report

directory-load: directory-import directory-review directory-promote ## Los tres pasos con APPLY=1 (en simulación, review no ve lo importado)

web-prod:         ## Build de producción + next start en WEB_PORT. Camino verificado para E2E
	$(call require,API_URL)$(call require,WEB_PORT)
	cd frontend && npm run build && npx next start -p $(WEB_PORT)

web:              ## Next.js en modo desarrollo en WEB_PORT; compila cada ruta en la primera visita
	$(call require,API_URL)$(call require,WEB_PORT)
	cd frontend && npx next dev -p $(WEB_PORT)

test-unit:        ## Pruebas unitarias Go
	cd backend && go test ./internal/...

test-integration: ## Integración Go + PostgreSQL (recrea la base de TEST_DATABASE_URL)
	cd backend && go test -count=1 -v ./tests/integration/...

test-e2e:         ## Recorrido real en el navegador (requiere db, api y web en marcha)
	$(if $(strip $(WEB_URL)$(WEB_PORT)),,$(error Falta WEB_PORT o WEB_URL. Copia .env.example a .env))$(call require,DATABASE_URL)
	cd tests/e2e && npx playwright test
