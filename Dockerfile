# Stage 1: build environment
FROM golang:1.26-alpine AS builder

# Устанавливаем необходимые пакеты
RUN apk add --no-cache git bash

# Устанавливаем air
RUN go install github.com/air-verse/air@latest

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Создаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum, чтобы закешировать зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Создаем tmp директорию, чтобы air мог туда собирать бинарь
RUN mkdir -p tmp

# Stage 2: runtime
FROM golang:1.26-alpine

WORKDIR /app

# Устанавливаем bash и копируем air
RUN apk add --no-cache bash

# Копируем air из builder
COPY --from=builder /go/bin/air /usr/local/bin/air

COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Копируем код
COPY --from=builder /app /app

# Создаем tmp
RUN mkdir -p tmp

# Порт приложения
EXPOSE 80

# Точка входа для dev режима
CMD ["air", "-c", ".air.toml"]