# syntax=docker/dockerfile:1
# Immagine unica per api e worker (spec §10.5): binari statici su distroless, utente non root.
# I dizionari sono già dentro (/dict/it.txt, /dict/en.txt): si generano da fonti fissate a un
# commit, quindi ogni build produce gli stessi file. Serve Internet durante la build.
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

# dizionari: stadio a parte con i soli pacchetti che servono a plofdict, così si rigenerano solo
# quando cambia il generatore (non a ogni modifica del server); i file scaricati restano in cache
FROM golang:1.25-alpine AS dict
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd/plofdict ./cmd/plofdict
COPY internal/dict ./internal/dict
COPY internal/game ./internal/game
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/root/.cache/plofdict \
    go run ./cmd/plofdict -out /dict -cache /root/.cache/plofdict && ls -l /dict

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /usr/local/bin/
COPY --from=dict /dict/ /dict/
USER nonroot:nonroot
ENV PLOF_ADDR=:8080 PLOF_DICT_IT=/dict/it.txt PLOF_DICT_EN=/dict/en.txt
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/plof-api"]
