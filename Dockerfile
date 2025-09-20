# Этап 1: Сборка приложения
FROM golang:1.24-alpine AS builder

# Устанавливаем зависимости для сборки
RUN apk add --no-cache gcc musl-dev

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем файлы модулей и скачиваем зависимости
COPY src/go.mod src/go.sum ./
RUN go mod download

# Копируем исходный код
COPY src/ ./

# Компилируем приложение
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o microservice

# Этап 2: Финальный образ
FROM alpine:latest

# Создаем непривилегированного пользователя для безопасности
RUN adduser -D -g '' appuser

# Копируем скомпилированный бинарник из этапа сборки
COPY --from=builder --chown=appuser:appuser /app/microservice /app/

# Устанавливаем рабочую директорию
WORKDIR /app

# Переключаемся на непривилегированного пользователя
USER appuser

# Открываем порт, который слушает приложение
EXPOSE 8080

# Команда для запуска приложения
CMD ["./microservice"]