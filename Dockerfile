FROM node:22-bookworm-slim AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY src ./src
COPY templates ./templates
RUN mkdir -p public/assets/css \
  && npx @tailwindcss/cli -i src/css/tailwind.css -o public/assets/css/global.css --minify

FROM golang:1.27.3-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/public/assets/css/global.css ./public/assets/css/global.css
RUN go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate \
  && CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM debian:bookworm-slim AS runtime
RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates curl \
  && rm -rf /var/lib/apt/lists/* \
  && groupadd --system app \
  && useradd --system --gid app --home-dir /app app \
  && mkdir -p /app/data \
  && chown -R app:app /app
WORKDIR /app
COPY --from=build --chown=app:app /out/server /usr/local/bin/server
ENV HTTP_ADDR=:8080
EXPOSE 8080
USER app:app
ENTRYPOINT ["/usr/local/bin/server"]
