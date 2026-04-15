# -- Stage 1: Builder
# Precisamos do alpine com build-base GCC pois mattn/go-sqlite3 requer CGO=1
FROM golang:1.22-alpine AS builder

# Instala dependencias para compilação CGO nativo do SQLite
RUN apk add --no-cache gcc libc-dev build-base

WORKDIR /build

# Otimiza o cache das camadas docker rodando dependencias isoladamente
COPY go.mod go.sum* ./
RUN go mod download || true

# Copia e monta o código
COPY . .

# Roda tidy DEPOIS de copiar os .go files
RUN go mod tidy

# Compila o binário estático e de extrema densidade (cortando debug infos desnecessárias)
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -a -installsuffix cgo -o lerss ./cmd/lerss

# -- Stage 2: Runtime
FROM alpine:3.19

# Precisamos do pacote padrão de timezone para logs baterem corretamente via env TZ
RUN apk add --no-cache tzdata ca-certificates

WORKDIR /app

# Criamos a base de volumes local p/ assegurar leitura do owner base
RUN mkdir -p /app/data /app/data/media

# Injeta todo resquício operacional do build stage (e deixa o GCCC pesadão pra tras)
COPY --from=builder /build/lerss /app/lerss
COPY --from=builder /build/migrations /app/migrations
COPY --from=builder /build/ui /app/ui
COPY --from=builder /build/img /app/img

EXPOSE 8080

ENV APP_ENV=production
ENV APP_PORT=8080
ENV SQLITE_PATH="/app/data/lerss.db"
ENV MEDIA_ROOT="/app/data"

# Startup Automático
# O binario validará a si mesmo, realizará migrate e ativará a thread do scheduler
CMD ["/app/lerss"]
