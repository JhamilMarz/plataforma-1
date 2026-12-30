# La plataforma con todos sus módulos. Compila en la máquina que construye y
# sirve para amd64 y arm64.
FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /src
COPY package.json package-lock.json tsconfig.json ./
RUN npm ci --no-audit --no-fund
COPY web web
COPY modulos modulos
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY sdk sdk
COPY modulos modulos
COPY plataforma plataforma
COPY cmd cmd
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags=-s -o /plataforma ./cmd/plataforma

# Con dueño propio: un volumen nuevo lo hereda, y así se puede escribir en él.
RUN mkdir /archivos

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=go --chown=nonroot:nonroot /archivos /archivos
COPY --from=go /plataforma /plataforma
COPY --from=web /src/web/dist /web
ENTRYPOINT ["/plataforma"]
