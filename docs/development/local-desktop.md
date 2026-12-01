# Локальная тестовая версия Hero Builder (Docker Compose)

Цель: desktop-first веб-приложение на localhost с реальными сохранениями, без обязательной кампании. Мобильная доводка отложена. Это development preview с ограниченным каталогом, не production и не заявление о полноте D&D.

## Windows / Docker Desktop
1. Запустить Docker Desktop (Linux containers), открыть PowerShell в корне клонированного репозитория.
2. Если .env еще нет: `Copy-Item .env.example .env`. Внести существующие Google OAuth client ID и secret. В настройках OAuth должен быть разрешен точный callback `http://localhost:8080/auth/callback`. Не коммитить .env. Для отдельной тестовой базы не использовать production данные.
3. Остановить старый процесс, если он занимает порт 8080. Выполнить `docker compose up -d --build`.
4. Открыть http://localhost:8080/ и войти через Google. Для первого запуска требуется интернет (образы, зависимости, OIDC).
5. `docker compose ps`, `docker compose logs -f app` — диагностика. `docker compose down` останавливает сервисы, сохраняет именованный volume. После обновления репозитория повторить команду up с --build. `down -v` удаляет локальные сохранения; не использовать для обычного обновления.

## Изоляция
PostgreSQL 18 не публикует порт; данные лежат в hb_local_db. Встроенный Go сервер остается на 127.0.0.1:8080 в общем network namespace gateway/app. Nginx публикует только 127.0.0.1:8080 на хосте, внутренний порт 8081 проксирует запросы на Go 8080, сохраняя исходный Host. Точные origin/cookie проверки и OAuth не отключены. Не открывать gateway в LAN/интернет, не подключать недоверенные контейнеры. Пароль БД фиксирован для изолированного тестового окружения, не production credential. Старый локальный PostgreSQL не импортируется автоматически. При необходимости переключить OAuth/DSN осознанно; не смешивать тестовую и рабочую БД.

## Проверки и ограничения
CI проверяет конфигурацию Compose и сборку образа отдельно; реальный Google login и запуск Docker Desktop необходимо проверить вручную. Полноценный режим без Google не добавлен. Сейчас сервер подтверждает только фактически реализованный starter content. Фильтр источников не создает новые механики. В ближайшей группе — расширение каталога и подключаемые пакеты, а не новая визуальная компоновка.

## Reference compendium
Docker build imports the pinned SRD reference snapshot and installs it at /opt/hb/compendium; first build needs internet. Existing OAuth and persistence unchanged. Reference endpoints are available to signed-in users; current playable creator content still restricted. See ../rules/compendium-snapshot.md. No network download at ordinary app startup.
