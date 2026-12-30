# Un módulo solo, con identidad simulada. Es para desarrollo, no para producción.
FROM node:24-alpine AS web
WORKDIR /src
COPY package.json package-lock.json tsconfig.json ./
RUN npm ci --no-audit --no-fund
COPY web web
COPY modulos modulos
ARG MOD
RUN MOD="$MOD" npm run build

FROM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY sdk sdk
COPY modulos modulos
ARG MOD
RUN CGO_ENABLED=0 go build -trimpath -o /modulo "./modulos/$MOD/cmd/dev"

# Con dueño propio: un volumen nuevo lo hereda, y así se puede escribir en él.
RUN mkdir /archivos

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=go --chown=nonroot:nonroot /archivos /archivos
COPY --from=go /modulo /modulo
COPY --from=web /src/web/dist /web
ENTRYPOINT ["/modulo"]
