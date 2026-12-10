# syntax=docker/dockerfile:1
# Immagine unica per api e worker (spec §10.5): binari statici su distroless, utente non root.
#
#   docker build -t plof-backend .
#   docker run plof-backend                 → server API (plof-api)
#   docker run plof-backend -migrate        → applica le migrazioni ed esce
#   docker run --entrypoint plof-worker plof-backend

FROM golang:1.25-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/plof-api ./cmd/api && \
    go build -trimpath -ldflags="-s -w" -o /out/plof-worker ./cmd/worker

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /usr/local/bin/
USER nonroot:nonroot
ENV PLOF_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/plof-api"]
