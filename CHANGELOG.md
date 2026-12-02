# Changelog

## Unreleased
- Собственные предметы редактируются строками свойств, включая типизированный дополнительный урон с кубиками и модификатором характеристики.
- Редактор собственных аксессуаров в Classic и общий расчет числовых модификаторов предметов.
- HB-EFFECTS: активные предметы меняют Силу и Интеллект, Mage Armor и False Life применяются к собственному листу.
- HB-EFFECTS: состояния захвата, отравления и опутывания, пересчет личного движения и длительности заклинаний от круга ячейки.
- HB-EFFECTS: временные эффекты заклинаний и концентрация, спасброски после урона, недееспособность и собственные эффекты КД, скорости и Скрытности в Classic для 2014/2024.
- Инициализированы инструкции агентам и документация проекта: требования к листу, ресурсам, пользовательским предметам и составным формулам урона, прогрессии, оптимизатору и источникам.
- HB-001: Go-модуль, расчет модификатора характеристики и тесты, конфигурация CI.
- Добавлены регламент небольших итераций, пошаговый план и журнал проверок. Локальные тесты, vet и race пройдены; удаленный CI пока не подтвержден.
- HB-001: удаленный CI подтвержден.
- HB-002: типизированные шесть характеристик, проверка Standard/Homebrew, JSON и бонус мастерства общего уровня 1–20. Локальные тесты, vet и race пройдены; CI HB-002 пока не подтвержден.
- HB-002: CI подтвержден, PR #1 влит.
- HB-003: кости, составной типизированный урон, точные границы и среднее, тесты и валидация; локально проверены новые пакеты, CI и слияние пока не подтверждены.
- Расширены требования и итерации для навыков, числовых эффектов черт, цифровых бросков, контекстных критов и прозрачности источников бонусов.
- HB-003: полный CI подтвержден, PR #2 влит.
- HB-004: история начисления HP, мультикласс, ручные броски и базы, ретроактивный пересчет ТЕЛ, отдельные поправки; полный локальный набор тестов прошел, CI и слияние ожидаются.
- HB-004: CI прошел, PR #3 влит.
- HB-005: чистые операции над HP, раздельные временные HP, лечение, изменение максимума с явной политикой, остаток урона и тесты инвариантов; локальные проверки пройдены, CI ожидается.
- Уточнено автоматическое применение постоянных эффектов полученных черт, без переключателя.
- HB-005: CI прошел, PR #4 влит.
- HB-006: универсальные независимые пулы ресурсов, расход/возврат, ручная коррекция, изменение емкости, JSON и тесты; локальные проверки прошли, CI ожидается.
- HB-006: CI прошел, PR #5 влит.
- HB-007: правила восстановления по событиям, полное/частичное/по броску/по выбору, предварительный расчет и подтверждение, защита снимка и тесты; локальные проверки прошли, CI ожидается.
- HB-007A выделен для интеграции HP и костей хитов с отдыхом.
- HB-007: CI прошел, PR #6 влит.
- HB-007A: интеграция отдыха, HP, костей хитов по классам и индивидуального восстановления ресурсов; единый предварительный расчет и подтверждение. Локальные проверки пройдены, CI ожидается.
- HB-007A: CI прошел, PR #7 влит.
- HB-008: модель шаблонов и независимых экземпляров предметов, создание Homebrew, редактирование, копирование, количество и базовый составной урон. Локальные проверки пройдены, CI ожидается.
- HB-008: CI прошел, PR #8 влит.
- HB-009: модель атак, наследование текущей базы, независимые формулы, действия без урона, добавление/редактирование/удаление, глубокое копирование и тесты. Локальные проверки пройдены, CI ожидается.
- HB-010D1 выделен для контекстных параметров атак и динамических ссылок на характеристики.
- HB-009: CI прошел, PR #9 влит.
- HB-009A: описания и комментарии каждой способности предмета, наследование описания, редактирование и тесты. Локальные проверки прошли, CI ожидается.
- HB-009B запланирован: динамические типизированные формулы с коэффициентами модификаторов характеристик, фиксированные добавки, автоматический пересчет.
- HB-009A: CI прошел, PR #10 влит.
- HB-009B: динамические типизированные формулы урона с целыми коэффициентами модификаторов, разрешение по эффективным характеристикам, наследование, глубокое копирование и валидация. Локальные проверки пройдены, CI ожидается.
- HB-009B: CI прошел, PR #11 влит.
- HB-010: альтернативные формулы КБ, верхние ограничения модификаторов, щиты, условные бонусы, пользовательская броня и расчет по экипированным экземплярам. Локальные проверки пройдены, CI ожидается.
- HB-010: CI прошел, PR #12 влит.
- HB-010A: расчет всех 18 навыков, проверок и спасбросков, ранги мастерства, применимое владение инструментом, именованные числовые поправки, пассивные значения и преимущество/помеха. Локальные проверки пройдены, CI ожидается.
- HB-010A: CI прошел, PR #13 влит.
- HB-010B: базовые эффекты характеристик, источники, условия, cap, приоритет, трассировка, тесты совместимости с навыками, КБ, уроном и HP. Локальные проверки пройдены, CI ожидается. HB-010B1/B2/B3 выделены для дальнейших срезов.
- HB-010B: CI прошел, PR #14 влит.
- HB-010B1: фиксированные и масштабируемые по общему уровню бонусы к типизированным целям, общая валидация источников, трассировка, тесты совместимости. Локальные проверки пройдены, CI ожидается.
- HB-010B1: CI прошел, PR #15 влит.
- HB-010B2: add/set/minimum/maximum для характеристик, составные условия all/any/none, явные группы несовместимости по цели, трассировка операции и тесты. Локальные проверки пройдены, CI ожидается. HB-010B2A выделен для зависимостей и диагностики циклов.
- HB-010B2: CI прошел, PR #16 влит.
- HB-010B2A: строгий граф булевых условий, вычисление зависимостей, диагностика циклов и неизвестных фактов, проверка ссылок обоих видов эффектов. Локальные проверки пройдены, CI ожидается.
- HB-010B2A: CI прошел, PR #17 влит.
- HB-010B3: единый расчетный снимок персонажа с интеграцией фактов, характеристик, HP, КБ, проверок, ресурсов и формул атак. Локальные проверки пройдены, CI ожидается. HB-010B3A выделен для согласования состояния игровой сессии.
- HB-010B3: CI прошел, PR #18 влит.
- HB-010B3A: согласование расчетного снимка с rest.State, явные политики HP/ресурсов, preview/confirm, проверка актуальности и независимость копий. Локальные проверки пройдены, CI ожидается.
- HB-010B3A: CI прошел, PR #19 влит.
- Уточнение пользователя: произвольный порог критов и совместимые источники, предупреждение при выборе и сохранение независимых вкладов при конфликте. HB-010D2 запланирован; изменение только документации.
- PR #20: CI прошел, уточнение порогов критов влито.
- HB-010C: общий резолвер ручных и цифровых бросков, инъекция RNG, выделенный d20, именованные числовые/кубиковые слагаемые, FromCheck и структурированный результат. Локальные проверки пройдены, CI ожидается.
- HB-010C: CI прошел, PR #21 влит.
- HB-010D1: спецификация и подготовка игровых действий, бонус броска, Сл спасброска, динамический урон и метаданные. Локальные проверки пройдены; CI ожидается. HB-010D1A выделен для проверки применимости и затрат.
- HB-010D1: CI прошел, PR #22 влит.
- HB-010D1A: проверка доступности игровых действий, внешних условий, происхождения, дистанции и фиксированных затрат, структурированные причины недоступности и независимый предпросмотр. Локальные проверки пройдены, CI ожидается.
- HB-010D1A: CI прошел, PR #23 влит.
- HB-010D2: порог критов 2..20, set/expand/reduce, контекст, предварительный расчет совместимой части, явные исключения и проверка натуральной грани. Новый пакет локально проверен; полный CI ожидается.
- HB-010D2: полный CI прошел, PR #24 влит.
- HB-010D: исход игрового броска с контекстным критическим порогом, типизированный план ручного/цифрового урона. Код и тесты опубликованы, полный CI ожидается; локальная копия недоступна.
- HB-010D: полный CI прошел, PR #25 влит.
- HB-011: рабочие ADR хранения и offline, C4 DSL и критерии HB-012A..D. Изменения только документации, CI ожидается.
- HB-011: CI прошел, PR #26 влит.
- HB-012A: внутренний документ, строгий кодек и проверка согласованности состояния, тесты опубликованы; CI ожидается. HB-012A1 выделен для внешнего DTO.
- HB-012A: CI прошел, PR #27 влит.
- Уточнение пользователя OPT-02/03: широкая библиотека игровых сценариев и симуляций, многоэтапные социальные и исследовательские задачи, воспроизводимость, веса и неопределенность. Только требования и план.
- OPT-02/03: CI прошел, PR #28 влит.
- HB-012A1: отдельный внешний формат документа v1, точные int64 строки, строгий кодек и тесты; CI ожидается.
- HB-012A1: CI прошел, PR #29 влит.
- HB-012B: прикладной сервис, атомарный порт, MemoryStore, ревизии, квитанции и изоляция владельцев; тесты опубликованы, CI ожидается.
- SYS-03: Google OIDC и серверные сессии в HB-012C1, до публичного HTTP. ADR-003, только план интеграции.

