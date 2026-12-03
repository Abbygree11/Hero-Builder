# Spells That Don't Suck (STDS) / CC BY 4.0

This project adapts factual spell metadata from the Open5e snapshot at revision `1253adb7e58dde6cae556c6bd3515dcb521b723e`, path `data/v2/somanyrobots/spells-that-dont-suck/Spell.json`.

Spells That Don't Suck by Ben Somers (somanyrobots) and Omega Ankh:
https://www.somanyrobots.com/s/Spells-That-Dont-Suck-compressed.pdf

Includes Kibbles' Casting Compendium 2.0 by KibblesTasty Homebrew LLC:
https://www.kthomebrew.com/krd

License: Creative Commons Attribution 4.0 International, https://creativecommons.org/licenses/by/4.0/
Source record: https://open5e.com/sources/spells-that-dont-suck
Snapshot: https://github.com/open5e/open5e-api/tree/1253adb7e58dde6cae556c6bd3515dcb521b723e/data/v2/somanyrobots/spells-that-dont-suck

Changes: stable namespaced IDs; normalized timing and components, typed class lists and edition isolation; omit unverified attack/save fields and effects; licensed English source descriptions and higher-level text are preserved from the pinned CC BY 4.0 snapshot for manual offline resolution; no artwork copied. Russian translations, where present, are project adaptations, not official source translations. The pinned Open5e set has 180 entries, not a claim to match the latest author release. Combined catalog is an explicit opt-in collection; no SRD spell is overwritten. No endorsement implied.

All 180 names have project-created Russian translations; descriptions remain the labeled English source text until separate Russian translation. Numerical formulas are still manual. CI #461 exposed a duplicate local variable in creator; corrected in the next commit.


PR #150, HB-CONTENT: полный самостоятельный RU перевод правил всех 41 заклинаний STDS уровней 0–1 (включая текст повышения круга там, где он есть). Оригинальный EN текст сохранен. Лист выбирает точные ключи перевода описания и higher-level по редакции/каталогу/версии/ID; непереведенные уровни 2–9 (139 определений) явно показывают оригинал EN, без маскировки fallback и без изменения механики. Draining Bolt отмечает противоречие исходника. Добавлены проверки покрытия и локализации. CI ожидается.


PR #150, HB-CONTENT: полный RU перевод всех 32 заклинаний STDS 2-го круга, включая усиления и блок характеристик звериного духа. Итого 73/180 описаний, 107 остаются EN. Покрытие теста расширено до 2-го круга; механики не изменены. CI ожидается.
