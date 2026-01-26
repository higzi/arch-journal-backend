#тяжелый образ с полным Golang
FROM golang:1.25-alpine AS builder
#Создаем директорию внутри контейнера, где будет лежать наш проект
WORKDIR /app
#Копируем зависимости для кэширования
COPY go.mod ./
#Копируем исходный код
COPY . .
#Компиляция
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o myapp ./cmd/server/main.go
#Используем Alpine
FROM alpine:latest

WORKDIR /root/

#Копируем готовый файл из этапа 'builder'
COPY --from=builder /app/myapp .
#Говорим, что порт 8080 открыт
EXPOSE 8080
#Запускаем
CMD ["./myapp"]
