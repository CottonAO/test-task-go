# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`


## Периодические задачи

Добавлена возможность создавать шаблоны повторяющихся задач. При создании задачи можно указать тип повторения и его параметры. Система автоматически сгенерирует дочерние задачи на будущие даты согласно расписанию.

### Поддерживаемые типы повторения:

- Ежедневные (daily) – каждый n‑й день (параметр interval).

- Ежемесячные (monthly) – на определённое число месяца (day_of_month от 1 до 30).

- Конкретные даты (specific_dates) – только на указанные даты (dates).

- Чётные/нечётные дни (odd_even) – только по чётным или нечётным числам месяца (type: "odd" или "even").

- Дополнительные поля в запросе:

- recurrence_type – тип повторения.

- ecurrence_pattern – JSON‑строка с параметрами повторения.

- recurrence_limit (опционально) – количество создаваемых дочерних задач. По умолчанию 30 (игнорируется для specific_dates – создаются все указанные будущие даты).

### Пример создания ежедневной задачи с лимитом 10:
```text
POST /api/v1/tasks
{
  "title": "Ежедневный обзвон",
  "description": "Обзвонить пациентов",
  "status": "new",
  "recurrence_type": "daily",
  "recurrence_pattern": "{\"interval\":1}",
  "recurrence_limit": 10
}
```
### Поведение при обновлении
При изменении правил повторения будущие незавершённые дочерние задачи удаляются и пересоздаются по новым правилам.