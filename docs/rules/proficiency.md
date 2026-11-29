# HB-002 — бонус мастерства персонажа

Источники: [Free Rules 2024 — Playing the Game](https://www.dndbeyond.com/sources/dnd/br-2024/playing-the-game), [Creating a Character — Multiclassing](https://www.dndbeyond.com/sources/dnd/br-2024/creating-a-character).

Для общего уровня персонажа 1–20 бонус составляет 2 + floor((level - 1)/4). Уровни отдельных классов не используются: их сумма передается как characterLevel. Например, воин 5 / волшебник 3: общий уровень 8, бонус +3.

API: internal/rules/proficiency.Bonus(characterLevel int) (int, error). Уровни вне 1–20 отклоняются; отдельный Homebrew-override бонуса и уровни выше 20 пока не реализованы. CR монстров, навыки, компетентность, атаки и спасброски вне текущего среза.

Тесты всех 20 стандартных уровней и четырех невалидных значений. Чистая функция без случайности, сети и хранилища.
