# HB-013R4 — постоянные черновики персонажей

Единая таблица characters и единый Store (Memory/PostgreSQL). Schema 4 — только legacy; schema 5 — только builder draft. Точные profile refs и оригинальные choices обязательны. DB migration 5 меняет CHECK schema_version, не удаляет и не переписывает данные; 4/5 coexist. Legacy WireV4/API не принимает и не возвращает черновики. Профили 2014/2024 остаются planned.

## API v5 (constructor only)

Все маршруты требуют сессии, мутации — same-origin. Owner определяется сервером. Идентификаторы URL-safe. Ответы содержат revision как каноническую decimal string и document {version:5,status:"draft",profile,id,name,draft}. Draft uses BuilderDraftVersion=1, strict nested codec. No HP, current inventory, resource balances, derived values or arbitrary sources accepted.

- POST /api/v5/characters: version=5, operationId, id, name, draft.
- GET /api/v5/characters/{id}: load only draft for owner, 404 for foreign/legacy.
- PUT /api/v5/characters/{id}/draft: version=5, operationId, expectedRevision (decimal string), name, draft. Replace only the draft; exact profile unchanged. May change initial choices while a draft. Replay identical operation returns original revision/document, new stale op=409, changed payload same op=409.

Shared id namespace and operation receipts. No new schema for each edition, no cross-profile name/ID resolution. API v5 draft creation does not grant starting equipment; future finalization must be an explicit server transaction that derives verified initial state once and preserves identity, revision and receipts. No client-supplied derived fields.

## Acceptance
Storage strict codec including legacy roundtrip; PostgreSQL 4→5 with legacy receipt replay and new 2014/2024 rows, Memory+PostgreSQL owner/revision/replay/conflict tests, authenticated HTTP create/load/replace with CSRF guard, wrong route/version/body rejection. Local full tests not run; CI pending.

HB-013R4B: same schema5 record may contain an optional StarterState (version1), initialized only by trusted internal verification, not by v5 HTTP. Original choices still stored once in Draft; current HP/temp/remaining/conditions, owned items, total coins in CP, selected armor/shield/focus, turn and lifecycle stored separately from derived values. StarterCreationGaps checks supported level-one choices and missing/pending gear; empty is not full readiness. InitializeStarterDocument derives initial grants once and rejects already initialized state. Current inventory bounded to subset of issued items until acquisition/purchase commands exist; no refill on decode. Stonecunning active lifecycle only; AC derives from owned selections/training and style. Planned profile status unchanged. CI pending.

Internal verification service ExecuteStarterForVerification uses the same Store.Execute and distinct hash domain for initialize/manual_hp/second_wind; exact profile and revision checked. Replaying initialization returns original receipt without changing current document. New init or draft replacement after initialization rejected. LoadStarterForVerification is internal only; HTTP v5 does not expose initialized records. Manual HP shares existing pure life-state transition; Second Wind uses stored turn/resources. Both save candidates atomically. No client-supplied arbitrary state. CI pending.

HB-013R4C: pure document transitions for explicit tracking mode change (no same-mode reset), ordered turns with derived attack allowance and trusted movement, ordered game seconds, Stonecunning and completed rest. Rest outside tracked combat/active life only, minimum 3600/28800 elapsed seconds for the bounded starter dwarf profiles, applies recovery/choice changes plus ordered time and rest events atomically (two lifecycle sequence numbers). No wall clock, sleep/interruption/daily eligibility inference. Current inventory/coins untouched. CI pending.

HB-013R4C: ApplyStarterCast resolves wizard or Magic Initiate access from saved choices, uses stored action budget and remaining pools. Trusted eligibility/components/reaction confirmation; no target/concentration effects automatically applied. StarterSessionCommand accepts exactly one typed payload (tracking/turn/time/rest/Stonecunning/cast), hashed canonical snapshot in separate domain preserving existing receipts. All operations share existing Store.Execute owner/revision/receipt semantics; not HTTP routes. Memory/Postgres integration exercises tracked bonus and spell spending, expiry, long rest, replay and ownership. CI pending.
