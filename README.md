Arch Journal Backend

![Go](https://img.shields.io/badge/Go-1.25-00ADD8?style=flat&logo=go)
![Docker](https://img.shields.io/badge/Docker-Multi--Stage-2496ED?style=flat&logo=docker)
![Arch Linux](https://img.shields.io/badge/OS-Arch_Linux-1793D1?style=flat&logo=arch-linux)

Backend-сервис для системы личного журналирования. Реализован на Go, упакован в оптимизированный Docker-контейнер (Multi-stage build).

# Функционал

- *REST API* endpoint для проверки статуса системы.
- *JSON* ответы с динамическими данными.
- *Optimized Docker Image*: Вес образа < 20MB (Alpine Linux).

# Установка и запуск

- Через Docker: 
  Проект можно запустить одной командой, не устанавливая Go локально.

bash
# 1. Сборка образа
docker build -t arch-backend .

# 2. Запуск контейнера (порт 8080)
docker run -p 8080:8080 arch-backend
