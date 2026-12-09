# ---- Frontend bauen ----
FROM node:22-alpine AS web
WORKDIR /app
RUN npm i -g pnpm@10
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

# ---- Backend bauen (Frontend ist per go:embed eingebettet) ----
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY --from=web /app/dist ./internal/server/webdist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /aiui ./cmd/aiui

# ---- Final: minimal ----
# Hinweis: Der Container läuft als root. Auf Unraid (Bind-Mount nach
# /mnt/user/appdata, meist root-owns) kann ein Unprivileged-User die
# SQLite-Datei sonst nicht anlegen (SQLITE_CANTOPEN, Fehler 14).
FROM alpine:3.20
RUN mkdir -p /data
COPY --from=build /aiui /usr/local/bin/aiui
ENV AIUI_DATA_DIR=/data PORT=8080
VOLUME /data
EXPOSE 8080
ENTRYPOINT ["aiui"]