# La plataforma con todos sus módulos.
FROM node:24-alpine AS web
WORKDIR /src
COPY package.json package-lock.json tsconfig.json ./
RUN npm ci --no-audit --no-fund
COPY web web
COPY modulos modulos
RUN npm run build

FROM golang:1.27-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY sdk sdk
COPY modulos modulos
COPY plataforma plataforma
COPY cmd cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags=-s -o /plataforma ./cmd/plataforma

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=go /plataforma /plataforma
COPY --from=web /src/web/dist /web
ENTRYPOINT ["/plataforma"]