HB-012B завершен, PR #30 влит; HB-012C: PostgreSQL Store, миграция и интеграционные тесты опубликованы, CI ожидается.
- HB-012B: CI прошел, PR #30 влит.
- HB-012C: PostgreSQL Store, миграция, начальная схема пользователей/сессий и интеграционные тесты, PostgreSQL service CI. Код опубликован, CI ожидается.
- HB-012C: CI с PostgreSQL прошел, PR #31 влит.
- HB-012C1A: ядро аутентификации, одноразовые попытки, внутренние аккаунты, сессии и отзыв, тесты с PostgreSQL; CI ожидается. HB-012C1B выделен для реального Google OIDC и HTTP auth.
- HB-012C1A: CI прошел, PR #32 влит.
- HB-012C1B: Google OIDC адаптер, HTTP auth, cookies, CSRF Origin и middleware; тесты опубликованы, CI ожидается. Go минимум 1.25.0. Живой вход требует конфигурации.

- HB-012C1B: CI прошел, PR #33 влит; PR #34 закрыт как дублирующий.
- HB-012D1: защищенные create/load/commands endpoints, строгие DTO, точные int64 и тесты; CI ожидается.

- HB-012D1: CI прошел, PR #35 влит.
- HB-012D2: серверная точка входа, DB/OIDC startup, loopback bind, health/readiness, таймауты и graceful shutdown; CI ожидается.

