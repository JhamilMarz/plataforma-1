# Uso: make ayuda
SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
MODULOS := $(notdir $(patsubst %/modulo.yaml,%,$(filter-out modulos/_plantilla/%,$(wildcard modulos/*/modulo.yaml))))
PRUEBAS := docker compose --env-file .env.test -p plataforma-pruebas
GITLEAKS := zricethezav/gitleaks:v8.30.1

.PHONY: ayuda dev reiniciar nuevo tipos verificar comun modulo bd-pruebas plantilla secretos docker

ayuda: ## Muestra los comandos
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 14

dev: exigir-mod .env node_modules/.listo ## Levanta un módulo solo, con recarga: make dev MOD=productos
	@docker compose up -d --wait bd
	@set -a; . ./.env; set +a; trap 'kill 0' EXIT; \
	go run ./modulos/$(MOD)/cmd/dev & MOD=$(MOD) npm run -s dev & wait -n

reiniciar: .env ## Borra la base de desarrollo, con todos sus datos
	docker compose down -v

nuevo: exigir-mod ## Crea un módulo desde la plantilla: make nuevo MOD=dental
	@go run ./herramientas/nuevo $(MOD)
	@go run ./herramientas/tipos $(MOD)

tipos: exigir-mod ## Genera los tipos de las pantallas desde dominio/: make tipos MOD=productos
	@go run ./herramientas/tipos $(MOD)

verificar: ## Todas las pruebas, como en CI. Con MOD=<id>, solo las de un módulo
ifdef MOD
	@$(MAKE) --no-print-directory modulo pantallas
else
	@$(MAKE) --no-print-directory comun $(MODULOS:%=modulo-%) pantallas plantilla
endif
	@echo "Verificación completa, sin fallos."

comun: bd-pruebas
	@test -z "$$(gofmt -l .)" || { echo "Falta formato, ejecuta gofmt -w en:"; gofmt -l .; exit 1; }
	@go vet ./...
	@go test ./sdk/... | { grep -v 'no test files' || true; }

modulo-%:
	@$(MAKE) --no-print-directory modulo MOD=$*

modulo: exigir-mod bd-pruebas node_modules/.listo
	@go vet ./modulos/$(MOD)/...
	@go run ./herramientas/tipos -comprobar $(MOD)
	@go test ./modulos/$(MOD)/... | { grep -v 'no test files' || true; }
	@MOD=$(MOD) npm run -s build -- --logLevel warn

.PHONY: pantallas
pantallas: node_modules/.listo
	@MOD=_plantilla npm run -s check

# Comprueba que un módulo recién creado pasa la verificación.
plantilla:
	@trap 'rm -rf modulos/zz_plantilla' EXIT; rm -rf modulos/zz_plantilla; \
	$(MAKE) --no-print-directory nuevo MOD=zz_plantilla >/dev/null; \
	$(MAKE) --no-print-directory modulo pantallas MOD=zz_plantilla

bd-pruebas:
	@$(PRUEBAS) up -d --wait bd 2>/dev/null || $(PRUEBAS) up -d --wait bd

secretos: ## Busca claves subidas por error en todo el historial
	@docker run --rm -v "$(CURDIR):/repo:ro" $(GITLEAKS) git /repo --no-banner --redact

docker: exigir-mod ## Construye la imagen de un módulo solo
	docker build -f infra/modulo.Dockerfile --build-arg MOD=$(MOD) -t plataforma-modulo-$(MOD) .

.PHONY: exigir-mod
exigir-mod:
	@test -n "$(MOD)" || { echo "Indica el módulo, por ejemplo MOD=productos"; exit 1; }

.env:
	@cp .env.example .env && echo "Se creó .env a partir de .env.example"

node_modules/.listo: package-lock.json
	@npm ci --no-audit --no-fund --silent && touch $@
