# Starter preview HTTP v1

Limited development integration, not production-ready or full D&D. HB_STARTER_PREVIEW=true requires HB_DEVELOPMENT=true; default false. NewServer registers the routes only in that case, loopback and existing Host/auth/Origin controls remain. Exact registered 2014/2024 v1 profiles remain planned, response coverage starter_partial. No campaign, external target entity or network combat. No schema migration.

GET /api/v5/characters/{id}/starter-preview returns StarterSheet v1 at current revision, 404 for a draft or another owner. POST /api/v5/characters/{id}/starter-preview/commands accepts JSON {version:1,operationId,expectedRevision,profile,kind,payload}; exact profile triple, revision decimal string, owner from session, URL-safe id, 64 KiB. Each operation has an exact case-sensitive key allowlist; no null/duplicate/unknown fields. All fields required unless noted; int64 decimal strings, small counts/distances/faces JSON integer. Each operation except free_roll requires confirmed:true. This is manual confirmation of outside-table facts, not permission to override trusted catalogs or maxima. Receipt replay returns original revision and sheet, not new RNG; clients refresh after stale replay. Existing error codes and CSRF middleware. HTTP error status 503 on unexpected post-commit projection failure; retry original operation.

Operations (payload keys besides confirmed):

| kind | fields |
|---|---|
| initialize | none |
| set_current_hp | value decimal |
| second_wind | face integer |
| tracking | mode tracked/untracked |
| start_turn | sequence decimal, movement integer (confirmed actual allowance) |
| end_turn | none |
| spend_action | cost, distance integer (0 except movement) |
| advance_time | sequence, seconds decimal |
| stonecunning | none |
| cast | accessId, poolId (empty for at-will), reactionConfirmed bool |
| damage | amount decimal, critical bool (already mitigated) |
| heal | amount decimal |
| temporary_hp | amount decimal, replace bool |
| stabilize | none |
| death_save | advantage, disadvantage bool, flat decimal, optional faces array (absent digital) |
| free_roll | d20, advantage, disadvantage bool, count, sides integer (both 0 for no extra dice), flat decimal, optional d20Faces/diceFaces arrays (neither present means digital); no confirmed key |
| weapon_attack | itemId, mode, hands, distance, advantage, disadvantage; optional otherItemId, ammunitionItemId, stat, closeEnemy, lightExtra, useNick, applyStyle, useMastery, tacticalReplace, targetAc positive decimal, attackFaces, damageFaces, rerolls. No target ID or target creature properties. Absent attackFaces means digital (no manual damage/rerolls). Manual attack faces d20 only; damage/rerolls validated by existing rules. |
| acquire_item | catalogId, itemId, quantity, totalCp decimal |
| remove_item | instanceId, quantity decimal |
| equip | armorId, shieldId (empty means unequip) |

Free roll supports one extra dice pool plus a flat modifier and optional d20, not the full internal arbitrary formula. Confirmed movement and externally resolved modifiers remain user input; full conditional effects not inferred. No new resource grants except confirmed canonical item acquisition. Spell cast confirms cost, not applied effects. No target mutation. Weapon execution currently requires tracked own turn. Known AC 1..1000 or omitted; no external creature-only mastery effects inferred. Rest, advancement, contextual previews, automatic checks from sheet IDs, generic manual resource correction and further catalog coverage still pending. No new production readiness claim.

Tests: strict malformed payload, both editions Postgres real-session HTTP auth/CSRF/owner/replay/revision/turn/body limit; default disabled server route. CI pending.

Additional commands (all confirmed:true): rest: event, sequence/seconds decimal; optional hitDice [{poolId,face}], recoveryInputs [{poolId,faces?,choice?}], allocation [{poolId,value}], preparation {prepared,studyMinutes}, mastery {from,to}. advance_level: level {classId,hpMode,hpRaw,subclassId?,asi? [{stat,amount}],featId?,scholar?,fightingStyle?,replaceFightingStyle?,weaponMastery?}; optional wizard {catalogVersion?,cantrips?,book?}, magicInitiate {from,to}, preparedAdditions, hpResize clamp_current/preserve_missing, resourceResize [{poolId,mode preserve_remaining/preserve_spent}], newRemaining [{poolId,value}]. Nested fields strict; decimal strings for balances. Existing transitions validate completeness, actual capacity changes, rest time and costs. No rest inferred from advancement. CI pending.

check_roll payload: checkKind (ability/save/skill), checkId (stable sheet row), advantage, disadvantage, flat decimal, optional faces (absent digital). Server derives base modifier from saved build inside receipt transaction, records historical check identity and formula; no automatic action/resource spend. correct_resource: confirmed:true, poolId, remaining decimal. Only existing balance within trusted capacity may change, no grant or resizing. These two operations share a separate receipt namespace; no schema migration, optional historical fields omitted for earlier entries.

POST /api/v5/characters/{id}/starter-preview/weapon-preview: {version:1,expectedRevision,profile,payload}, same weapon_attack payload without any faces/damageFaces/rerolls; confirmed context required. Owner/profile/exact revision checked, no operation ID or receipt because no mutation. Returns StarterWeaponView v1 (decimal revision and attack bonus, cost, availability/reason, modifiers, damage components and normal/critical dice plan). No hit/target evaluation, RNG or reservation; execution recalculates. No automatic effect application. All commands remain development-only. CI pending.

