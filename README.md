# Hero Builder

Мобильный и настольный интерактивный лист персонажа D&D 2014/2024 (целевые редакции), конструктор билдов, редактор Homebrew и алгоритмический советник. Рабочее название — Hero Builder.

Приложение сопровождает настольную игру, проходящую вне него: игрок бросает кубики, видит расчеты, действия, атаки, ячейки и ведет собственное состояние. Это не VTT, сетевой бой или компьютерная RPG. Кампании — будущее расширение для правил и листов, не обязательная часть текущего режима.

**Статус:** начальная реализация ядра. Реализованы чистые правила характеристик, бонуса мастерства, арифметики составного урона, истории максимальных HP, состояния здоровья, универсальных ресурсов, восстановления по событиям, базовых операций отдыха, модели предметов, наследуемых атак, их описаний, динамических формул урона, базового расчета КБ и модификаторов навыков, проверок и спасбросков, базового разрешения эффектов характеристик и прямых/масштабируемых числовых бонусов, операций установки и ограничения характеристик, составных условий, явных конфликтов эффектов, графа зависимостей условий и единого расчетного снимка персонажа и согласования HP/ресурсов с ним и общего резолвера ручных и цифровых бросков, подготовки параметров игровых действий и проверки их доступности с предпросмотром затрат и резолвера порогов критов, исхода игрового броска атаки и типизированного броска урона. Добавлен внутренний версионированный документ персонажа с валидацией и JSON-кодеком. Добавлен адаптер PostgreSQL и начальная миграция; HTTP-сервер добавлен в HB-012D2, CI прошел; лист персонажа пока не реализован.

Backend — Go; веб-клиент с адаптивным интерфейсом и PWA. Обязательной зависимости от ИИ нет.

## Документация
- [Инструкции агентам](AGENTS.md)
- [Концепция](docs/project/vision.md)
- [Требования](docs/project/requirements.md)
- [Текущее состояние](docs/project/current-state.md)
- [План](docs/project/roadmap.md)
- [Открытые вопросы](docs/project/open-questions.md)
- [Архитектура](docs/architecture/overview.md)
- [ADR-001: хранение и команды](docs/architecture/adr/001-persistence.md)
- [ADR-002: offline и общее ядро](docs/architecture/adr/002-offline.md)
- [ADR-003: вход через Google](docs/architecture/adr/003-google-identity.md)
- [Прикладное ядро аутентификации](docs/modules/auth-service.md)
- [Google OIDC и HTTP auth](docs/modules/google-oidc.md)
- [Прикладные команды](docs/modules/application-commands.md)
- [PostgreSQL](docs/modules/postgres-storage.md)
- [План API и хранения](docs/architecture/persistence-contract.md)
- [C4 DSL](docs/architecture/workspace.dsl)
- [Игровая сессия и ресурсы](docs/modules/session.md)
- [Предметы и атаки](docs/modules/inventory.md)
- [Модель предметов](docs/modules/item-model.md)
- [Модель атак](docs/modules/attack-model.md)
- [Текст и формулы способностей](docs/modules/attack-expressions.md)
- [Прогрессия и рекомендации](docs/modules/progression.md)
- [Сценарии и симуляции оптимизатора](docs/modules/scenarios-and-optimizer.md)
- [Контент](docs/rules/content.md)
- [Журнал изменений](CHANGELOG.md)

- [Малые итерации](docs/project/iterations.md)
- [Регламент](docs/development/workflow.md)
- [Проверки](docs/development/verification.md)
- [Характеристики](docs/rules/ability.md)
- [Бонус мастерства](docs/rules/proficiency.md)
- [Кости и урон](docs/rules/damage.md)
- [Экипировка и КБ](docs/rules/armor.md)
- [История HP](docs/rules/health.md)
- [Универсальные ресурсы](docs/rules/resource.md)
- [Восстановление ресурсов](docs/rules/recovery.md)
- [Интеграция отдыха](docs/rules/rest.md)
- [Навыки, эффекты и броски](docs/modules/effects-and-rolls.md)
- [Расчет навыков и проверок](docs/rules/check.md)
- [Числовые эффекты](docs/rules/effect.md)
- [Расчетный снимок персонажа](docs/modules/character-snapshot.md)
- [Внутренний документ персонажа](docs/modules/character-document.md)
- [Внешний формат v1](docs/modules/character-wire-v1.md)
- [Ручные и цифровые броски](docs/rules/roll.md)
- [Пороги критов](docs/rules/critical.md)
- [Разрешение игровых действий](docs/rules/action-outcome.md)

## Локальные проверки

```sh
go test -count=1 ./...
go vet ./...
go test -race -count=1 ./...
```

Минимальная версия модуля Go 1.25.0 (требование актуальных OIDC/OAuth2 зависимостей); CI настроен на 1.26.x. Версию production и точное закрепление toolchain согласуем отдельно. Добавлен драйвер PostgreSQL lib/pq v1.12.3; CI использует отдельный PostgreSQL 18 service. Локальные интеграционные тесты требуют HB_TEST_POSTGRES_DSN отдельной тестовой БД.

HB-012C1A завершен, PR #32 влит. HB-012C1B: Google OIDC адаптер и HTTP auth опубликованы, CI ожидается; реальный вход требует конфигурации.

HB-012C1B завершен, CI прошел, PR #33 влит; PR #34 закрыт как дублирующий. HB-012D1: защищенные API персонажей и тесты опубликованы, CI ожидается. См. [Character HTTP](docs/modules/character-http.md). Серверный запуск еще не реализован.

HB-012D1 завершен, CI прошел, PR #35 влит. HB-012D2: точка входа, конфигурация и сборка HTTP-сервера опубликованы; CI ожидается. См. [Запуск сервера](docs/modules/server.md). После задания обязательных переменных окружения: `go run ./cmd/herobuilder`. Реальный запуск и Google login не проверены, UI отсутствует.

HB-013R1: реестр идентичностей профилей правил, см. [ADR-004](docs/architecture/adr/004-rulesets.md) и [реестр](docs/modules/ruleset-registry.md). Обе редакции planned; текущее ядро legacy, без изменения сохранений. CI ожидается. Главный лист согласован, PR #41 влит.

HB-013R1: PR #42 влит. HB-013R2: [единый актуальный альфа-контракт](docs/modules/ruleset-alpha-contract.md), schema/wire/API v2, свежая baseline PostgreSQL 2; старые форматы не поддерживаются. Реальные редакции planned; CI ожидается.

HB-013R3C5: текущий [контракт хранения lifecycle](docs/modules/lifecycle-storage.md) — schema/wire/API v3, PostgreSQL baseline 3. Старые форматы не поддерживаются, новая dev БД, без автоматического удаления. CI ожидается.

R3C10: текущий [контракт состояния](docs/modules/condition-storage.md) — schema/wire/API v4, PostgreSQL baseline 4. Старые форматы не поддерживаются, новая dev БД, без автоматического удаления. CI ожидается.

## Локальная desktop preview
См. [Docker Compose: запуск и сохранение данных](docs/development/local-desktop.md). После настройки .env: `docker compose up -d --build`, затем http://localhost:8080/. Существующая Google авторизация сохранена. Каталог пока starter_partial.
