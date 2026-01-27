#тяжелый образ с полным Golang
FROM golang:1.25-alpine AS builder
WORKDIR /app
#Кэш зависимостей
COPY go.mod go.sum ./
RUN go mod download
#Копируем только исходники
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
#Компиляция
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o myapp ./cmd/app/main.go


#Используем Alpine
FROM alpine:3.19
WORKDIR /app
# Непривилегированный пользователь
RUN adduser -D -g '' appuser
USER appuser
# Копируем бинарник
COPY --from=builder /app/myapp .
#Говорим, что порт 8080 открыт
EXPOSE 8080
#Запуск
CMD ["./myapp"]

