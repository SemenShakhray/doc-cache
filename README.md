# Кеширующий веб-сервер

Реализовать высоконагруженный HTTP-сервер на Go для хранения и раздачи электронных документов с поддержкой:
    - авторизации и регистрации пользователей;
    - загрузки/удаления документов;
    - кэширования GET/HEAD-запросов;
    - разграничения доступа к документам;
    - масштабируемости и простоты расширения.

## Клонирование
```
git clone https://github.com/SemenShakhray/doc-cache
cd doc-caсhe
```

## Создание env-файла
Должен быть в корне проекта с название .env

Пример:
```
# config
CONFIG_PATH=.env
UPLOAD_DIR=uploads //если меняете, то также необходимо изменить в сервисе app в docker-compose.yaml в  volumes
DOWNLOAD_DIR=downloads //если меняете, то также необходимо изменить в сервисе app в docker-compose.yaml в  volumes

# migrations
MIGRATION_DIR=./migrations
MIGRATION_DSN="host=${DB_HOST} port=${DB_PORT} dbname=${DB_NAME} user=${DB_USER} password=${DB_PASSWORD} sslmode=disable"

# database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=documents

# server
SERVER_HOST=0.0.0.0
SERVER_PORT=8085
SERVER_TIMEOUT=5s
SERVER_IDDLE_TIMEOUT=60s

# auth
AUTH_ADMIN_TOKEN=my-secret-admin-token
TOKEN_SECRET=my-secret-key
TOKEN_TTL=1h

# redis (cache)
REDIS_HOST=redis
REDIS_PORT=6379
CACHE_TTL=300s
```

### Запуск
```
docker-compose up
```
