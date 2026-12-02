# HB-ITEMS: profile-scoped catalog expansion

Source: 5e-bits/5e-database commit a6212beb4b278917c2cff41c2b04c4ef4f3e0d6f, src/{2014,2024}/en/5e-SRD-Equipment.json and 5e-SRD-Magic-Items.json; SRD 5.1 and SRD 5.2.1 CC BY 4.0, see [attribution](../licenses/srd-origin.md). Cross-check: https://www.dndbeyond.com/sources/dnd/basic-rules-2014/equipment and https://www.dndbeyond.com/sources/dnd/br-2024/equipment. Factual metadata only, not copied rules descriptions. Source coverage is not equivalent to exhaustive SRD coverage.

| Source rows | 2014 | 2024 |
| --- | ---: | ---: |
| Equipment | 237 | 182 |
| Magic items (including families) | 362 | 262 |
| Variant families not acquirable | 21 | 6 |
| Armor/shield | 13 | 13 |
| Dice-based weapons | 34 | 37 |
| Concrete acquisition entries | 578 | 438 |

Independent catalog namespaces srd-weapons, srd-ammunition, srd-starter-gear, srd-gear, srd-magic-items. Version v1 is replaced in the pre-release application without compatibility shims; old test saves may require explicit recreation; no data deletion. All acquired items use existing confirmed price, profile-specific template, actual wallet debit, quantity, ownership and persistent validation. Prices and weights use CP and milli-pounds per unit; fractional CP or unspecified/placeholder values remain absent. Corrected known 2024 source errors for Hide Armor and equipment prices/weights against the official table. Other source omissions/errors require follow-up verification. Magic rarity and attunement requirement are metadata only; acquisition does not grant effects, charges, spell access or actual attunement. Magic weapons/armor are stored as manual other items until proper base selection and mechanics exist. Variant families are retained in embedded data but cannot be acquired as concrete items. Non-dice special weapons (blowgun, 2014 net/lance) remain manual. Armor formula and shield bonus are real; strength/stealth tags are metadata only. Pack contents and gear usage, mount/vehicle mechanics, item effects, complete localization and source gaps remain open. Existing acquisition dialog now supports text filtering, price, rarity, and manual/attunement metadata. Reach weapons permit 10 ft; Cleave and mounted lance grip still require manual adjudication. No new UI layout.

Verification: regression matrix validates all acquirable rows, armor cap, magic manual state, detached snapshots and family rejection. Local runtime unavailable; CI required before merging.

Same HB-ITEMS group: actual confirmed attunement/release per owned instance, maximum three distinct template identities in both supported editions, removal/death cleanup, read-only sheet and RU/EN controls. User/GM confirms rest, curses and prerequisites outside the sheet; no automatic recovery or activation. Rules: https://www.dndbeyond.com/sources/dnd/basic-rules-2014/magic-items and https://www.dndbeyond.com/sources/dnd/br-2024/equipment. Known carried item weight is quantity multiplied by unit weight; missing weight reported separately, no automatic encumbrance or coin weight. Effects and charges still manual. CI pending.

Armor integration: actually worn armor imposes Stealth disadvantage, unmet STR reduces walking speed by 10 ft (2014 dwarf exception), lack of training blocks spellcasting and imposes STR/DEX check/save penalties (weapon path already handles attack penalty), 2014 untrained shield also applies; 2024 untrained shield only loses AC benefit. Actual check rolls and initiative share the same derived penalties. Turn movement remains explicitly confirmed, UI defaults to armor-adjusted speed. Sources: https://www.dndbeyond.com/sources/dnd/basic-rules-2014/equipment and https://www.dndbeyond.com/sources/dnd/br-2024/equipment. No global condition/speed stacking claimed. Normalized 2024 Luckstone ID to localization-safe form; regression covers all acquisition IDs. CI pending.
