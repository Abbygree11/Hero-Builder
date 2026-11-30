# HB-012C1B1 — HTTP transport for authentication

Статус: подготовлены HTTP-обработчики и unit-тесты; CI ожидается. Реального Google OIDC адаптера, запуска сервера и production конфигурации пока нет.

- POST /auth/login: только точный Origin из конфигурации HTTPS, начало одноразовой попытки, браузерная binding cookie, 303 на доверенный authorization URL.
- GET /auth/callback: один state и один code, обязательная binding cookie; проверку одноразовости и личности делегирует AuthService. При успехе отзыв прежней представленной сессии, очистка binding и выдача новой cookie, 303 на фиксированный /; при ошибке нет нового токена в ответе. Ошибка отзыва старой сессии приводит к отказу и попытке отозвать новую.
- GET /auth/me: проверяет серверную сессию, возвращает ownerId и expiresAt, без токена и Google claims.
- POST /auth/logout: точный Origin, отзыв текущей сессии и очистка cookies; повтор без cookie допустим.
- Cookies __Host-hb-login и __Host-hb-session: Secure, HttpOnly, SameSite=Lax, Path=/, без Domain, срок из сервиса. Ответы no-store, no-referrer, nosniff. Ошибки не раскрывают внутренние сведения. Никакого CORS или fallback на клиентский owner ID. Для будущих мутаций API обязательны обе проверки: AuthenticateRequest и SameOrigin.

Рабочее решение: только явно заданный HTTPS origin, POST login/logout, фиксированный redirect /; localhost-конфигурацию, реальные Google claims и настройки клиента реализовать отдельно. Не считать проверку Origin достаточной защитой от XSS. Ограничения частоты, очистка попыток/сессий, TLS и безопасная конфигурация proxy, живой вход и интеграция API остаются открытыми. Unit-тесты используют fake service; существующие тесты AuthService проверяют одноразовость и БД. Следующий шаг HB-012C1B2: реальный Google OIDC адаптер с библиотечной проверкой ID token и тестами; затем HB-012D.
