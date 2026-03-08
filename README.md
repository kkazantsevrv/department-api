# API Организационной структуры

REST API для управления организационной структурой компании с поддержкой древовидных связей.

## ⚙️ Стек технологий
* [cite_start]**Go 1.24** (stdlib `net/http` роутинг) [cite: 26]
* [cite_start]**PostgreSQL 15** (с поддержкой `UNIQUE NULLS NOT DISTINCT`) [cite: 27]
* [cite_start]**GORM** (ORM) [cite: 26]
* [cite_start]**Goose** (миграции) [cite: 27]
* [cite_start]**Docker & Docker Compose** [cite: 27]

## [cite_start] Запуск проекта (Инструкция) [cite: 29]

1. Убедитесь, что у вас установлены Docker и Docker Compose.
2. Склонируйте репозиторий.
3. Выполните команду в корне проекта:
   ```bash
   docker-compose up --build