- HB-012D2: CI прошел, PR #36 влит; PR #37 закрепил согласование дизайна.
- HB-013A: уточнены UI-01/02 — классическая структура листа D&D, независимые пользовательские темы и фон; требуется согласование макетов.

- HB-013A: PR #38 влит; уточнены баланс плотности, три компоновки и контраст пользовательских тем. ORIGIN-01: раса/подраса, автоматическая выдача особенностей и учет в рекомендациях; реализация запланирована.

- HB-013A: PR #39 влит; уточнены основной лист, стоимость действий, единый пул заклинаний, выбор ячеек и масштабирование; RULESET-01 D&D 2014/2024, ADR-004 и план миграции. Реализация ожидается.

- HB-013A: PR #40 влит; утверждена «Классика» v4 с отдельными вкладками для второстепенных сведений. MEDIA-01: портрет и изображения в описаниях; требования и план, не реализация.

- HB-013A: PR #41 влит.
- HB-013R1: статический реестр точных профилей, legacy классификация, planned 2014/2024 и тесты; CI ожидается.

- HB-013R2: разрыв совместимости разрешен пользователем на альфа-стадии; единственный актуальный профильный формат, API v2, baseline 2, тесты. CI ожидается. Конвертация редакций не планируется.

- HB-013R2: CI обнаружил несоответствие gofmt в service_test.go, отступ исправлен; повторная проверка ожидается. RULESET-02/CAMP-01: архитектурное направление правил кампании и будущего кабинета мастера, без реализации.

- HB-013R2: повторный CI success, PR #44 влит.
- HB-013R3A: политика восстановления костей хитов 2014/2024, распределение между пулами, provenance и типизированный override, тесты. CI ожидается.

