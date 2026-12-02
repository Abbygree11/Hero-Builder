# План (предложение)

1. Утвердить модель предметов, персонажа, ресурсов, правил и формул; определить границы MVP и ADR.
2. Инициализировать Go-модуль, тесты, каталог открытых данных. Первый вертикальный срез: персонаж, HP, составной урон, ресурсы и отдых.
3. Адаптивный лист с режимом сессии, ручным вводом бросков, инвентарем и сохранением.
4. Конструктор и прогрессия, навыки, заклинания, мастерство, черты, расширение источников и Homebrew-редактор.
5. Алгоритмические рекомендации и библиотека игровых сценариев: точные вероятности проверок, социальные и исследовательские многошаговые задачи, боевые и смешанные симуляции, сравнение путей прокачки, профиль кампании. См. ../modules/scenarios-and-optimizer.md.
6. PWA offline, синхронизация, авторизация, кампании, экспорт, развертывание (порядок уточнить с учетом offline-архитектуры).

Не начинать с массового импорта книг или сложного оптимизатора до проверенного вертикального среза. Этапы детализированы в iterations.md. HB-001 и HB-002 завершены, CI прошел. HB-003 завершен, CI прошел, PR #2 влит; HB-004 завершен, CI прошел, PR #3 влит; HB-005 завершен, CI прошел, PR #4 влит; HB-006 завершен, CI прошел, PR #5 влит; HB-007 завершен, CI прошел, PR #6 влит; HB-007A завершен, CI прошел, PR #7 влит; HB-008 завершен, CI прошел, PR #8 влит; HB-009 завершен, CI прошел, PR #9 влит. HB-009A завершен, CI прошел, PR #10 влит. HB-009B завершен, CI прошел, PR #11 влит. HB-010 завершен, CI прошел, PR #12 влит. HB-010A завершен, CI прошел, PR #13 влит. HB-010B завершен, CI прошел, PR #14 влит. HB-010B1 завершен, CI прошел, PR #15 влит. HB-010B2 завершен, CI прошел, PR #16 влит. HB-010B2A завершен, CI прошел, PR #17 влит. HB-010B3 завершен, CI прошел, PR #18 влит. HB-010B3A завершен, CI прошел, PR #19 влит. PR #20 (уточнение критов) прошел CI и влит. HB-010C (ручные и цифровые броски) локально проверен, ожидает CI и слияния. Следующий HB-010D1 — контекст атак; история постоянных выборов остается задачей прогрессии. Контекстные параметры атак остаются в HB-010D1, HB-010D2 добавлен для произвольного порога критов и согласования совместимых источников перед HB-010D. До API и интерфейса добавлены HB-010A..D: навыки, общий механизм эффектов, цифровые броски и разрешение критов. Остальное открыто.

HB-010C завершен, CI прошел, PR #21 влит. HB-010D1 завершен, CI прошел, PR #22 влит. HB-010D1A выделен для проверки применимости и затрат; затем HB-010D2 и HB-010D.

HB-010D1A: условия доступности и предпросмотр затрат локально проверены, CI ожидается. Далее HB-010D2, HB-010D. Автоматическое определение фактов/доступности и транзакционное списание остаются отдельной интеграцией.

HB-010D1A завершен, CI прошел, PR #23 влит. HB-010D2: отдельный резолвер порогов критов и совместимости локально проверен; полная регрессия CI ожидается. Далее HB-010D; общая интеграция конфликтов в прогрессии/экипировке еще предстоит.

HB-010D2 завершен, полный CI прошел, PR #24 влит. HB-010D: реализация и тесты исхода атаки и типизированных бросков опубликованы, ожидается CI. После слияния запланированный блок HB-010A..D закрыт; оставшиеся продуктовые ограничения сохраняются в backlog. Следующий HB-011. По запросу пользователя несколько независимых малых итераций можно выполнять за один ответ, сохраняя отдельные проверки и коммиты и не переходя к зависимым шагам до зеленого CI.

HB-010D завершен, CI прошел, PR #25 влит. HB-011: ADR-001/002, C4 DSL и план HB-012A..D подготовлены; CI ожидается. PostgreSQL/REST и Go WASM/IndexedDB — рабочие решения, WASM требует проверки. Облачная синхронизация после первого рабочего online/local среза.

HB-011 завершен, CI прошел, PR #26 влит. HB-012A: внутренний документ и кодек опубликованы, CI ожидается. HB-012A1 выделен для стабильного внешнего DTO, далее HB-012B/C/D.

HB-012A завершен, CI прошел, PR #27 влит. Уточнение пользователя: широкий пул игровых симуляций и сценариев для оптимизатора, включая многоэтапные социальные задачи; требования OPT-02/03 и отдельный проект модуля. Ближайший кодовый шаг HB-012A1 не изменен.

PR #28 (OPT-02/03) прошел CI и влит. HB-012A1: отдельные DTO документа, строгий кодек v1 с точными int64 и тесты опубликованы, CI ожидается. Следующий HB-012B после успешного CI.

HB-012A1 завершен, CI прошел, PR #29 влит. HB-012B: прикладные команды и in-memory атомарный порт, код и тесты опубликованы, CI ожидается. По запросу пользователя Google Auth включен в ближайший серверный блок (HB-012C1 перед защищенным HB-012D), offline без обязательной регистрации. См. ADR-003.

HB-012B завершен, PR #30 влит; HB-012C: PostgreSQL Store, миграция и интеграционные тесты опубликованы, CI ожидается.

HB-012B завершен, CI прошел, PR #30 влит. HB-012C: PostgreSQL 18, database/sql + lib/pq, миграция и интеграционные тесты опубликованы, CI ожидается. Google OIDC остается следующим HB-012C1.

HB-012C завершен, CI с PostgreSQL прошел, PR #31 влит. HB-012C1A: AuthService и PostgresAuthStore опубликованы, CI ожидается. Реальный Google OIDC и HTTP auth выделены в HB-012C1B перед защищенным API HB-012D.

HB-012C1A завершен, CI прошел, PR #32 влит. HB-012C1B: OIDC адаптер, HTTP auth и middleware опубликованы, тесты с локальным провайдером и PostgreSQL, CI ожидается. Следующий HB-012D; живой Google login требует отдельной OAuth-конфигурации и серверного запуска.

