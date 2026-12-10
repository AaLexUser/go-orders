# Backend-сервис заказов

HTTP REST API на Go для создания заказов, чтения заказов и управления их статусами. Данные хранятся в памяти приложения. Исходная формулировка задания вынесена в [assignment.md](assignment.md).

## Архитектура

Запрос проходит через слои `handler`, `service` и `repository`, связанные через интерфейсы и конструкторы.

```text
cmd/api/                     Точка входа и запуск HTTP-сервера
internal/order/              Доменная модель, переходы статусов, ошибки и интерфейс Repository
internal/repository/memory/  In-memory-хранилище заказов
internal/service/            Бизнес-логика и модульные table-driven тесты
internal/handler/            Маршрутизатор chi, обработчики, логирование (slog) и recovery middleware
docs/                        Сгенерированная спецификация Swagger (OpenAPI)
```

## Бизнес-правила

Заказ должен содержать хотя бы одну позицию. У каждой позиции проверяются непустое поле `name`, `quantity > 0` и `price > 0` (в минимальных денежных единицах). Итоговая сумма `total_price` равна сумме `price * quantity` по всем позициям.

Новый заказ получает статус `new` и первую запись в истории. Допустимые переходы статусов:

- `new` -> `processing`, `cancelled`
- `processing` -> `completed`, `cancelled`

Статусы `completed` и `cancelled` являются конечными.

## HTTP API

| Метод | Путь                          | Назначение                   | Код |
| ----- | ----------------------------- | ---------------------------- | --- |
| GET   | `/health`                     | Проверка доступности сервиса | 200 |
| POST  | `/api/v1/orders`              | Создание заказа              | 201 |
| GET   | `/api/v1/orders`              | Список заказов               | 200 |
| GET   | `/api/v1/orders/{id}`         | Заказ по ID                  | 200 |
| PATCH | `/api/v1/orders/{id}/status`  | Изменение статуса            | 200 |
| GET   | `/api/v1/orders/{id}/history` | История статусов             | 200 |
| GET   | `/swagger/index.html`         | Документация Swagger UI      | 200 |

Все ошибки возвращаются в едином JSON-формате без утечки внутренних деталей:

```json
{
	"error": "status transition is not allowed",
	"code": "INVALID_STATUS_TRANSITION"
}
```

Коды ответов при ошибках: `400` для некорректного JSON, ID, статуса или данных заказа, `404` если заказ не найден, `409` при недопустимом переходе статуса, `500` при внутренней ошибке или панике.

## Логирование и middleware

`requestLoggingMiddleware` присваивает запросу `request_id` и записывает через `log/slog` поля `method`, `path`, `status`, `duration` и `request_id`. `recoveryMiddleware` перехватывает паники, пишет их в лог и возвращает JSON-ответ со статусом `500`.

## Swagger

После запуска сервера откройте [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html). Для перегенерации спецификации в `docs/` выполните:

```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs
```

## Запуск и проверка

Требуется Go 1.22 или выше. По умолчанию сервер слушает `:8080`, адрес переопределяется переменной `HTTP_ADDR`.

```bash
go run ./cmd/api
```

Пример создания заказа:

```bash
curl -X POST http://localhost:8080/api/v1/orders \
	-H "Content-Type: application/json" \
	-d '{"items":[{"name":"Keyboard","quantity":1,"price":500000}]}'
```

Команды проверки проекта:

```bash
go test ./...
go test ./internal/service/... -cover
go vet ./...
go build ./...
```