- HB-013R3A: CI success, PR #45 влит.
- HB-013R3B: типизированная политика короткого отдыха 2014/2024, независимые overrides, тесты и аудит остальных различий; CI ожидается.

- HB-013R3B: CI success, PR #46 влит.
- HB-013R3C1: независимый резолвер истощения 2014/2024, условное восстановление, типизированный override и тесты; CI ожидается.

- HB-013R3C1: повторный CI success, PR #47 влит.
- HB-013R3C2: независимый жизненный цикл экземпляров эффектов по игровым событиям, счетчики и причины завершения, тесты; CI ожидается.

- HB-013R3C2: CI success, PR #48 влит.
- HB-013R3C3: явные привязки lifecycle к числовым вкладам и перерасчет снимка, тесты; CI ожидается.

- HB-013R3C3: повторный CI success, PR #49 влит.
- HB-013R3C4: lifecycle-aware согласование session с явными resize-политиками и общим helper, тесты; CI ожидается.

- HB-013R3C4: CI success, PR #50 влит.
- HB-013R3C5: единый альфа-контракт 3, сохранение lifecycle и bindings, точный wire и согласованная валидация session; CI ожидается.

- HB-013R3C5: CI success, PR #51 влит.
- HB-013R3C6A: внутренний ExecuteLifecycle, атомарное сохранение session/lifecycle, ревизии и квитанции, тесты memory/PostgreSQL; CI ожидается.

- HB-013R3C6A: CI success, PR #52 влит.
- HB-013R3C6B: ограниченный защищенный HTTP для ручных lifecycle events, fail-closed resize и тесты; CI ожидается.

- HB-013R3C6B: CI success, PR #53 влит.
- HB-013R3C7/C8: единый пакет доверенной активации и завершенного отдыха с lifecycle, атомарные внутренние операции, тесты. CI ожидается.
- По запросу пользователя режим сводных смысловых групп установлен по умолчанию.

- HB-013R3C7/C8: CI success, PR #54 влит.
- HB-013R3C9: condition-aware расчет, life-state, чистая композиция истощения/отдыха/истечения, тесты; CI ожидается.

- HB-013R3C9: CI success, PR #55 влит.
- HB-013R3C10: alpha contract 4, сохраняемые состояния, согласованные ручные HP/life-events, защищенный API завершенного отдыха, тесты; CI ожидается.

- HB-013R3C10: CI success, PR #56 влит; базовый C закрыт с остаточным backlog.
- HB-013R3D: version-pinned происхождение и grants, правила ASI 2014/2024, расчет числовых вкладов и навыков, тесты; CI ожидается.
- По уточнению пользователя закреплена обязательная фиксация межчатовых договоренностей в репозитории.

- HB-013R3D: PR #57 CI success, влит.
- HB-013R3D: version-pinned starter SRD 5.1/5.2.1, строгий OriginDraft и вычислительный preview, 2024 ASI limit, тесты и атрибуция; CI ожидается.

- HB-013R3D: PR #58 CI success, влит; базовый контракт происхождения завершен в ограниченном объеме.
- HB-013R3E: ordinary/Pact Magic slot progression, class spell access, preview/spend/recovery, simple scaling, edition-specific turn checks, тесты; CI ожидается.

- HB-013R3E: PR #59 CI success, влит.
- HB-013R3E: starter SRD spell catalog, grouped source modes, typed formulas and pure spending, тесты; CI ожидается.

- HB-013R3E: PR #60 CI success, влит.
- HB-013R3F: pure action ledger, бюджеты хода, затраты ресурсов, интеграция каталога магии, тесты; CI ожидается.

- HB-013R3F: PR #61 CI success, влит.
- HB-013R3F: общий ActionView, причины блокировки, preview/use parity, исчерпанные варианты магии, item action preparation, тесты; CI ожидается.

- HB-013R3F: PR #62 CI success, влит; базовая модель действий завершена в ограниченном объеме.
- HB-013R3G: ordered class history, starter classes and advancement choices, prerequisites, HP and magic layout, future plan and origin preview, тесты; CI ожидается.