HB-012C1B завершен, PR #33 влит. HB-012D разделен на D1 (защищенные endpoints персонажей) и D2 (запуск и конфигурация сервера). D1 опубликован, CI ожидается; D2 после успешного CI.

HB-012D1 завершен, PR #35 влит. HB-012D2: server main, startup DB/OIDC, безопасный bind и тесты опубликованы, CI ожидается. После D2 — HB-013, первый адаптивный интерфейс; дополнительных API и эксплуатационных задач не считать завершенными.

HB-013A согласован (PR #41 влит). HB-013R1: реестр профилей legacy/2014/2024, planned не допускаются к расчету; далее R2 (хранение/API и миграция), затем поэтапные механики и frontend. Не считать редакции готовыми.

HB-013R2: пользователь разрешил разрыв обратной совместимости в альфе, единый актуальный формат. Далее реализации политик редакций и конструктора, UI выбирает редакцию до создания. Никакой конвертации между редакциями.

Будущее расширение CAMP-01: кабинет мастера, приглашения, создание персонажей внутри кампании, версионированные правила и разрешенные пакеты Homebrew; архитектурные точки расширения учитывать в HB-013R3. Не блокировать первый лист персонажа разработкой кампаний. См. ../architecture/adr/005-rule-overlays.md.

HB-013R2 завершен, PR #44 влит. HB-013R3A: типизированная политика восстановления костей хитов; CI ожидается. Далее аудит других правил отдыха по редакциям и дальнейшие семейства механик (происхождение, магия, экономика действий, прогрессия). Не включать полные профили до проверки готовности.

HB-013R3A завершен, PR #45 влит. R3B: короткий отдых по редакциям, независимые overrides, аудит остальных различий; CI ожидается. Состояния, истощение, снижение характеристик и максимума HP, длительность и восстановление требуют отдельного жизненного цикла эффектов; временной учет отдыха отдельно. Не считать редакции готовыми.

HB-013R3B завершен, PR #46 влит. R3C1: отдельный резолвер истощения по редакциям с восстановлением и provenance; CI ожидается. Далее жизненный цикл состояний/временных эффектов и интеграция; не считать расчет персонажа с истощением уже реализованным.

HB-013R3C1 завершен, PR #47 влит. R3C2: изолированный жизненный цикл временных эффектов по явным игровым событиям (CI ожидается), R3C3 — связь активных экземпляров с расчетными вкладами; далее модель состояний и интеграция. Реальное время не влияет на игровую длительность.

HB-013R3C2 завершен, PR #48 влит. R3C3: lifecycle-aware расчетный снимок, явные привязки к вкладам, отказ при структурной ошибке; CI ожидается. Далее согласование изменившихся максимумов/емкостей и состояния, затем хранение, события, жизненное состояние и применение истощения. Не блокировать первый интерфейс неполной реализацией кампаний.

HB-013R3C3 завершен, PR #49 влит. R3C4: общий resize helper и чистый переход lifecycle + snapshot + session; CI ожидается. Далее хранение lifecycle/привязок и серверное атомарное применение событий; доверенное разрешение resize-политик, отдых и состояния отдельно.

HB-013R3C4 завершен, PR #50 влит. R3C5: единый актуальный альфа-контракт 3 с сохраненным lifecycle и проверкой активных эффектов; CI ожидается. Далее серверные события и надежная активация/разрешение политик, затем отдых и состояния. Существующие схемы БД не удалять автоматически.

HB-013R3C5 завершен, PR #51 влит. R3C6A: внутреннее атомарное применение lifecycle-события с квитанцией, CI ожидается. R3C6B — доверенный выбор правил и ограниченная публичная команда; активация экземпляров и полноценная транзакция отдыха отдельно.

HB-013R3C6A завершен, PR #52 влит. R3C6B: ограниченный HTTP для ручных событий без изменения максимумов, CI ожидается. Далее активация экземпляров и разрешение правил из доверенных определений, затем интеграция отдыха/состояний. Не считать общий резолвер политик готовым.

HB-013R3C6B завершен, PR #53 влит. Пакет R3C7/C8: активация с уникальными идентификаторами и атомарный завершенный отдых вместе с истечением эффектов в ограниченной семантике; CI ожидается. Оставшиеся задачи C (жизненное состояние, интеграция истощения, trusted grant и правила совместимости/resize) сохраняются, не блокировать интерфейс разработкой кабинета мастера. Отчеты группировать по смысловым блокам.

HB-013R3C7/C8 завершены в ограниченном объеме, PR #54 влит. Следующий пакет C связывает истощение, life-state и lifecycle с вычислением завершенного отдыха по 2014/2024 (CI ожидается). Не включать planned профили до проверки готовности; хранение и API состояния, применение бросков, доверенный каталог/политики и сложные переходы — оставшиеся части. Не расширять C бессрочно: конкретные catalog grants и правила иных механик включать в соответствующие семейства по мере их реализации.

HB-013R3C9 завершен, PR #55 влит. C10: alpha contract 4, сохранение life-state, ручные игровые события и завершенный отдых через защищенный API; CI ожидается. После зеленого CI считать базовую инфраструктуру C завершенной в ограниченном объеме и переходить к следующей смысловой группе. Ненулевое истощение в документе требует готовой редакции; damage/концентрация, каталог, сложные resize/stacking и timeline перенесены в соответствующие семейства, не закрывать как готовые функции.

HB-013R3C10 завершен, PR #56 влит; базовая инфраструктура C закрыта, незавершенные механики остаются в профильных блоках. R3D: version-pinned происхождение, зависимый вариант/предыстория, ASI и entitlement resolution, интеграционный расчет навыков/числовых вкладов (CI ожидается). Далее каталог и сохранение, ненумерические grants реализовывать в соответствующих семействах (магия, действия, ресурсы, перемещение и т.д.). Не объявлять весь ORIGIN-01 готовым до реальной интеграции.

R3D: PR #57 влит после зеленого CI. Starter SRD и строгий черновик выбора с вычислительным preview опубликованы (CI ожидается); не меняют schema 4 и не включают planned профили. Полные игровые сохранения и автоматизация возможностей зависят от готовности профилей/каталога. Базовое происхождение не расширять до полного каталога прежде других семейств: переносить grant integration в магию, действия, ресурсы, перемещение и прогрессию.

R3D starter/draft завершен, PR #58 влит. R3E: расчетное ядро магии (обычные/Pact Magic ресурсы, происхождение заклинания, масштабирование и ограничения хода) опубликовано; CI ожидается. Следом версионированный лицензированный каталог и trusted grants, общая проекция для листа/прогрессии/оптимизатора; отдельные бесплатные/ритуальные/предметные режимы, сложное масштабирование, economy/concentration и gameplay persistence еще не реализованы.

R3E: ядро магии PR #59 влито после зеленого CI. Starter spell catalog с exact profile/version и grouped source modes, базовыми формулами и pure spend опубликован; CI ожидается. Далее экономика действий и интеграция trust acquisition, сложных эффектов, persistence, полноценных профилей. Каталог расширять по мере реализации семейств, не объявлять неавтоматизированные ссылки готовой механикой.

R3E: PR #60 влит, базовый расчет и starter spell catalog готовы. R3F: pure action economy, turn budget, общие затраты и spell cast transition опубликованы; CI ожидается. Следом единое представление доступных действий и фактическое разрешение источников, прогрессия, интеграция профилей/хранения/UI. Не считать PLAY-07 полностью выполненным.

R3F: PR #61 влит. ActionView объединяет common/item/grant/spell, дает причины блокировки и числовые preview, использует общий pure budget/spend (CI ожидается). Далее прогрессия, доверенная выдача возможностей и подключение готовых профилей/хранения/UI. Специфические дополнительные бюджеты и эффекты остаются в профильных семействах; PLAY-07 открыт.

R3F: PR #62 влит после зеленого CI, базовая модель ActionView готова. R3G: проверяемая история уровней и отдельный будущий план, starter классы, повышение характеристик, HP/магические ячейки, происхождение и NextOptions опубликованы; CI ожидается. Далее доверенные grants, расширение каталога по готовности механик, сохранение выбора, профильная интеграция и UI. Рекомендательная система будет строить допустимые пути на этом контракте, с отдельными боевыми, социальными, исследовательскими и смешанными сценариями; не считать NextOptions готовым оптимизатором.

R3G: PR #63 влит после зеленого CI. Следующий пакет связывает starter progression с фиксированными grants, начальным игровым состоянием и одной полностью рассчитанной pure операцией Second Wind (CI ожидается). Далее интеграция выбора классов/навыков/заклинаний, версия сохраняемого конструктора и целевой вертикальный срез. Не считать неполные профили активированными; обновление состояния при level-up требует отдельного контракта, не переинициализации.

2026-12-01: PR #64/#65 влиты после зеленого CI. Переход уровня с сохранением игрового состояния реализован в ограниченном starter-контракте (CI ожидается). Далее обязательные классовые выборы, доверенная подготовка заклинаний и интеграция сохраняемого билда/команд, не расширение изолированных каталогов до полного SRD. Профили остаются planned.

2026-12-01: интегрированы классовые навыки и проверяемые выборы книги/подготовки wizard (starter-choices.md). Следом единый черновик конструктора; для gameplay остаются полнота конкретных классов, каталогов и серверные команды. Согласовано последовательное выполнение нескольких групп в одном обращении с CI между зависимыми группами.

2026-12-01: PR #67 влит после зеленого CI. Единый BuilderDraft v1 с выбором происхождения, прогрессии и классов, строгим кодеком и общим preview подготовлен; CI ожидается. Следом — интеграция билда с фактическим игровым состоянием и доверенными серверными командами; закрывать пробелы starter-каталога до допуска соответствующего профиля к игре.

2026-12-01: PR #68 влит после зеленого CI. SavedStarterBuild v1 связывает черновик с фактическими остатками и состоянием жизни, без дублирования производных максимумов/метаданных; новый CI ожидается. Следом — доверенные переходы и покрытие обязательных возможностей starter-профилей, интеграция с основным gameplay хранением/API; не вводить второе постоянное хранилище и не активировать неполные профили.

2026-12-01: PR #69 влит после зеленого CI. Внутренние переходы уровня/новых wizard acquisitions, Second Wind, каста и отдыха над SavedStarterBuild опубликованы; CI ожидается. Далее — недостающие обязательные возможности и подготовка, интеграция основного gameplay Document/Store/API и ledger без второго постоянного хранилища.

2026-12-01: PR #70 влит после зеленого CI. srd-spells/v2 закрывает стартовый дефицит книги wizard на уровнях 1–2; версия v1 сохранена. Новый CI ожидается. Следом подготовка при подтвержденном отдыхе и обязательные origin/class choices, затем gameplay persistence/API. Не расширять каталог изолированно до полного SRD.

2026-12-01: PR #71 влит после зеленого CI. Подготовка wizard после long rest связана с trusted saved transition, CI ожидается. Следом обязательные классовые выборы и происхождение, затем основное gameplay хранение/API и ledger.

2026-12-01: PR #72 влит после зеленого CI. Подтверждено уточнение о типе кампании как базовом профиле всех механик; отдельные кампании и новые системы остаются будущими этапами. Продолжить обязательные class/origin choices, затем профильную интеграцию Document/Store/API и ledger; проверять отсутствие глобальной D&D-семантики в общей оболочке.

2026-12-01: PR #73 влит после зеленого CI. Независимые каталоги каждого типа кампании (включая предметы) — подтвержденное требование. Наследуемые пользовательские типы с изменяемыми правилами и контентом добавлены в будущий этап кампаний/Homebrew, не в текущий HB-013R3G. Текущий план без расширения объема; новые ссылки и проверки профиля не должны связывать одноименные определения 2014/2024.

2026-12-01: PR #74 влит после зеленого CI. Class training grants и Scholar 2024 в истории уровня опубликованы; CI ожидается. Следом боевые стили, mastery, обязательные origin choices, затем профильное gameplay хранение/API. Не смешивать независимые определения редакций.

2026-12-01: PR #75 влит после зеленого CI. Боевые стили и Defense preview опубликованы; CI ожидается. Далее профильный starter-каталог оружия/экипировки, Weapon Mastery и автоматизация применимых атак, обязательные origin choices, затем основное хранение/API. Не вводить общий межредакционный каталог.

2026-12-01: PR #76 влит после зеленого CI. Независимое оружие srd-weapons/v1 и выборы mastery 2024 опубликованы; CI ожидается. Следом replacement при long rest, расчет атак по точному профилю/владениям/стилям, origin choices и основное хранение/API. Не считать mastery property реализованным эффектом.

2026-12-01: PR #77 влит после зеленого CI. Weapon Mastery long-rest replacement и replay между уровнями опубликованы; CI ожидается. Далее trusted attack preview, владения/стили, mastery effects, origin/equipment и основное gameplay хранение/API.

2026-12-01: PR #78 влит после исправления регрессии и зеленого CI. Профильный обычный weapon attack preview опубликован; CI ожидается. Далее исполнение dice policies и интеграция item/action view, mastery effects, origin choices и основное gameplay хранение/API. Не считать предпросмотр разрешением на атаку.

2026-12-01: PR #79 влит после зеленого CI. Сводный weapon combat block: GWF/damage distribution, Champion critical, mastery candidates, Light/Nick/Loading and owned item/ammo transitions. CI ожидается. Следом target effect resolution/coordination, обязательные origin choices и основное gameplay хранение/API. Не создавать параллельный постоянный inventory/ledger; сохранять профильную изоляцию.

2026-12-01: PR #80 влит после зеленого CI. Сводный target effects block опубликован: mitigation/zero HP, lifecycle mastery, owned attack + target candidate; CI ожидается. Далее обязательные origin choices и основное profile-scoped Document/Store/API; не строить кабинет мастера/постоянный encounter store до согласованного этапа. Не считать candidate транзакцией.

2026-12-01: обязательный сквозной блок I18N-01–04 (RU/EN) добавлен до первого рабочего frontend. Сначала языконезависимые ключи, ресурсы интерфейса и профильного контента, глоссарий, переключение и сохранение locale; при реализации каждого экрана/каталога оба языка и тесты полноты, неизменности расчетов, поиска, mobile/desktop/offline. Синхронизация настройки при соответствующем этапе. Не откладывать локализацию на финал и не блокировать текущую серверную группу переводом всего каталога. См. ../architecture/adr/006-localization.md.

2026-12-01: PR #82 localization requirements влит после зеленого CI. Origin capabilities group опубликован: languages, skill overlap, origin v2 Stonecunning/Magic Initiate resources and casting, initial equipment entitlement preview. CI ожидается. Далее закрыть оставшиеся starter gaps (2014 class gear, pending 2024 gear, level replacement) и основное profile-scoped Document/Store/API. I18N before first working UI remains mandatory.

HB-013R3G: #83 влит после CI. Группа стартовых комплектов 2014 и замены Magic Initiate 2024 опубликована; CI ожидается. Далее профильная интеграция Document/Store/API; недостающие позиции каталогов остаются явными pending.

HB-013R4: #84 green/merged; первый блок постоянной интеграции — профильный черновик в общем Document/Store, migration 4→5, API v5; CI ожидается. Далее финализация и постоянные игровые переходы с проверкой готовности, выдача стартового имущества единожды. Не вводить отдельное хранилище по редакциям.

HB-013R4B: #85 green/merged; actual starter state in the same schema5 record, one-time initialization and internal receipt-guarded transitions. CI pending. Public API v5 remains draft-only; profile activation waits for actual supported rules and strict gameplay API. No parallel store.

HB-013R4C: #86 green/merged; persisted session commands for time, turn, rest, Stonecunning and spell costs, CI pending. Next actual inventory and advancement, weapon transactions and readiness/wire/API.

HB-013R4D: #87 green/merged; actual canonical inventory and level-up transactions with preserved balances/initial history, CI pending. Next durable weapon outcomes, remaining life operations and gameplay wire/readiness. I18N before first working UI.

HB-013R4E: #88 green/merged; persisted life and single-actor weapon costs/results with historical evidence and receipts, CI pending. External target writes/encounter journal deferred. Next public gameplay readiness/wire/API, I18N before first working UI.

## Уточненная граница разработки (2026-12-01)
PR #89 green/merged (277d804a, CI 46657789011, merge 8e58e12d). Пользователь подтвердил: умный лист, не VTT. Исключить persistent encounter/цели, автоматические target writes и транзакции нескольких участников, карты/токены, синхронный боевой движок и общий боевой журнал из критериев MVP и очереди ближайших работ. Это не отложенные блокеры игрового API. Сохранить расчетные helpers и гипотетические сценарии OPT-01–03. Личный журнал бросков PLAY-05 остается.
HB-013R4F: версионированное представление листа/текущих остатков; пользовательские подтверждения собственных операций (вместо обязательного encounter controller), локальные ходы и необязательный контекст цели, ручные и цифровые броски без противника, ясное обозначение поддерживаемого среза и недоступных механик; затем API собственного листа. I18N RU/EN до первого рабочего frontend, далее утвержденная компоновка и рабочий вертикальный срез. Расширение классов, каталогов и Homebrew, рекомендации, кампании и наследование типов сохраняют свои этапы. Не ждать реализации автоматического состояния целей для интерфейса.

HB-013R4F partial: личный ход без внешнего owner ID и сохраненный бросок без цели/КБ; дальнейшие read model/wire/API, цифровое подтверждение/receipt, личный журнал и завершение собственного хода остаются открыты. CI ожидается.

HB-013R4F: #91 green/merged; следующий пакет personal end-turn and confirmed manual action spend (CI pending). No simulated other actor, no implicit time. Read model/wire, digital confirmation/history and gameplay API remain.

HB-013R4F: #92 green/merged; digital weapon/death saves and free rolls, bounded personal recent history, receipt replay (CI pending). No public activation. Next read model/wire and limited authenticated API; I18N before UI.

HB-013R4F: #93 green/merged; StarterSheet v1 detached owner-scoped projection/wire (CI pending), no new schema or enabled profile. Next bounded authenticated gameplay API with explicit partial readiness; I18N before working UI.

HB-013R4F: #94 green/merged; development-only opt-in starter preview HTTP read/write adapter with explicit partial coverage (CI pending). Rest/advancement/contextual previews and automatic check rolls remain. No production profile activation; I18N before UI.

HB-013R4F: #95 green/merged; rest/advancement HTTP adapter in progress, next personal check/correction and contextual weapon preview. I18N before UI.

R4F: check rolls and bounded confirmed resource correction added to same preview group (CI pending).

R4F: contextual weapon preview added, exact revision and read-only; PR #96 extension group published (CI pending). Next I18N foundation after green merge, remaining partial mechanics explicitly tracked.

HB-I18N: #96 green/merged; localization foundation with separate embedded RU/EN resources, exact content identity, static endpoints and browser preference/offline cache. CI pending. Next first working Classic v4 frontend slice; full translations, search, UX and accessibility acceptance remain ongoing.

- HB-I18N search: client matches English and Russian names in exactly the requested profile/catalog/version/kind, case/whitespace and ё/е tolerant, locale-aware sorting and stable IDs. Tests for cross-edition/version exclusion and translated query after switching locale. Explicit alias resources and full-text description search remain pending. CI required.

HB-UI: #97 green/merged; first real Classic v4 live sheet preview against existing API (CI pending). Next browser/device/a11y verification and complete sheet interactions (rest choices/advancement, attack context/manual dice, inventory), then separately approved creator/library screens. No production profile activation.

HB-UI: #98 green/merged; rest candidate and canonical acquisition projection, richer weapon context in next interaction group (CI pending).

HB-UI expanded interactions: inventory, two-stage rest preview/confirmation, contextual manual/digital weapon dice. CI pending. Next actual browser smoke and advancement/remaining choice forms, then design-approved library/creator screens.

HB-UI: real Chromium desktop/mobile smoke test added to interaction PR; pending CI. Comprehensive UX/accessibility and full advancement remain.

HB-UI #99 merged green; advancement planning and preview plus rest choice projection (CI pending), then form integration. Catalog coverage stays partial.

HB-UI progression: localized staged advancement and long-rest preparation/mastery choices, exact balance policies and read-only previews, browser level-up coverage added; CI pending. Further catalog coverage and independent creator/library screen design remain.

HB-UI: #100 merged green; personal initiative, origin base speed, AC/check explanations, training and spell search/filter. CI pending. Next theme preferences and remaining main-sheet completeness; user manual checks when sufficiently complete, then agreed new screen designs.

HB-UI themes: five preset palettes and custom validated colors, device-local preference, no sheet mutation. CI pending. Remaining UI work includes real character library/creation, portrait/notes and full content descriptions.

HB-UI personal text storage/commands (CI pending); binary media validation/storage and secondary tab design follow. #102 green/merged. Creator and library design approval remains required.

HB-UI media preprocessing implemented; next separate owner-scoped binary aggregate, quota, attachment ordering and actual portrait upload/read/delete. No Base64 in character document/receipts. Secondary tab layouts to be agreed; UI not implemented for personal text yet.

HB-013M: #103 merged green; private PostgreSQL binary aggregate with independent revision and slots (CI pending), then authenticated HTTP and portrait header controls. Secondary tab layouts await approval.

HB-013M authenticated media HTTP implemented, portrait UI next in same group; CI pending.

HB-013M main header portrait integration with upload/replace/delete and independent media receipt handling (CI pending). Next design-approved personal tabs and attachment management, then creator/library design. No local/manual testing yet.

HB-013M: #104 merged green. User reduced image UX to simple upload/display/replace/delete and automatic fit with existing limits. No additional image editing/caption/reorder features. Next agreed personal-tab layouts, simple controls, then character creator/library design.

MEDIA-01 additional user decision: server-side upload compression plus private IndexedDB cache-aside with versioned asset IDs, quota/eviction and authenticated manifest; reuse ADR-002, no public HTTP cache of private media, no separate photo editor or full offline promise. Implement bounded compression and cache in a focused next group, alongside personal-tab integration after layout approval; PWA offline/sync remains later.

MEDIA-01 #105 green/merged; server compression implemented for new upload/replace, tests pending CI. IndexedDB cache-aside next within group.

MEDIA-01 private IndexedDB cache-aside for portrait implemented; browser cache hit/miss/eviction/logout validation next. Descriptive tabs use same loader later.

MEDIA-01 cache integration browser regression added (reload, eviction, replacement, deletion, LRU, logout); final CI pending. Next personal-tab design and basic text/attachment controls.

#106 green/merged; media online compression/cache complete. Personal tabs and character builder v1 interactive variants published for design approval; implementation after explicit choice, then library design. Main sheet unchanged.

Personal-builder v2 supersedes v1 UX proposal per user feedback. No extra image features; one optional personal step, rule-set-first creation, identity grouping, class selection, abilities/skills, contextual choices, review. Await approval of revised builder layout; then implement with server-driven choices. Main Classic layout unchanged.

V3 replaces earlier design proposals: blank constructor, no standalone personal page, optional personal step, BG3-inspired creation and level-up preview. Explicit approval then server-driven implementation. Existing Classic sheet and mechanics unchanged.

Preserve approved Classic v4 main sheet. Apply BG3 interaction inspiration only to creation and level-up choice/preview screens, returning to the existing sheet on completion/cancellation. No main-sheet redesign; v3 detailed design approval still pending.

V3 design direction approved; #107 merged green. HB-UI creator server first slice (catalog, gaps/preview, atomic confirmation) implemented; CI pending. Next staged editor, actual equipment/choice details and uploads, bilingual UI, advancement layout integration, library. Classic main layout unchanged.

First live creator UI implemented in group: both starter editions, fighter/wizard, supported cash equipment, manual/array/point-buy/recorded rolls, actual server preview, personal details and queued images, return to Classic. Browser tests and remaining gaps before merge. Advancement redesign and library next.

HB-UI: #108 merged after CI #258. Next isolated level-up workspace: staged card choices, preserved form drafts on back navigation, server plan/preview/confirmation, unchanged Classic layout; browser regression extended. Catalog and policy limitations unchanged; CI pending.

2026-12-02: #109 merged after CI #260. User approved creator/level-up concept v7 with strict class-skill cap; exact interactive HTML and design contract archived under docs/design/prototypes/personal-builder-v7. First real-data integration: conditional origin stages, source-local choices, server-projected class features and wizard quotas, ability/skill breakdown, mobile stage navigation. CI pending. Only supported starter catalog is exposed; expand descriptions, equipment, classes/subclasses and library incrementally. Classic layout unchanged.

2026-12-02: #110 final CI #263 green, merged b65236ce862f9efe6b0d19f5013d72b4797ab1b8. Desktop-first target replaces mobile-first sequencing: (1) local Compose and persistent DB, existing auth, real app smoke; (2) package/source registry and edition-isolated open data coverage with validation; (3) complete mechanical coverage of imported classes/origins/feats/spells/equipment including level-up, inventory, magic items and artifacts; (4) library/import and local acceptance; (5) mobile polish. dnd.su/next.dnd.su source UX, licensed sources only. First Compose and actual source filter in current PR; catalog remains partial. No fake unsupported options or cross-edition mixing. CI pending.

#111 merged green (#266). User correction: single source dropdown, grouped by source family and individual source; multiple data providers allowed for completeness, dnd.su UX only. Source grouping/filter integration added in follow-up, CI pending. Next data registry/import and coverage rather than another redesign. Do not equate illustrative categories with available sources.

HB-CONTENT (desktop-first, user 2026-12-02): #112 merged green. First reproducible offline-at-runtime SRD reference snapshot; import, integrity, source/counts API, tests. Next reconcile 5.2.1, validate actual data and implement class/origin/feat/spell/item mechanical support in coherent groups. Full licensed catalog target includes supplementary packages, not only SRD; user wants real local desktop use before frontend polishing. Existing Classic and v7 UX remain intact.

2026-12-02: #113 CI #272 success, merged cf5e113fbf7a260b02594d7393f2077266f4e982. User explicitly rejects SRD-only catalog scope. Expanded factual subclass source index (docs/rules/subclass-source-index.json/.md): 118 official 2014 names, 56 official 2024 names, 96 2014 and 1 2024 additional source records from pinned Open5e. Not exhaustive, not mechanically enabled; commercial texts not bundled, OGL candidate license review pending. Next broad licensed package import and rules coverage; frontend unchanged.

#114 merged green (#274). Continue source discovery and verified import, first additional CC BY reference package and edition-specific source registry; then mechanically enable class/origin/subclass rules in versioned catalogs, add source filters for subclass choices when available. Do not equate discovered sources or downloaded reference records with playable choices. Desktop-first target unchanged.

Source dropdown also added to currently supported class/subclass selection in advancement. Full first-level conditional subclass page follows actual expanded class mechanics, not mock data. UI work otherwise deferred until local acceptance.

Приоритет до первой локальной поставки (повторно подтвержден пользователем 2026-12-02): упростить текущие модели и контракты вместо поддержки исторических промежуточных форматов. Не выделять отдельные этапы совместимости/миграции старых тестовых сохранений. Расширять актуальный игровой каталог и механики, согласованно обновляя backend/frontend/test fixtures. D&D 2014/2024 остаются отдельными правилами. Сохранение актуальных персонажей и тесты обязательны; автоматического удаления БД нет. #115 merged after CI #276; next actual origin/class mechanics rather than compatibility layers.

#116 merged green (#278). Actual playable origin expansion begins with standard human, lightfoot halfling, half-orc 2014 and halfling 2024; current origin revisions, source-local languages, resolved grants in sheet, explicit manual contextual traits. Next implement missing trait transitions and extend spell/feat-choice architecture, remaining origins/classes. No work on historical save compatibility. Full app not ready until remaining coverage is implemented and local smoke passes.

#117 green (#281), merged. Half-orc trait mechanics follow: critical damage extra die, optional endurance and long-rest recovery with actual damage transition. Continue broader origin/class/spell/item coverage and local acceptance; do not treat these two traits as full catalog readiness.

2026-12-02 — batch origin coverage after #118 green CI #283, merged 18ab6db1e0226c38ff609feaa4d012e6ea8004ed. Adds all nine open SRD species per edition, 2014 High Elf/Rock Gnome and ten Dragonborn ancestries, 2024 elven/gnomish/tiefling lineages, ten Dragonborn and six Goliath ancestries. Actual selected ASI, skill/language conflict validation, level-gated spell entitlements, elven weapon proficiency, Orc endurance. Manual-use resource pools for breath, adrenaline, giant boons, flight and forest gnome spell, rest recovery. Contextual abilities, spell casting, heroic inspiration and nested human feat choices remain explicitly manual, not full automation. Source: SRD 5.1 and 5.2.1 CC BY 4.0, https://www.dndbeyond.com/srd; pinned Open5e. No claim of all non-SRD official/supplemental species (including Aasimar 2024, other 2014 subraces, UA etc.). Tests exercise all 46 current species/lineage combinations. CI pending. No legacy compatibility work or frontend redesign. User requests full functional groups per interaction, not one race per turn.

2026-12-02 — #119 green CI #287 merged 5e92bbb3559d06f1bfc36d787fb1ba956b141130. New class group integrates 12 base classes per edition and one open SRD subclass per class, correct class/edition selection level (2014 level-one subclass stage), first-class saves, hit dice, skill counts, starting gold, initial and multiclass weapon/armor training, nonstacking Extra Attack, spell/pact capacity via existing magic engine. New classes explicitly marked manual for incomplete class choices, spell acquisition, special actions, tools, subclass effects and multiclass skill grants. Only gold alternative enabled for new classes; no fabricated equipment packs. 2014 rogue Performance allowed, 2024 not. No claim of full class automation, full PHB or supplemental coverage. SRD 5.1 and 5.2.1 CC BY 4.0, https://www.dndbeyond.com/srd; verified pinned Open5e core traits. CI pending. No legacy compatibility layer or sheet redesign.

Same class batch: 187 (2014) and 188 (2024) manual level-feature records imported from pinned source; added manual class resource counters for 2024 Rage/Wild Shape, both editions' Bardic Inspiration, cleric/paladin Channel Divinity, Ki/Focus, Lay on Hands, Sorcery Points, 2024 Innate Sorcery. Actual capacity and rest rules, manually corrected balance, no claim of action/effect automation. 2014 Rage/Wild Shape omitted from counter group pending unlimited capstones. Tests for 20 additional class creation/save/restore paths, first-level subclass client payload, resource recovery definitions. Prior CI #289 success on initial class foundation head fff07ca59e0eca48cdc3f587fda345164934a4ad; new head CI pending. Some untranslated feature names fall back to English; explicit manual suffix. Full non-SRD subclasses remain unimplemented.

2026-12-02 — #120 final CI #291 green, merged 79ae1eb71ea04abc39ccea53a9eeab088b0b1d09. Magic batch: full open spell metadata v4 (319 2014, 339 2024), verified base class list source 5e-bits/5e-database a6212beb4b278917c2cff41c2b04c4ef4f3e0d6f and Open5e pinned save metadata. All ordinary casting classes have class-level quotas and validated first-level selections, actual casting ability and compatible slot calculation, confirmed cast spends current resource, restore overlays balances. Long casting only allowed when untracked and confirmed. Existing spellbook remains distinct. Manual effect metadata only for most spells; subclass grants, ritual/concentration automation, higher level selection and rest replacements for non-wizards not yet wired. CI pending. No UI redesign or local acceptance claim.

Same magic batch: ordinary class spell additions are integrated in actual level-up plan, candidate preview and confirmed command; previous 2014 daily prepared lists may defer filling expanded quota until long rest. Daily preparation now supports Cleric/Druid both editions, Paladin 2014 unrestricted, Paladin/Ranger 2024 one replacement; verifies actual class list, capacity, spell level, duplicate picks, 2014 study time, confirmed long rest and current resource balances. Level-up replacements, class-specific always-prepared spells, extra cantrips and Mystic Arcanum remain outstanding. Added pure rule/advancement regression tests. Latest CI pending; no full local startup claim.

HB-ITEMS current batch (#122): catalog/ownership, acquisition search, actual confirmed attunement and release, known inventory weight; complete the same PR's CI before merge. Next dependent mechanics: actual equipped magic effects (not attunement alone), charges/recovery, armor penalties, consumable use and complete local acceptance. No claim of full magic automation.

HB-ITEMS same group: implemented armor consequences, passive effects of four items, all four healing strengths, nine charge-bearing wands, separate dawn and actual action expenditure. Remaining item gaps: complete magic-item effects and spell scroll activation, more charge definitions, packs and containers, carry limits, source translations; next groups should integrate these rather than claim exhaustive rules. #306 and #307 passed including browser for intermediate heads; final expanded batch CI required before merge. Desktop local acceptance still outstanding.

HB-PACKS #123 merged after #317 green. HB-MAGIC-ITEMS #124 adds spell-specific scroll acquisition/casting, resistance rings and timed potions, brooch defense, death-save bonuses and Pearl of Power real resource restoration. #319–321 passed on intermediate heads; final expanded tests pending. Remaining: other active magic item effects, crafting/copying, temporary slot conversion, spell target effects, concentration and complete local acceptance. No claim of exhaustive automation.

HB-EFFECTS — первый сквозной срез временных заклинаний и концентрации в Classic. [Сделанные механики и границы](../modules/starter-spell-effects.md). Продолжение семейства: состояния помимо недееспособности, изменения базовых характеристик, специальные варианты длительностей, бюджет движения при смене скорости в ходе.

HB-EFFECTS, продолжение — состояния захвата, отравления и опутывания, пересчет остатка личного движения в ходе и длительности четырех семейств заклинаний. Остаток семейства: модификаторы базовых характеристик, прочие состояния и длительности, расширение эффектов на собственном листе.

HB-EFFECTS: собственные Mage Armor и False Life, временные Сила и Интеллект от настроенной экипировки. Далее — Телосложение с отдельной политикой максимума HP, дополнительные эффекты и состояния.

HB-EFFECTS: собственные аксессуары с числовыми модификаторами и единым механизмом расчета применяются в Classic. Профили кампаний в будущем смогут использовать те же типизированные источники. Отдельно остается политика изменения CON и максимума HP, дополнительные типы предметов и более узкие условия действия.

HB-EFFECTS: независимые числовые строки одной цели поддерживаются сервером; следующая зависимая задача остается CON/HP, включая восстановление сохраненного состояния, отдых и повышение уровня. CI пакета ожидается.

HB-EFFECTS: собственные CON/maximum_hp свойства и общая политика ограничения текущих HP интегрированы в расчет сохраненного листа, отдых и прогрессию; CI ожидается. Далее расширение типов предметов, условий и собственных эффектов.

HB-EFFECTS: собственные доспехи, щиты и прочие неоружейные типы, условные свойства на основе экипировки, CI ожидается. Следующий блок — исполняемое собственное оружие с локальными бонусами атак, затем дополнительные состояния/самоэффекты.

HB-EFFECTS тот же пакет: собственное оружие с локальными бонусами исполняемых атак на базе каталога. CI ожидается; далее редактирование базовой формулы и атак, более сложные условия и дополнительные состояния/самоэффекты.

HB-EFFECTS: редактор базового урона и именованных вариантов оружия, CI ожидается. Следующий блок — отдельные собственные действия/ресурсы и временные эффекты предметов; отдельные свойства оружия и фиксированный первичный урон пока ограничены.


## Критерий готовности настольной версии (уточнение 2026-12-02)
Пользователь не считает промежуточную локальную альфу целевой приемкой. До итогового ручного тестирования настольная версия должна быть функционально полной: создание и повышение уровня, полный согласованный игровой каталог за пределами SRD, классы/подклассы/расы/черты, заклинания, предметы, действия, ресурсы, состояния, Homebrew, библиотека и ранее запланированные настольные возможности. Наличие записи индекса не означает подключение механики. Внешние факты и решения мастера остаются подтверждаемыми вручную; не строить VTT. Лицензионно допустимые определения и пользовательские пакеты должны быть отделены от закрытых коммерческих текстов. До итоговой приемки также реализовать запланированные настольные кампании, оптимизатор и offline в согласованном объеме; после нее остаются исправления, развёртывание и мобильное приложение. Это цель, а не утверждение текущей готовности. Работать крупными связанными пакетами, отдельными логическими коммитами, зеленый CI перед merge и следующим зависимым блоком. Classic v4 и RU/EN сохраняются.

HB-EFFECTS: собственные пулы, стоимость действия и именованные способности с временными модификаторами. CI ожидается. Далее броски атак/Сл/урона/лечения собственных действий, более широкие условия, дополнительные состояния и механическая интеграция контента согласно обновленной настольной контрольной точке.

HB-EFFECTS: собственные способности получили структурированное разрешение атаки/Сл/урона/лечения/временных HP; CI ожидается. Следующий блок — расширение условий и целей модификаторов, общая интеграция состояний и механик классов/контента.

HB-EFFECTS: расширенные типизированные свойства (проверки/инициатива/скорость/защиты/границы/режимы), комбинированные условия. CI ожидается. Далее расширенные правила длительности и сочетания эффектов, привязка к классовым и расовым способностям, остальные состояния и полный игровой каталог.

HB-EFFECTS: расширенная длительность и группы замены, включая общую концентрацию. CI ожидается. Далее состояния и их последствия, особые спасброски, универсальные ресурсы/действия вне предметов и подключение каталогов.

HB-EFFECTS: расширены личные состояния, защита от состояний и контекст проверок; CI ожидается. Далее повторные спасброски с DC и окончанием эффекта, универсальные ресурсы/действия вне предметов, интеграция классов и рас.

HB-EFFECTS: повторные спасброски по снимку эффекта и личные группы способностей с ресурсами, масштабированием уровня/мастерства и предпросмотром повышения уровня. CI ожидается. Далее автоматические выдачи из классовых/расовых/подклассовых определений, классовый уровень и условные формулы, расширенный каталог и Homebrew; расписание повторных спасбросков и остальные условные последствия сохраняются в backlog.

HB-FEATURES: первая интеграция приобретенных способностей из каталога без дублирования ресурсов, класс-специфичное масштабирование, 15 ID действий барда/плута/монаха/паладина и двух видов, включая два подкласса. CI ожидается. Далее пассивные расовые/классовые/подклассовые модификаторы, Rage, Action Surge, Flurry, снятие состояний, интеграция черт и полный каталог, затем Homebrew. Не считать ручные ссылки и внешние контексты автоматическими механиками.

HB-FEATURES continuation: paladin condition removal and own aura calculations implemented in a working branch; CI pending. Remaining in the same functional family: Rage with conditional Strength damage and expiration/extension; Action Surge with extra action/attack budgets and spell restrictions; Flurry with independent unarmed attacks; additional passive grants and rest/level-up integration. No VTT target state; external confirmations remain manual.

HB-FEATURES PR #141: expanded class action core Rage, Action Surge, Flurry, ordinary unarmed attacks, Paladin own auras and condition removal, first conditional species defenses and class/subclass passives. CI integrated pending. Continue missing passive/active rules and content by class/subclass/species/feat, including universal conditional property grants and catalog/Homebrew rule editors. Do not equate manual feature references with implemented mechanics.

2026-12-03: PR #150 continuation (not merged). All SRD metamagic options now have cost/eligibility and recorded use; external outcomes are explicitly confirmed, Quickened/Extended and 2024 combinations/free capstone implemented. Wild Shape: 71 individual SRD 2014 and 65 SRD 2024 beasts at CR <= 1, pinned Open5e revision, corrected invalid octopus stats using official rules. Known-form quota/replacement, resource and action costs, duration, physical ability/check overlay, natural AC, legacy beast HP and overflow, modern temporary HP, primary attack resolution, localized form names and controls. Tireless, Divine Sense, Fast Hands, poison protections and Archdruid initiative recovery also added. Remaining: full beast equipment/trait/special attack/movement interactions, Beast Spells material-component limits, further class/subclass/species and feat mechanics, complete legal catalog beyond SRD. No Homebrew implementation yet. Do not equate reference data or manual confirmation with complete automation. CI #422 green for state core; integrated UI tests pending.

2026-12-03: уточнение пользователя о глубине автоматизации. Главный продукт — интерактивный личный лист: полный каталог допустимого контента, расчёт собственных характеристик, броски, описание эффекта, расход действия/бонусного действия/реакции, ячеек и классовых/предметных ресурсов, восстановление и собственные эффекты. Если внешний эффект нельзя выразить существующими свойствами, достаточно подтверждения игрока, корректной стоимости и описания; не писать отдельный боевой обработчик ради каждой способности. Мультиатака может расходовать одно действие и показывать состав атак без автоматического разрешения последовательности и без обязательного отдельного счётчика. Существующее чистое ядро сохранять; устранять реальные ошибки и недостающие общие механизмы листа. Углубление математических моделей выполнять в OPT по фактическим требованиям сценариев, на независимых копиях, не переносить BG3 или его закрытый контент. Полный каталог, универсальные свойства и Homebrew остаются приоритетами; ручные внешние результаты не блокируют готовность листа.

PR #150: CI #425 прошёл на предыдущем head d7653fc. Следующий небольшой срез закрывает расход действия у описательных способностей зверей, включая мультиатаку, без моделирования чужих целей. Затем каталог/черты и универсальные свойства; экипировку и собственные статы проверять по практической необходимости. Homebrew ещё не начат.

2026-12-03: подтверждено требование ARCH-EXT — упрощать автоматизацию листа, но сохранять общую архитектуру, допускающую будущие кастомные кампании, оптимизатор и потенциальный сетевой слой без крупных переделок. Не реализовывать сетевую игру сейчас. При продолжении HB-FEATURES и Homebrew использовать версионированные определения, общие типизированные свойства, чистые вычисления и атомарные личные команды. См. ADR-005 и AGENTS.md. Точка продолжения HB-FEATURES остается прежней: каталог, черты, универсальное подключение способностей; текущий PR не объявлять завершенным.
