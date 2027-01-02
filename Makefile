# Uso: make ayuda
SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c
MODULOS := $(notdir $(patsubst %/modulo.yaml,%,$(filter-out modulos/_plantilla/%,$(wildcard modulos/*/modulo.yaml))))
PRUEBAS := docker compose --env-file .env.test -p plataforma-pruebas
GITLEAKS := zricethezav/gitleaks:v8.30.1

.PHONY: ayuda dev plataforma catalogo super-admin reiniciar nuevo modulos empresa tipos verificar comun modulo plataforma-pruebas bd-pruebas plantilla secretos docker despliegue paquete

ayuda: ## Muestra los comandos
	@grep -hE '^[a-z-]+:.*##' $(MAKEFILE_LIST) | sed -E 's/:.*## /\t/' | expand -t 14

dev: exigir-mod .env node_modules/.listo ## Levanta un módulo solo, con recarga: make dev MOD=productos
	@docker compose up -d --wait bd
	@set -a; . ./.env; set +a; trap 'kill 0' EXIT; \
	go run ./modulos/$(MOD)/cmd/dev & MOD=$(MOD) npm run -s dev & wait -n

plataforma: .env node_modules/.listo ## Levanta la plataforma con login en http://localhost:5173
	@docker compose up -d --wait bd correo "$$(sed -n 's/^IDENTIDAD=//p' .env)"
	@set -a; . ./.env; set +a; trap 'kill 0' EXIT; \
	go build -o bin/plataforma ./cmd/plataforma && bin/plataforma preparar; \
	bin/plataforma servir & npm run -s dev & wait -n

catalogo: node_modules/.listo ## Muestra todos los componentes en http://127.0.0.1:5173
	@CATALOGO=1 npm run -s dev

super-admin: .env ## Invita a un super admin: make super-admin CORREO=ana@ejemplo.test
	@set -a; . ./.env; set +a; go run ./cmd/plataforma super-admin "$(CORREO)"

empresa: .env ## Crea una empresa: make empresa SLUG=andina NOMBRE="Comercial Andina" CORREO=ana@ejemplo.test
	@set -a; . ./.env; set +a; go run ./cmd/plataforma empresa "$(SLUG)" "$(NOMBRE)" "$(CORREO)" $(or $(MOD),$(MODULOS))

reiniciar: .env ## Borra la base de desarrollo, con todos sus datos
	docker compose down -v

nuevo: exigir-mod ## Crea un módulo desde la plantilla: make nuevo MOD=dental
	@go run ./herramientas/nuevo $(MOD)
	@go run ./herramientas/tipos $(MOD)

modulos: ## Registra en la plataforma los módulos de modulos/
	@go run ./herramientas/modulos

tipos: exigir-mod ## Genera los tipos de las pantallas desde dominio/: make tipos MOD=productos
	@go run ./herramientas/tipos $(MOD)

verificar: ## Todas las pruebas, como en CI. Con MOD=<id>, solo las de un módulo
ifdef MOD
	@$(MAKE) --no-print-directory modulo pantallas
else
	@$(MAKE) --no-print-directory comun $(MODULOS:%=modulo-%) plataforma-pruebas pantallas plantilla
endif
	@echo "Verificación completa, sin fallos."

comun: bd-pruebas
	@go run ./herramientas/modulos -comprobar
	@test -z "$$(gofmt -l .)" || { echo "Falta formato, ejecuta gofmt -w en:"; gofmt -l .; exit 1; }
	@go vet ./...
	@go test ./sdk/... | { grep -v 'no test files' || true; }

# Ingresos completos contra los dos proveedores de identidad.
plataforma-pruebas: node_modules/.listo
	@$(PRUEBAS) up -d --wait bd rauthy keycloak correo 2>/dev/null || $(PRUEBAS) up -d --wait bd rauthy keycloak correo
	@go test ./plataforma/... ./cmd/... | { grep -v 'no test files' || true; }
	@PROBAR_IDENTIDAD=keycloak go test ./plataforma
	@npm run -s build -- --logLevel warn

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
	@node --test --test-reporter=dot 'web/**/*.test.ts' 'modulos/*/ui/*.test.ts'
	@CATALOGO=1 npm run -s build -- --logLevel warn

# Comprueba que un módulo recién creado pasa la verificación.
plantilla:
	@trap 'rm -rf modulos/zz_plantilla' EXIT; rm -rf modulos/zz_plantilla; \
	$(MAKE) --no-print-directory nuevo MOD=zz_plantilla >/dev/null; \
	$(MAKE) --no-print-directory modulo pantallas MOD=zz_plantilla

bd-pruebas:
	@$(PRUEBAS) up -d --wait bd 2>/dev/null || $(PRUEBAS) up -d --wait bd

secretos: ## Busca claves subidas por error en todo el historial
	@docker run --rm -v "$(CURDIR):/repo:ro" $(GITLEAKS) git /repo --no-banner --redact

despliegue: ## Revisa los archivos de producción, sin levantar nada
	@for f in infra/produccion/*.sh; do bash -n $$f; done
	@tmp=$$(mktemp -d); trap 'rm -rf "$$tmp"' EXIT; cp -r infra "$$tmp/"; cd "$$tmp/infra/produccion"; rm -f .env; \
	./crear-env.sh ejemplo.com >/dev/null; sed -i -E 's/^(SMTP_[A-Z]+)=$$/\1=x/' .env; docker compose config -q; \
	docker run --rm -e DOMINIO=ejemplo.com -v "$$PWD/Caddyfile:/etc/caddy/Caddyfile:ro" caddy:2-alpine \
	caddy validate --config /etc/caddy/Caddyfile >/dev/null 2>&1
	@infra/probar-proxy.sh

paquete: ## Prueba que el servidor se instala y actualiza desde la imagen, sin código
	@infra/probar-paquete.sh

docker: exigir-mod ## Construye la imagen de un módulo solo
	docker build -f infra/modulo.Dockerfile --build-arg MOD=$(MOD) -t plataforma-modulo-$(MOD) .

.PHONY: exigir-mod
exigir-mod:
	@test -n "$(MOD)" || { echo "Indica el módulo, por ejemplo MOD=productos"; exit 1; }

.env:
	@cp .env.example .env && echo "Se creó .env a partir de .env.example"

node_modules/.listo: package-lock.json
	@npm ci --no-audit --no-fund --silent && touch $@