- HB-013R3G: PR #63 CI success, влит.
- HB-013R3G: fixed class grants, starter session templates, edition-specific Second Wind, pure resource/action/HP transition, тесты; CI ожидается.

## 2026-12-01 — HB-013R3G, переход уровня
- Проверены и влиты PR #64 (CI 46499266139 success) и #65 (CI 46504888179 success).
- Добавлен AdvanceStarterSession: один уровень поверх фактической истории, проверка текущего состояния, явные resize/новые остатки, сохранение Conditions, отсутствие неявного отдыха и частичных изменений. Профили planned; хранение/API не изменены.

## 2026-12-01 — HB-013R3G, выборы конструктора
- Initial class skills и проверяемая книга/подготовка wizard с диагностикой незаполненных выборов; интеграция в общий preview. Профили planned, каталог v1 не расширен.
- По решению пользователя разрешены несколько серверных смысловых групп подряд с информативными отчетами и CI между зависимыми группами.


### HB-013R3G — BuilderDraft v1
- Единый версионированный черновик исходных характеристик, происхождения, истории уровней и классовых выборов; строгий JSON и доверенный повторный расчет. Gameplay schema/API и planned profiles без изменения.


### HB-013R3G — SavedStarterBuild v1
- Внутренний checkpoint исходных выборов и фактических HP/ресурсов/Conditions, доверенное восстановление метаданных и проекции заклинаний с потраченными ячейками. Строгий кодек с точными int64, без активации planned profiles.


### HB-013R3G — переходы над сохраненным билдом
- Pure повышение уровня с новыми wizard acquisitions, Second Wind, расход магических ячеек/действий, завершенный отдых; trusted replay и фактические остатки, без активации профилей и изменения gameplay schema.

### HB-013R3G — starter spell catalog v2
- 10 новых SRD spell definitions, сохраненный v1, явные manual effects, pinning версии при первом wizard level, проверка стартовых квот.

### HB-013R3G — подготовка wizard после отдыха
- Trusted обычная подготовка при подтвержденном long rest с проверкой квот, книги и времени 2014; единый переход с восстановлением ресурсов, без изменения истории и каталога.

### Уточнение архитектуры типа кампании
- Закреплено требование пользователя: все игровые механики определяются системой/редакцией типа кампании, будущие системы не обязаны повторять модель D&D. Текущий объем D&D 2014/2024 неизменен.

### Независимые каталоги типов кампаний
- Зафиксировано требование независимых определений контента каждой редакции, включая предметы; дублирование допускается, обязательные связи между редакциями не нужны. Будущее наследование пользовательских типов с изменяемыми правилами и контентом отложено.

### HB-013R3G — классовые владения и Scholar
- Fixed class training по редакции и первому классу, Scholar 2024 в истории уровня с проверкой владения и Expertise в общем расчете.

### HB-013R3G — боевые стили
- SRD fighting style choices by profile, initial/Champion timing, 2024 primary replacement, Defense AC from actual worn armor, saved level history. Other style effects explicitly unresolved.

### HB-013R3G — профильный каталог оружия и Weapon Mastery
- Независимые starter-каталоги 2014/2024, 19 видов оружия на редакцию; история приобретений mastery 2024, квоты, диагностика и следующие выборы. Эффекты mastery еще не применяются.

### HB-013R3G — Weapon Mastery после отдыха
- Один trusted replacement после долгого отдыха 2024, отдельный хронологический журнал и replay до последующих приобретений, совместный переход с подготовкой и восстановлением.

### HB-013R3G — профильный предпросмотр атаки оружием
- Расчет обычной атаки и базового урона из закрепленного билда/каталога: class/origin proficiency, ability, range/grip/Heavy, Archery/Dueling, GWF dice policy и current mastery. Не исполняет атаку или эффекты.

### HB-013R3G — сводный блок боевых механик
- GWF damage dice execution и exact distribution; Champion critical ranges, typed mastery candidates, Tactical Master; own-turn attack ledger Light/Nick/Loading; canonical owned weapons/ammunition, extra-attack damage, consumption/throw transfer. Target application and persistence remain open.