POST /api/v5/characters/{id}/starter-preview/rest-preview accepts {version:1,expectedRevision,profile,payload} with exact rest payload. Same auth/Origin/revision, no operation ID or persistence. Returns {version:1,revision,candidate:StarterSheet}; candidate revision is the base revision, never an actual new revision. Execution repeats transition under receipt guard. StarterSheet adds acquisitions (catalogId,catalogVersion,id,name,kind,stackable), sourced from supported templates (weapon catalog, ammunition, four supported gear items), no inferred price, and weapon properties/versatileSides/normalRange/longRange. CI pending.

POST .../advancement-plan accepts the same envelope as rest-preview, payload only {confirmed:true,level:{...}}. Resolves exact next class choice via existing builder preview, returns {version:1,revision,plan:{hpBefore,hpAfter,pools,wizard?}}; pools only changed/new capacities, before absent for new; wizard acquisition counts and pinned catalog options. No actual balances are chosen. First wizard entry defaults to pinned v2; existing wizard version remains unchanged. POST .../advancement-preview accepts complete advance_level payload and returns {version,revision,candidate}; candidate not persisted, normal command repeats full transition. Additive development field exposes next class options, wizard book and prepared quota, mastered and replacement weapons. CI pending.

`edit_personal_text` payload `{confirmed:true,field:"biography"|"appearance"|"notes",text:string}` replaces one literal text field; empty string clears. Combined 8192 UTF-8 bytes, no controls except tab/CR/LF. StarterSheet.personal always projects three strings. Same owner/revision/receipt contract; no storage schema change or mechanical effects. CI pending.

HB-ITEMS commands, same strict owner/profile/revision/receipt envelope and confirmed:true: `attune_item`, `unattune_item`, `activate_magic_item`, `deactivate_magic_item` take instanceId; `drink_potion` takes instanceId and optional faces array (absent digital); `spend_item_charges` takes instanceId, integer amount, optional integer lastFace only when applicable; `item_dawn` takes decimal-string sequence and optional recoveryFaces array of {instanceId,face} (unprovided rolls digital). Potion/charge actions are valid with tracked budget, dawn only untracked and a new confirmed event. All actual changes, rolls and receipt committed atomically. No target/automatic spell effects. See item-catalog.md.

HB-MAGIC-ITEMS: `cast_scroll` payload `{confirmed:true,instanceId,classId,faces?}` (optional d20 faces, digital when required and omitted); catalog-specific scroll consumed on success or failed higher-level check, no slot spent. `restore_item_slot` payload `{confirmed:true,instanceId,poolId}` restores an actually spent eligible slot, daily charge and action spent. `drink_potion` also supports concrete resistance types without dice; `damage` optionally accepts `damageType` and `magicMissile:true` (force only), absent type means already adjusted amount. Sheet exposes `scrolls`, `lastScroll`, `resistancePotions`, `damageResistances`, `magicMissileImmune`, pearl slot choices and fixed dawn recovery. Existing revision/receipt transaction applies.

HB-EFFECTS. Подтвержденные команды `cast` и `cast_scroll` поддерживают необязательное `self` для заклинаний с выбираемой собственной целью. `end_spell_effect` принимает `effectId` из проекции, `set_incapacitated` — `enabled`. В `damage` необязательные `concentrationFaces`, `concentrationAdvantage`, `concentrationDisadvantage` относятся к спасброску Телосложения после урона. Без ручных граней применяется серверный бросок. Все изменения сохраняются через общие ревизии и квитанции. См. [эффекты на листе](starter-spell-effects.md).

В продолжении HB-EFFECTS команда `set_personal_condition` принимает `confirmed`, `id` (`grappled`, `poisoned`, `restrained`) и `enabled`. Это подтверждение события на собственном листе. Применение, отмена и истечение эффекта могут пересчитать остаток движения текущего личного хода с сохранением уже потраченного расстояния.

Для False Life команды `cast` и `cast_scroll` поддерживают `effectFaces` (грани к4, без них цифровой бросок) и `temporaryChoice` (`keep` или `replace`, по умолчанию сохраняется большее значение). У свитка `faces` отдельно относятся к проверке чтения. Расход и эффект собственного листа сохраняются в одной операции.

Команда `save_custom_item` принимает `confirmed`, `name`, `description`, `requiresAttunement` и `modifiers` с полями `target`, `amount`, `perLevel` (необязательно), а при редактировании — `instanceId` собственного предмета. Проекция `customItemModifiers` возвращает правила по идентификатору экземпляра. [Редактор и расчет](item-effect-editor.md).

Свойство `modifiers[].component` у целей `weapon_damage` и `spell_damage` использует общую структуру `{type,flat,dice?,ability?}`. В `weapon_attack` поле `extraDamageFaces` содержит дополнительные физические грани в порядке компонентов. В истории доступно `damage.byType` для многокомпонентного броска.
