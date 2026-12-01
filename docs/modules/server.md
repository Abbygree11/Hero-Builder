# HB-012D2 — запуск HTTP-сервера

Статус: точка входа cmd/herobuilder и сборка маршрутов добавлены, CI ожидается. Не считать сервер развернутым или Google login проверенным.

## Конфигурация

| Переменная | Значение |
| --- | --- |
| HB_ADDR | По умолчанию 127.0.0.1:8080; только числовой loopback IPv4/IPv6 и порт 1..65535 |
| HB_ORIGIN | Обязательный origin браузера без пути и завершающего слеша |
| HB_DATABASE_DSN | Обязательный DSN PostgreSQL |
| HB_GOOGLE_CLIENT_ID | Обязательный OAuth client ID |
| HB_GOOGLE_CLIENT_SECRET | Обязательный OAuth secret |
| HB_DEVELOPMENT | false по умолчанию, true явно разрешает HTTP только на loopback origin с совпадающим портом |

Команда запуска: `go run ./cmd/herobuilder` после задания переменных через безопасное окружение. Не хранить секреты в Git или истории команд. Для локального HTTP использовать отдельную Google OAuth конфигурацию с callback, например http://localhost:8080/auth/callback. Вход без Google не подменяется фиктивным владельцем; будущий offline-режим отдельный. HTTPS origin подразумевает TLS reverse proxy на том же хосте, передающий точный Host; сам процесс всегда слушает loopback и не завершает TLS. Не открывать внешний proxy до выполнения production требований.

Startup: проверить конфигурацию, открыть пул PostgreSQL, ping, применить известные миграции, инициализировать Google discovery, собрать AuthHTTP и CharacterHTTP; при ошибке не стартовать слушатель, не печатать секреты или ошибки upstream. 30 секунд общий startup deadline. Пул до 10 соединений, 5 idle, lifetime 30 минут. Маршруты /auth/* и /api/v1/characters защищены прежними механизмами. GET /healthz — liveness 204 независимо от БД; GET /readyz — ping БД с deadline 2 секунды, 204 или 503; это не проверка доступности Google. GET / — текстовая заглушка будущего UI. Все запросы требуют Host из настроенного origin; forwarded headers не используются. Нет access logging. Стандартный server error log отключен до разработки редактируемой диагностики.

Таймауты read header 5s/read 15s/write 35s/idle 60s, request context 25s, header limit 32 KiB. Context deadline отменяет операции, но не гарантирует принудительное завершение произвольного обработчика. SIGINT/SIGTERM — graceful shutdown до 30s, затем Close; пул закрывается после завершения. Локальная полная проверка не выполнена, CI проверяет unit config tests и сборку/интеграционный тест HTTP с PostgreSQL. Реальный процесс с внешним Google и браузером еще не проверен. Rate limits, очистка сессий, квоты, наблюдаемость, раздельные роли и миграции в production, HTTPS/proxy, backups и live login остаются условиями публичного запуска.

Следующий HB-013: разделить первый адаптивный интерфейс на малые шаги; для полноценного листа понадобятся дополнительные серверные операции (листинг персонажей, создание начального документа, производные DTO, отдых/броски). Не выдавать текущее API за полное продуктовое покрытие.

2026-12-02: local development packaging added, see [local desktop Compose](../development/local-desktop.md). Original loopback bind and exact Host/Origin checks retained using shared gateway namespace. Dedicated persistent dev DB, no published DB port; existing Google OIDC credentials required, no auth bypass. Starter preview enabled, not production.