### HB-013R3G — применение боевых эффектов
- Typed damage defenses, ordinary zero-HP transitions, lifecycle-based Sap/Slow/Vex, target HP/Graze, Topple/prone and confirmed Push in one trusted owned attack candidate. No persistent encounter transaction or profile activation.

### План локализации RU/EN
- Зафиксировано требование переключения языка интерфейса и всего встроенного игрового контента, изоляция переводов по профилям, собственный глоссарий D&D и лицензированные переводы. Реализация запланирована до первого рабочего UI и по мере выпуска контента.

### HB-013R3G — происхождение и стартовые выборы
- Standard languages 2024, overlapping skills 2014 replacement, origin v2 resource pools, Stonecunning lifecycle, Magic Initiate origin choices and free/slot casting, initial equipment/gold preview with explicit unresolved grants. No persistent inventory or profile activation.

- HB-013R3G: ограниченные стартовые комплекты классов 2014 и альтернатива стартового золота по граням; исторические замены Magic Initiate 2024 при повышении уровня. CI ожидается.

- HB-013R4A: persistent profile-specific builder drafts in existing character aggregate, non-destructive PostgreSQL migration 4→5, shared Store receipts and authenticated v5 draft API. Legacy v4 unchanged; no gameplay activation. CI pending.

- HB-013R4B: actual starter state in schema5 aggregate, supported level1 creation-gap validation and one-time initial grants, internal transactional HP/Second Wind verification. Draft API rejects initialized state; planned profiles unchanged. CI pending.

- HB-013R4C: persisted internal session transitions for tracking, turns, time, completed rests, Stonecunning and acquired spell costs with revision/receipt guard. No public gameplay activation. CI pending.

- HB-013R4D: canonical inventory acquisition/removal/equip and receipt-guarded actual level advancement; no implicit refill, property reissue or public activation. CI pending.

- HB-013R4E: persisted life operations and single-actor weapon roll/action/ammo/thrown transitions with historical evidence and existing operation receipts. No automatic target updates or public activation. CI pending.
- Product scope clarified by user: intelligent personal character sheet for externally played games; no VTT, networked combat engine or persistent target/encounter requirement. Personal rolls and advisory calculations remain; future campaigns and optimizer preserved. Documentation only.

- HB-013R4F (partial): personal weapon rolls can omit target identity and AC; unknown normal hit remains unresolved, optional hypothetical damage; ownerless turn command starts the character's own turn. Internal persistence only; CI pending.

- HB-013R4F: explicit personal end-turn and confirmed manual action/movement bookkeeping, preserving reactions and receipt guards. No external actor, no resource effects or public activation. CI pending.

- HB-013R4F: digital weapon/death-save and free rolls with original faces, source and recent personal history (50 entries, 512 KiB); owner/revision/receipt checks before RNG, no public activation. CI pending.

- HB-013R4F: versioned StarterSheet read projection, owner-scoped internal service, actual balances, profile keys, exact decimal int64 and personal history. No public activation; CI pending.

- HB-013R4F: opt-in development-only authenticated starter preview API with strict per-operation payloads, current sheet projection, receipts, life, personal action budget, rolls, cast and inventory. Ruleset status remains planned. CI pending.

- HB-013R4F: confirmed short/long rest and one-level advancement preview DTOs, reused actual balances/receipts and explicit resize policies. CI pending.

- HB-013R4F: personal ability/skill/save rolls with trusted modifiers and historical identity; confirmed correction of existing resource balances only.

- HB-013R4F: read-only contextual weapon preview endpoint with availability reason, cost, attack/damage formula and critical dice count.

- HB-I18N: embedded RU/EN UI and exact-profile content JSON, language resource HTTP endpoints, browser localization module with persistent preference and complete-pair offline cache, test coverage for starter catalog names. Partial labels, not complete game descriptions; CI pending.

- HB-I18N search: client matches English and Russian names in exactly the requested profile/catalog/version/kind, case/whitespace and ё/е tolerant, locale-aware sorting and stable IDs. Tests for cross-edition/version exclusion and translated query after switching locale. Explicit alias resources and full-text description search remain pending. CI required.

- HB-UI: first Classic v4 live sheet shell, RU/EN, existing draft/character access and real gameplay commands with exact receipt retry. Partial development UI, not production release. CI pending.

