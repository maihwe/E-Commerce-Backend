FROM golang:1.26.0-bookworm AS build
ENV CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/server . \
 && go build -trimpath -ldflags="-s -w" -o /out/migrate ./database/migrate \
 && go build -trimpath -ldflags="-s -w" -o /out/promote ./database/promote

FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --create-home app
WORKDIR /app
COPY --from=build /out/ ./
COPY pictures/ ./pictures/
ENV APP_ENV=production PAYMENTS_ENABLED=false PORT=10000 PICTURES_DIR=/app/pictures
USER app
EXPOSE 10000
CMD ["/app/server"]
