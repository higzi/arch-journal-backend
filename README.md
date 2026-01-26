# Arch Journal Backend

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat&logo=go)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791?style=flat&logo=postgresql)
![Arch Linux](https://img.shields.io/badge/OS-Arch_Linux-1793D1?style=flat&logo=arch-linux)

Backend-сервис для системы личного журналирования.
Реализован на **Go**, использует **PostgreSQL** для хранения данных и **Docker Compose** для оркестрации.

##  Архитектура
Проект состоит из двух контейнеров:
1. **App**: Go-сервис (REST API).
2. **DB**: PostgreSQL 15 (Alpine).

Данные базы сохраняются в Docker Volume (`pg_data`), поэтому записи переживают перезагрузку контейнеров.

##  Установка и запуск

Вам не нужно устанавливать Go или Postgres локально. Нужен только Docker.

```bash
# Запуск всего стека (Приложение + БД)
docker compose up --build
