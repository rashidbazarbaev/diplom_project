# Микросервис сбора инвестиционных данных

Микросервис на Go для автоматизированного сбора, обработки и передачи 
инвестиционных данных (биржевые котировки) для анализа с помощью AI.

## Технологический стек

- **Go** — основной язык разработки
- **PostgreSQL** — хранение котировок
- **RabbitMQ** — очередь сообщений
- **Prometheus** — сбор метрик
- **Grafana** — визуализация метрик
- **Docker** — контейнеризация

## Источники данных

- **CryptoCompare** — криптовалюты (BTC, ETH)
- **Finnhub** — акции (AAPL, TSLA, NVDA)
- **OpenRouter AI** — анализ данных (OwlAplha)

## Запуск

### 1. Заполни .env файл

```env
CRYPTOCOMPARE_API_KEY=...
DATABASE_URL=postgres://admin:admin@postgres:5432/invest_db?sslmode=disable
RABBITMQ_URL=amqp://admin:admin@rabbitmq:5672/
QUEUE_NAME=market_data
FINNHUB_API_KEY=...
STOCK_SYMBOLS=AAPL,TSLA,NVDA
OPENROUTER_API_KEY=...
```

### 2. Запусти

```bash
docker compose up --build
```

## REST API

| Метод |             URL           |           Описание         |
|-------|---------------------------|----------------------------|
| GET   | /health                   | Проверка состояния сервиса |
| GET   | /api/v1/quotes?symbol=BTC | Получить котировки из БД   |
| POST  | /api/v1/collect           | Запустить сбор вручную     |
| GET   | /metrics                  | Метрики Prometheus         |

### Примеры запросов

```bash
# Проверка состояния
curl http://localhost:8080/health

# Получить котировки BTC
curl http://localhost:8080/api/v1/quotes?symbol=BTC

# Получить котировки AAPL
curl http://localhost:8080/api/v1/quotes?symbol=AAPL

# Запустить сбор вручную
curl -X POST http://localhost:8080/api/v1/collect
```

## Веб-интерфейсы

|        Сервис       |             URL        | Логин | Пароль |
|---------------------|------------------------|-------|--------|
| RabbitMQ Management | http://localhost:15672 | admin | admin  |
| Prometheus          | http://localhost:9090  |   —   |    —   |
| Grafana             | http://localhost:3000  | admin | secret |

## Метрики Prometheus

|         Метрика         |             Описание           |
|-------------------------|--------------------------------|
| `market_price`          | Текущая цена актива            |
| `collect_success_total` | Количество успешных сборов     |
| `collect_error_total`   | Количество ошибок при сборе    |
| `queue_published_total` | Количество сообщений в очереди |

### Примеры запросов в Prometheus

market_price{symbol="BTC"}
collect_success_total
queue_published_total