# HB-012C — PostgreSQL

Статус: реализация и интеграционные тесты подготовлены; CI еще не подтвержден. Рабочий выбор: PostgreSQL 18, database/sql, lib/pq v1.12.3 (go.mod драйвера Go 1.21; сохраняется Go 1.23.0 проекта). Драйвер закреплен, go.sum сверяется при CI; контрольные суммы совпадают с опубликованными go.sum cerbos/cerbos и cloudfoundry/config-server, автоматическая загрузка/проверка модуля локально невозможна из-за DNS. CI использует PostgreSQL 18 и проверяет зависимости; конкретный production patch/image digest и TLS конфигурация еще не утверждены.

## Схема
Встроенная миграция migrations/001_initial.sql в internal/application. Migrate(ctx,db) берет транзакционную advisory lock и создает/проверяет schema_migrations, применяет известную миграцию атомарно, отклоняет неизвестную будущую версию и пропуски. Повторный запуск версии 1 не меняет данные. Нет автоматического downgrade, миграций старых документов или проверки ручных изменений DDL. Не применять к произвольной чужой БД; отдельная БД/схема приложения и роль мигратора. В production отделить права мигратора от runtime, включить TLS с проверкой сервера, резервное копирование/восстановление.

characters хранит полный внутренний Document в одном JSONB (конфигурация и сессия вместе), а не два независимых JSONB; schema_version/rules_version — generated stored колонки, character_id и owner_id отдельны. Это уточнение ADR-001, чтобы не создавать два источника истины. Проверяются совпадение ID документа, FK владельца, ревизия >=1. PostgreSQL JSONB сохраняет точные целые числа; форматирование и порядок ключей не сохраняются и не влияют на DecodeDocument. JSONB не поддерживает некоторые строки, например U+0000; такой документ может пройти Go-кодек, но запись отклонится без частичного применения. В дальнейшем унифицировать допустимый текст на внешней границе. Operation_receipts хранит исходный снимок ответа и ревизию, хеш 32 байта и уникальный ID операции в рамках персонажа. До определения политики хранения квитанции не удаляются.

Users, identities, sessions, login_attempts — только начальная SQL-схема для HB-012C1, не аутентификация. identities имеет уникальный (provider,subject), sessions хранит хеш токена и сроки, login_attempts — хеш state, привязку к браузеру, nonce, PKCE verifier и срок. Приложение не создает владельца неявно в Create. До реализации Google OIDC тесты создают только синтетические записи владельцев. Схема может расширяться миграциями, необходимые ограничения проверять при интеграции auth. Секреты и реальные токены не коммитить.

## Контракт
PostgresStore реализует application.Store и принимает готовый *sql.DB (вызывающий владеет пулом и конфигурацией). Load фильтрует одновременно owner и character ID. Create: INSERT ON CONFLICT DO NOTHING в READ COMMITTED; при существующем ID блокировка принадлежащей владельцу строки, проверка квитанции, иначе ErrExists. Execute: SELECT FOR UPDATE с owner, проверка квитанции до ревизии, callback на копии, условный UPDATE, INSERT receipt, COMMIT. При любой ошибке до commit отложенный rollback. Успех возвращается после commit. Сетевой сбой commit может иметь неопределенный исход: повторять тот же operation ID и payload, не генерировать новый автоматически. Все параметры SQL передаются отдельно. Изоляция владельцев прикладная, не RLS; публичный API только после auth. Не считать raw Store безопасным HTTP интерфейсом. Повторные запросы и одноразовые no-op сохраняют контракт MemoryStore.

## Проверки
Три существующих контрактных теста application запускаются на MemoryStore и на PostgreSQL; дополнительно переоткрытие пула, сохранение точного int64, повтор после переоткрытия, ошибка вставки квитанции после UPDATE, rollback callback, повтор миграции и отказ будущей версии. Тестовая схема создается случайным именем и удаляется после теста; использовать только отдельную тестовую БД. Локально интеграционные тесты пропускаются без HB_TEST_POSTGRES_DSN. CI выставляет переменную и запускает PostgreSQL service, go mod download/verify, gofmt, vet, race и coverage. Тестовые учетные данные CI фиктивны; production использовать отдельные секреты окружения и TLS.

Следующий шаг после зеленого CI — HB-012C1, Google OIDC и управление аккаунтами/сессиями, затем защищенный HTTP API. Деплой, рабочие OAuth credentials и реальные входы пока отсутствуют.

HB-012C прошел CI, PR #31 влит. HB-012C1A использует начальную identity/session схему через PostgresAuthStore, см. [auth-service.md](auth-service.md). CI A ожидается.

HB-012D2: сервер открывает пул, выполняет ping и Migrate перед приемом запросов; readiness проверяет доступность БД. Настройки пула рабочие, отдельные миграционные роли и production стратегия остаются открытыми. См. server.md.

HB-013R2: новая начальная alpha baseline 2 (файл начальной схемы обновлен). Старая версия 1 и неизвестные версии отклоняются; только новая пустая БД и точная baseline 2 допускаются. Generated columns system_id/edition_id/rules_version из profile, schema_version=2. Ничего не удаляется автоматически. См. ruleset-alpha-contract.md.

HB-013R3C5: baseline 3, CHECK schema_version=3; JSONB хранит lifecycle вместе с остальным документом, квитанции хранят снимок целиком. Старые baseline отклоняются без удаления. См. lifecycle-storage.md.

R3C10: baseline 4, CHECK schema_version=4, Conditions сохраняется в JSONB документа и квитанции. Старые baseline отклоняются без удаления. Новые таблицы не нужны. См. condition-storage.md.

HB-013M: schema history 4 -> 5 -> 6, migration 6 creates character_media_state, character_media_assets and character_media_receipts; FK cascade from character, bytea outside document, separate media revision. Existing DB4/DB5/DB6 histories accepted only if complete; unknown/gapped versions fail closed. No old rows rewritten. See character-media.md; CI pending.
