# HB-012D1 — защищенные HTTP endpoints персонажей

Статус: код и тесты опубликованы, CI ожидается. Не является запущенным сервером. HB-012C1B завершен, PR #33 влит после успешного CI; параллельный PR #34 закрыт без слияния как дублирующий HTTP слой.

Все маршруты регистрируются только с AuthHTTP.Require, owner определяется из серверной сессии, мутации требуют точного Origin. POST /api/v1/characters принимает {operationId,document}, где document — существующий character wire v1. GET /api/v1/characters/{id} читает текущую запись. POST /api/v1/characters/{id}/commands принимает operationId, expectedRevision (десятичная строка), version (1), rules, kind, value (десятичная строка), poolId только для ресурсных команд. Четыре существующих команды, без новых игровых правил. Возвращается JSON {revision,document}, revision — строка; 200 для создания и повтора, повтор возвращает исходную квитанцию. 409 revision_conflict с currentRevision; 409 operation_reuse/character_exists, 404 not_found, 400 invalid_request, 413 body_too_large, 415 unsupported_media_type, 503 service_unavailable; auth middleware возвращает собственные ошибки. Ошибки без внутренних данных.

Рабочие решения: URL-safe ID персонажа (ASCII буквы/цифры/дефис/подчеркивание, 1..256), operation/pool ID по существующей доменной проверке. JSON-only, лимиты 4 MiB + 4096 для create, 16 KiB для команд; неизвестные/дублированные ключи, null, неканонические int64, невалидные UTF-8/экранированные суррогаты и U+0000 отклоняются на входе. Вложенный документ дополнительно валидируется прежним строгим wire codec. Никаких клиентских owner IDs. Результат после успешной записи может не доставиться при сетевой ошибке; повтор с тем же operationId не выполняет действие повторно.

Тесты строгого JSON и точных чисел, интеграционный тест с PostgreSQL и двумя настоящими серверными сессиями (fake OIDC identity), проверка CSRF, изоляции, повтора, конфликта, лимита тела. Локальные тесты не запускались, требуется CI. Производные расчетные снимки, листинг/удаление персонажей, server main, конфигурация БД/OIDC и эксплуатационные ограничения остаются отдельными задачами. Следующий HB-012D2: запуск сервера с конфигурацией, миграцией и таймаутами, проверка безопасного bind; до публичного деплоя необходимы ограничения auth, TLS/proxy и живой Google login.

HB-012D1: CI прошел, PR #35 влит. HB-012D2 регистрирует API в запускаемом сервере, см. server.md; CI ожидается.

HB-013R2: активные пути /api/v2/characters, /api/v2/characters/{id}, /api/v2/characters/{id}/commands. Документы и команды version=2, profile вместо rules; v1 больше не поддерживается. Команда проверяет профиль относительно сохраненного. Остальные контракты авторизации/ревизий/ошибок сохраняются. См. ruleset-alpha-contract.md.

HB-013R3C5: действующие пути /api/v3/characters, /api/v3/characters/{id}, /api/v3/characters/{id}/commands. Документы и команды version=3. Существующие виды команд не меняют lifecycle; новых команд lifecycle нет. См. lifecycle-storage.md.

HB-013R3C6B: POST /api/v3/characters/{id}/lifecycle-events защищен AuthHTTP.Require, strict DTO и 16 KiB. Поддерживаются ручное продвижение времени/раундов и прекращение временного экземпляра, если не требуется неизвестная resize-политика. См. lifecycle-command.md. API v3 и формат хранения неизменны. Остальные события пока не доступны.

R3C10: текущий API /api/v4/characters и все прежние маршруты v4; новые защищенные POST /api/v4/characters/{id}/life-events и /rests. Strict JSON, auth/CSRF, 16 KiB, revision/operation receipts. См. condition-storage.md. API v3 больше не принимается.

HB-013R4F: see starter-preview-http.md for separate opt-in development-only v5 starter preview endpoints; ordinary v4/v5 draft registration unchanged. No production gameplay activation.