- HB-UI: exact-revision rest candidate, canonical acquisition choices and weapon properties/ranges exposed in starter sheet (additive fields). No changes to game transition rules. CI pending.

- HB-UI: canonical inventory edits, server-calculated rest comparison with explicit confirmation, manual weapon faces and expanded context. Partial preview, no production activation. CI pending.

- HB-UI: starter development projection and exact-revision level-up plan/candidate endpoints. No new mechanical rules; CI pending.

- HB-UI: staged localized level-up forms using server-derived choices and maxima, explicit balance policy, validated candidate; optional wizard preparation and mastery change at long rest. Partial catalog coverage. CI pending.

- HB-UI: personal initiative roll, origin base walking speed, AC/check contributions, training tab and bilingual spell search/remaining-use filter. No new encounter logic. CI pending.

- HB-UI: five preset themes and validated custom colors, device-local preference independent of gameplay. CI pending.

- HB-UI: literal personal text fields and revision-guarded editing in starter preview. UI and media storage pending. CI pending.

- HB-UI: bounded raster preprocessing, PNG/JPEG re-encoding without original metadata; no upload endpoint or binary persistence yet. CI pending.

- HB-013M: private binary media storage, migration 6, independent revisions, quota and replay-safe metadata-only receipts. HTTP/UI pending.

- HB-013M: authenticated preview-only media manifest, binary reads and raw PUT/DELETE slots, bounded concurrent upload handling and security headers. CI pending.

- HB-013M: main-header portrait upload/preview/replace/remove with private media controller and binary receipt retry; CI pending. No secondary editor or offline/export yet.

- MEDIA-01 scope clarified: simple bounded photo uploads and automatic fitting only; no manual crop, captions or custom ordering. #104 green/merged. Documentation only.

- MEDIA-01: plan server compression on upload and private bounded IndexedDB cache-aside for browser/PWA images; immutable asset IDs, authorized manifest, eviction and server fallback. Documentation only; implementation pending.

- MEDIA-01: new portrait/attachment uploads automatically resized and compressed once; existing images unchanged, no additional dependencies. CI pending.

- MEDIA-01: private owner-scoped IndexedDB image cache-aside and bounded LRU, current portrait uses local Blob URL. CI pending; full offline and descriptive tabs remain.

- #106 merged green; standalone personal tabs / builder v1 design proposal with three variants each. No runtime changes; awaits user choice.

- Revised personal/builder prototype v2 per user feedback, no runtime changes.

- Design proposal v3: blank creation, optional personal stage, BG3-inspired selection cards, live summary and level-up preview. No runtime changes.

- HB-UI: approved v3 creator interaction direction, Classic unchanged. Authenticated preview-only creator catalog, pure review and atomic creation backend; UI pending, CI pending.

- HB-UI: separate live v3 creator page and existing-sheet opening, blank draft, real catalogs, server preview/confirm, text and optional photo queue. CI pending; no redesign of Classic.

