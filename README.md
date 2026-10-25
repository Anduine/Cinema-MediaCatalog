# Cinema Platform - Media Catalog Service

Мікросервіс на Go, що відповідає за управління медіа-контентом (фільми, серіали), генерацію посилань для завантаження відео та взаємодію з S3-сумісним сховищем (MinIO).

## 🚀 Технологічний стек

- **Мова:** Go 1.24
- **База даних:** PostgreSQL
- **Об'єктне сховище:** MinIO (S3 API)
- **Брокер повідомлень:** RabbitMQ
- **Роутинг:** Chi
- **Логування:** `log/slog`

## ✨ Основні функції

- Каталог картин, з пагінацією, та фільтрами.
- CRUD операції для медіа, жанрів, сезонів, серій та перекладів (озвучок).
- Архітектурний поділ на фільми (повнометражні) та серіали.
- Безпечна генерація Presigned URL для прямого завантаження важких відеофайлів з фронтенду в MinIO (минаючи бекенд).
- Фонове (асинхронне) очищення HLS-сегментів (`.ts` та `.m3u8`) при видаленні потоків з бази даних.
- Збереження прогресу перегляду користувачів.

## 🛠 Локальний запуск

### Вимоги

- Go 1.24
- Піднята інфраструктура через репозиторій `cinema-infra` (Postgres + MinIO + RabbitMQ).

### Встановлення

1. Клонуйте репозиторій:

```bash
 git clone [https://github.com/***/cinema-media-catalog.git](https://github.com/***/cinema-media-catalog.git)
 cd cinema-media-catalog
```

2. Завантажте Go-модулі:

```bash
go mod download
```

3. Створіть файл .env, або використовуйте docker-compose для встановлення env змінних:

```
PORT=8080
TIMEOUT=5
API_GATEWAY_URL=localhost:8080
DB_HOST=localhost
DB_NAME=cinema_db
DB_USER=user
DB_PASSWORD=password
S3_PUBLIC_URL=https://localstorageurl.com
S3_URL=localhost:9000
S3_ACCESS_KEY_ID=access_key
S3_SECRET_ACCESS_KEY=secret_key
S3_PUBLIC_BUCKET=public-media
S3_PRIVATE_BUCKET=private-media
RABBITMQ_URL=https://localrabbitmq.com
RABBITMQ_USER=user
RABBITMQ_PASSWORD=password
SECRET_JWT_KEY=secret_jwt
```

4. Запустіть сервіс:

```bash
go run cmd/app/main.go
```

## 📁 Структура проєкту

Проєкт побудований за принципами чистої архітектури (Clean Architecture / Deep Coding) та DDD:

- cmd/ — точки входу в додаток.
- internal/app — збір усіх залежностей, та запуск.
- internal/delivery/rest/ — http-контролери запитів.
- internal/service/ — бізнес-логіка (робота з медіа, жанрами та іншим).
- internal/repository/ — робота з PostgreSQL та виконання складних SQL-запитів.
- internal/server — створення роутера, та запуск http-сервера.
- internal/domain — структури для роботи з базою даних, запитів, відповідей, помилками та іншим.
- internal/config — пакет для завантаження конфігів.
- pkg/storage/ — пакети для роботи з об'єктним сховищем (MinIO), брокером повідомлень (RabbitMQ) та інші.