- HB-MAGIC: #121 green CI #296, merged.
- HB-ITEMS: profile-scoped equipment/magic item catalogs, ordinary weapon and armor mechanics, confirmed acquisition, price/weight metadata and searchable existing dialog. Manual special effects; CI pending (#122).

- HB-ITEMS: actual confirmed item attunement and release, three distinct item types, cleanup on removal/death; known weight subtotal with unknown units, Classic RU/EN controls. No automatic magical effects; CI pending.

- HB-ITEMS: armor consequences for current equipment, personal checks and spellcasting restriction, armor-adjusted walking speed and RU/EN explanations; safe catalog ID normalization. CI pending.

- HB-ITEMS: actual worn/carried passive effects for four SRD magic items in each edition; derived AC, ability checks/saves and initiative; explicit use and release; CI pending.

- HB-ITEMS: healing potion variants and atomic self-use with actual action expenditure, HP, stack and journal; manual/digital dice. CI pending.

- HB-ITEMS: nine charge-bearing wand types per edition, actual action/charge spend, confirmed dawn recovery, last-charge destruction, manual/digital dice and persisted balances; effects external. CI pending.

- HB-PACKS: actual contents for seven equipment bundles in both editions, starter grant and confirmed acquisition, individually addressable contents without duplicate pack weight. CI pending.

- HB-PACKS: standard equipment packages for all 12 modern classes, explicit tool/instrument/holy symbol choices, actual catalog items and shared creator definitions. CI pending.

- HB-PACKS: derived carrying capacity, size and Powerful Build, known-overload warning, explicit uncounted coin/unknown weight. CI pending.

- HB-PACKS: all 12 legacy class standard equipment plans, explicit independent choice groups and shared creator/server definitions, 2014 Life Domain heavy armor proficiency. CI pending.

- Ordinary inventory containers: persisted whole-stack placement, nested known weight, capacity validation, and safe release on removal. Volume and extradimensional storage remain manual.

- HB-MAGIC-ITEMS: spell-specific scroll acquisition, class eligibility, fixed DC/attack, check and actual consumption with no spell slot expenditure. CI pending.

- HB-MAGIC-ITEMS: concrete resistance ring/potion types, 1-hour actual potion effects, optional typed damage with supported resistance and brooch immunity, death save item bonuses. CI pending.

- HB-MAGIC-ITEMS: Pearl of Power restores an actual expended slot and recharges its daily use at dawn. CI pending.

- HB-MAGIC-ITEMS: service receipt/reload checks and Chromium typed damage and actual scroll use scenarios; final CI pending.

- HB-EFFECTS: independent numeric property rows can share a target; each contributes separately through the common effect resolver. CI pending.

- HB-EFFECTS: custom Constitution and maximum HP properties recalculate from immutable level history; equipment changes clamp current HP without healing, and runtime health metadata is used by rest and advancement. CI pending.

- HB-EFFECTS: Amulet of Health uses the same runtime Constitution/HP source in both editions. CI pending.

- HB-EFFECTS: custom armor, shields, tools, consumables, containers and miscellaneous items; conditional properties follow current armor and shield selection. CI pending.

- HB-EFFECTS: custom weapons inherit a profile-specific base weapon, apply weapon-local attack/damage properties and preserve custom names in roll history. CI pending.

- HB-EFFECTS: customizable weapon damage rows and named attack variants with independent damage overrides, shared weapon action budget and immutable roll evidence. CI pending.

- HB-EFFECTS: custom item charges, action costs, recovery policies and named abilities with consumable use and persisted timed self-modifiers. CI pending.

- HB-EFFECTS: typed custom action resolution for attacks, external saving throws, compound damage, self healing and temporary HP with recorded dice. User-approved cross-chat report example. CI pending.

- HB-EFFECTS: extended properties for skills, saves, initiative, walking speed, ability bounds, roll modes, typed defenses and combined owned facts. CI pending.

- HB-EFFECTS: alternative expiration triggers, explicit round advancement, shared concentration and mutually exclusive replacement groups. CI pending.

- HB-EFFECTS: extended personal conditions, inherited action blocks, forced check failures, typed defenses, conditional save protection and explicit check context. CI pending.

- HB-EFFECTS: repeat saving throws, personal ability groups independent of inventory, level/PB-scaled uses, rest recovery and advancement preview. CI pending.

- HB-FEATURES: first earned class/subclass/species actions, canonical shared pool spending, class-level personal capacity, catalog Dash/attack replacement and localized history. CI pending.

- HB-FEATURES: shared Lay on Hands condition removal by edition, Restoring Touch level gate, personal Aura of Protection and Aura of Courage acquisition guard; Classic RU/EN. CI pending.

- HB-FEATURES: Rage with canonical pool and timed resistances/Strength checks/damage, Action Surge independent turn budget, unarmed and Martial Arts strikes, Flurry independent strikes and conditional class/origin/subclass passives. CI pending for combined slice.

- HB-FEATURES: альтернативные классовые формулы AC, Draconic Resilience HP, классовая скорость, поздние владения спасбросками, Jack of All Trades и Remarkable Athlete. CI pending.

- HB-FEATURES: class skill choices and Expertise, Reliable Talent roll floor with original dice evidence, Sneak Attack conditional damage and tracked per-turn usage, Rage health transition cleanup. CI pending.
