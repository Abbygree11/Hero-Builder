# Журнал проверок

## HB-001
- Локальная изолированная копия трех Go-файлов, Go 1.23.2. До реализации тесты не компилировались (Modifier отсутствовал); после реализации gofmt, go test -count=1 -cover ./..., go vet ./... и go test -race -count=1 ./... завершились успешно.
- Покрытие пакета ability: 100% statements; 3 тестовые функции, 34 проверяемых значения.
- Git blob SHA тестировавшихся файлов: go.mod 76bc68b0ec4776d91be1c08af1d4bae14298b639; modifier.go 423b47d39f1f8adc7e7c2365a5cfaa415c39b260; modifier_test.go aff91dc8084f490dbe384ba60d4c96916ae1e4f7. Сверить с деревом опубликованного коммита.
- Удаленный CI на Go 1.26.x настроен, результат пока не подтвержден. Локальный git clone недоступен из среды выполнения; публикация производится через GitHub API.

## HB-001 — подтверждение
- GitHub Actions: [run 46320114595](https://github.com/Abbygree11/Hero-Builder/actions/runs/46320114595), conclusion success, commit 019002172b6dcf64d1d6f754620a74fc5e401e88. Локальные исходники HB-001 повторно сверены по SHA.

## HB-002
- Go 1.23.2, изолированная копия исходников. Сначала тесты не компилировались из-за отсутствия новых типов и функций (red). Затем gofmt, go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... — успешно.
- 8 тестовых функций в двух пакетах; 100% statement coverage каждого пакета. Все 20 уровней, границы характеристик, неверная политика, некорректные значения каждого поля, JSON round-trip и неполный набор.
- SHA новых протестированных файлов: internal/rules/ability/scores.go c0065070b1e7d9f82192a1fbdef83ef2318db2e7; internal/rules/ability/scores_test.go fc0892aeceb5997b878c1d251cd79813b69aafab; internal/rules/proficiency/bonus.go b9cf409ee908777b7ff487290f84128e9fccbe68; internal/rules/proficiency/bonus_test.go 77e864fbb7f1c47af40b91d915efec47fac09ccd.
- CI HB-002 еще не подтвержден на момент создания коммита. Локальная копия не является git clone; совпадение blobs проверяется перед публикацией.

## HB-002 — подтверждение
- GitHub Actions PR #1: run 46320476532, conclusion success, head 5dc1206dc1e116948e0bc9e98a68e36bc38a74a0. PR влит merge commit 51dc91ad9d03d540833faaa302ea3ba1b480b427.

## HB-003
- Go 1.23.2; изолированный модуль с двумя новыми пакетами, существующий go.mod совпадает по blob SHA 76bc68b0ec4776d91be1c08af1d4bae14298b639. Тесты до реализации не компилировались (отсутствовали Pool и другие типы). После реализации gofmt, go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... выполнены успешно для двух новых пакетов. Шесть тестовых функций; 100% statement coverage обоих новых пакетов. Полный набор прежних тестов локально в этой итерации не запускался (clone недоступен); его должен проверить CI PR.
- SHA протестированных файлов: internal/rules/dice/dice.go e764118a054578fe510c4d0a3bfbab0e92e97ae7; internal/rules/dice/dice_test.go 311e8b4718d2117f2469e79187517a35839f9090; internal/rules/damage/damage.go db41998cf9bc3557bded7f51eb0a7b1996ae1cab; internal/rules/damage/damage_test.go 6926063a3aa365401eb077b41f5d7071a24f9871. Совпадение подтверждено при создании дерева. Удаленный CI на момент коммита не подтвержден.

## HB-003 — подтверждение
- GitHub Actions PR #2: [run 46321425901](https://github.com/Abbygree11/Hero-Builder/actions/runs/46321425901), success; head 4cbd2fcf7eb9f5b26102d6c00f0946faff4b88ab, merge 84e316b7d66c43d71d745157409add153aec1db1.

## HB-004
- Go 1.23.2, локальная объединенная копия HB-001..003 с двумя новыми файлами, без git clone. Red: тестовый пакет не компилировался до появления History. Green: gofmt, go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... прошли для всех пяти пакетов. 20 тестовых функций, 100% statement coverage каждого пакета. Не считать покрытие доказательством полного соответствия правилам.
- SHA новых исходников: internal/rules/health/history.go 094f99726575a382008b669e1b7d8a64b17b6e0a; internal/rules/health/history_test.go 0878dc770d6d1949963d75ca6de91921cc94de92. Все существующие Go-файлы и go.mod также сверены по SHA перед публикацией. CI HB-004 на момент коммита ожидается.

## HB-004 — подтверждение
- GitHub Actions PR #3: [run 46322021837](https://github.com/Abbygree11/Hero-Builder/actions/runs/46322021837), success; head 0ab3009e6a0940c1689f31006b152fb838b0a852, merge 7b330cec169d41c6489deed5a8275bbcbcf42307.

## HB-005
- Go 1.23.2, локальная копия пяти пакетов, без git clone. Red: тесты состояния HP не компилировались до появления State. Green: gofmt (пустой список), go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... успешны во всех пяти пакетах; 100% statement coverage каждого. Добавлено семь тестовых функций. Инварианты урона и лечения проверены на 36 270 комбинациях каждого (90 пар maximum/current × 13 temporary × 31 amount); не считать это исчерпывающим доказательством.
- SHA новых исходников: internal/rules/health/state.go f0ca5312cf637d0f397d130fa032a49c90d256cd; internal/rules/health/state_test.go eafca4960af8673ad74e1e0be53e6c19879ef150. Все 15 файлов (14 .go и go.mod) сверяются при создании дерева. CI ожидается.

## HB-005 — подтверждение
- GitHub Actions PR #4: [run 46322641578](https://github.com/Abbygree11/Hero-Builder/actions/runs/46322641578), success; head 68437bc1bb7b35fedb64daf9f5906b1fbc86f49a, merge b808e504f6b3a40979d78e4791727fd9638e06ac.

## HB-006
- Go 1.23.2, локальная копия исходников HB-005; все 15 исходных blob SHA совпали с деревом main. Red: тесты нового пакета не компилировались до появления типов. Green: gofmt (пустой список), go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... прошли для всех шести пакетов. 33 тестовые функции (6 новых), 100% statement coverage каждого пакета. Проверка 231 пары capacity/remaining × 31 вход = 7161 комбинация на каждую из трех операций Spend/Restore/Resize (21483 суммарно), включая ошибки перерасхода; отдельные граничные тесты int64. Покрытие не доказывает полного отсутствия ошибок.
- SHA новых файлов: internal/rules/resource/resource.go 459cb1d3a2d5bd46bc21ddd5da8d91f8d49ce657; internal/rules/resource/resource_test.go 11889c6714d2c9244903c3e12e73a36d4767c470. Сверка дерева всех 17 файлов перед публикацией. CI ожидается.

## HB-006 — подтверждение
- GitHub Actions PR #5: [run 46323048289](https://github.com/Abbygree11/Hero-Builder/actions/runs/46323048289), success; head f7cf662b14212d3a6d82f158a3c69aebe1b8889e, merge 9a3502a1c5429a52425fbbfabc31cc7cf4739638.

## HB-007
- Go 1.23.2; локальная копия HB-006, все 17 исходных blob SHA сверены с main. Red: новые тесты не компилировались до реализации RecoveryRule/Recoverable. Green: gofmt (пустой список), go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... прошли во всех шести пакетах. 39 тестовых функций (6 новых); resource 97.3% statement coverage, остальные пять пакетов 100%. Проверены отдельные события, четыре режима, ввод граней, лимиты, неизменность входа, отклонение устаревшего/измененного плана, детерминированная диагностика, int64. Покрытие не доказывает отсутствие ошибок.
- SHA новых файлов: internal/rules/resource/recovery.go 5e02a360d1ba70fee4ca221d6c480bd1d4682926; internal/rules/resource/recovery_test.go 2394010e3e35cbe7a3487f27e3605f36b6061933. Дерево всех 19 файлов (18 .go и go.mod) сверяется при публикации. CI ожидается.

## HB-007 — подтверждение
- GitHub Actions PR #6: [run 46323792607](https://github.com/Abbygree11/Hero-Builder/actions/runs/46323792607), success; head 4be237a5769d4503c64274685b78f925f2f9b4b0, merge 07fcb1ca35c32f16d5c9363c16e4772f5f90dcc6.

## HB-007A
- Go 1.23.2, локальная копия HB-007 в /tmp/hb007a, git clone недоступен (DNS). Red: тесты rest не компилировались до реализации типов. Green: gofmt -l . (пустой вывод), go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... выполнены успешно для всех семи пакетов. Шесть новых тестовых функций; всего 45. rest и resource: 97.3% statement coverage, остальные пять пакетов: 100%. Покрытие не доказывает отсутствие ошибок.
- Тесты мультикласса, короткого/долгого отдыха, расхода и восстановления костей, ошибок, снимков, ограничения лечения и входных бросков ресурсов. Проверяемые SHA новых файлов: rest.go ebb9f55bff27cb6ccdf53ff520cb9874125ca1ef, rest_test.go a25e1b9bdf846b1b8f22c61a993de9e8299a3efc. Сверено 21 исходное blob (20 .go и go.mod) с локальными git hash-object. CI ожидается.

## HB-007A — подтверждение
- GitHub Actions PR #7: [run 46324364864](https://github.com/Abbygree11/Hero-Builder/actions/runs/46324364864), success; head be70a2340f9b8bff7ed97d2637950140f8772fbc, merge dbd205a9eb3c35db591e04577b76af1f65ca8a2e.

## HB-008
- Go 1.23.2, локальная копия /tmp/hb008 из /tmp/hb007a. Red: тесты inventory не компилировались до появления типов. Green: gofmt -l . (пустой вывод), go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... прошли во всех восьми пакетах. 4 новых тестовых функции, всего 49. inventory 93.3% statement coverage, resource/rest 97.3%, остальные пять пакетов 100%. Не считать покрытие доказательством корректности.
- SHA новых файлов: item.go 0824ea2c33687ebd68c9f79da60c3af8af7c0cb6; item_test.go fb20dbc1b459f8b3c610c3bab953e2e9d018857c. Все 23 исходных файла (22 .go и go.mod) сверяются по локальным git hash-object перед публикацией. CI ожидается.

## HB-008 — подтверждение
- GitHub Actions PR #8: [run 46325033018](https://github.com/Abbygree11/Hero-Builder/actions/runs/46325033018), success; head db7a98acf8f0d4d44d00d8efa1964ce4ce7c15ce, merge 1df1fb2f58f8089d62c75bd41f0f1a2b9f50bf1d.

## HB-009
- Go 1.23.2, локальная копия /tmp/hb009 из /tmp/hb008; SHA всех 23 исходных файлов до изменения совпали с деревом main. Red: тесты не компилировались до появления Attack и операций. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешно для восьми пакетов. 4 новых тестовых функции, всего 53. inventory 95.6% statement coverage, resource/rest 97.3%, остальные пять 100%. Покрытие не доказывает отсутствие ошибок.
- SHA измененных файлов: item.go 1f52e47ba3f4c534bf4924f63fa0e9df073a4d66; attack.go a193d41e1a6165f9a4843fb75b32e53b170dd155; attack_test.go b3486e329e2ef53ce84ee63f892642fc96aa0f03. Все 25 исходных файлов (24 .go и go.mod) сверены перед публикацией по локальным git hash-object. CI ожидается.

## HB-009 — подтверждение
- GitHub Actions PR #9: [run 46325766745](https://github.com/Abbygree11/Hero-Builder/actions/runs/46325766745), success; head 923867eee08acaf7b857e119d458b9ddbed10e35, merge 757b1b18023f035fa40a82b38aa2a1f6f9963bbd.

## HB-009A
- Go 1.23.2, локальная копия /tmp/hb009a из /tmp/hb009. Red: go test ./internal/inventory не компилировался до новых полей и метода. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешно для всех восьми пакетов. Три новых тестовых функции, всего 56. inventory 96.1%, resource/rest 97.3%, остальные пять 100% statement coverage; не гарантия отсутствия ошибок.
- SHA измененных файлов: attack.go 818725b67347326ca9e41c4d918155cc9dfa842a; attack_text.go e370df60551416b38d69c5babf1b1b7178ee28d5; attack_text_test.go 8805ae24a35746df397103493342608ff4c326f9. Исходная локальная копия сверена с деревом main, измененные файлы сверены по git hash-object. CI ожидается.

## HB-009A — подтверждение
- GitHub Actions PR #10: [run 46326567372](https://github.com/Abbygree11/Hero-Builder/actions/runs/46326567372), success; head b8e199191f71c670e151e8c218a0e91835d32d45, merge cdef6b76408cb1b9bd6686eeccf599263dff9082.

## HB-009B
- Go 1.23.2, локальная копия /tmp/hb009b из /tmp/hb009a; все 27 исходных SHA совпали с main. Red: новые тесты не компилировались до реализации AbilityTerm и Resolve. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешны для восьми пакетов. Четыре новых тестовых функции, всего 60. inventory 96.0%, damage 98.7%, resource/rest 97.3%, остальные четыре 100% statement coverage. Проверены все шесть статов, несколько слагаемых, коэффициенты со знаком, пересчет, типы, JSON, отсутствие мутации, ошибки и границы, наследование/override. Покрытие не доказательство отсутствия ошибок.
- SHA измененных/новых файлов: internal/inventory/attack.go 3710a1e98e77ec9801d1e855d4eb17dd9f15ba66; internal/inventory/attack_expression_test.go a2e6049519305b964b8eb96ce81eed2480b7efb8; internal/inventory/item.go bdf9a86b4317c6fc3ca12feff841a51ffaeb2425; internal/rules/damage/damage.go 5cf9d14ab6036449efaea1c9edc1ea422c727234; internal/rules/damage/expression.go ba12f9c688bc6dafe392148dfcd819d1a58b9479; internal/rules/damage/expression_test.go d725fe9705ae8432a5c7fdfe16f73fda9c467295. Все 30 исходных файлов (29 .go и go.mod) сверены с локальными hash-object перед публикацией. CI ожидается.

## HB-009B — подтверждение
- GitHub Actions PR #11: [run 46327150431](https://github.com/Abbygree11/Hero-Builder/actions/runs/46327150431), success; head 9dceb693f67b2597f95de89a954ecd6894c37d36, merge 1cbb0a271cf76e064c659a2a7e7e5bb29581404d.

## HB-010
- Go 1.23.2, локальная копия /tmp/hb010 из /tmp/hb009b. Red: тесты armor и equipment не компилировались до появления соответствующих типов. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешно для девяти пакетов. Пять новых тестовых функций; всего 65. armor 90.3%, inventory 95.5%, damage 98.7%, resource/rest 97.3%, остальные четыре 100% statement coverage. Покрытие не гарантия корректности.
- SHA: armor.go 914478e7b00111af421ef4c96fd0ca7da2e00098; armor_test.go 0775f3d48fd3df2b3098f30119ea6848b50015e8; equipment.go 3fa57c9619ee457080b135f3838686cf8779dedb; equipment_test.go 9709853c7340bb7a9a4bc8cdcc21dd63aa09e3bf; item.go f1e0ad88a58e1cdbfdab76d437a1b8de2e7a5369. 34 исходных blobs (33 .go и go.mod) сверены перед публикацией. CI ожидается.

## HB-010 — подтверждение
- GitHub Actions PR #12: [run 46327958248](https://github.com/Abbygree11/Hero-Builder/actions/runs/46327958248), success; head 1e319c2489e6d9fa871d2b2f8ded0cfe1d58369b, merge 25b34ce19676ebdb6d453210921cf73eff03bf94.

## HB-010A
- Go 1.23.2, локальная копия /tmp/hb010a из /tmp/hb010. Red: тесты check не компилировались до появления типов. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешны для всех десяти пакетов. Пять новых тестовых функций, всего 70. check 100% statement coverage; покрытие не доказывает отсутствие ошибок. Проверены все 18 навыков, ранги, ручные бонусы, альтернативная характеристика, инструменты, преимущество/помеха, пассивные значения, спасброски, JSON и ошибки.
- SHA check.go 1f1276987beee9d81a3b4e8dab1edf382af9508d, check_test.go f55755f36fbedbeca84b080e7a2eb4e36925be87. Все 36 исходных файлов сверены перед публикацией. Удаленный CI ожидается.

## HB-010A — подтверждение
- GitHub Actions PR #13: [run 46328537168](https://github.com/Abbygree11/Hero-Builder/actions/runs/46328537168), success; head 356a86e1da8fe32eb9a06869440a06c7d9245313, merge 4fd4cf84cca39db5913ac94e42c995bb3bfd5050.

## HB-010B
- Go 1.23.2, локальная копия /tmp/hb010b из /tmp/hb010a. Red: тесты effect не компилировались до появления типов. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешно для 11 пакетов. Пять новых тестовых функций, всего 75. effect 98.4% statement coverage. Проверены повторный расчет, снятие источника, условия, cap, неоднозначность приоритета, независимость порядка, все характеристики, JSON, ошибки, ограничения и передача эффективных статов в расчет навыков, КБ, урона и HP. Покрытие не гарантия корректности.
- SHA ability.go 1213d070323a1be2a6ee04ecaca980a0b94ebe0e, ability_test.go ecc16ad718ece524e21895fa0994f2f255bf7499. Все 38 исходных файлов сверены по локальным git hash-object перед публикацией. Удаленный CI ожидается.

## HB-010B — подтверждение
- GitHub Actions PR #14: [run 46329498350](https://github.com/Abbygree11/Hero-Builder/actions/runs/46329498350), success; head b19b7d7e31f52127df366aed728b5dfa13d49744, merge 435479c5c956b46a1812101ca3b0d5a33c45b515.

## HB-010B1
- Go 1.23.2, локальная копия /tmp/hb010b1 из /tmp/hb010b; 38 исходных хешей до изменения совпали с деревом main. Red: go test ./internal/rules/effect не компилировался до добавления NumericEffect, Target и Source.Bonuses. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... успешны, gofmt -l . пуст. Все 11 пакетов; 80 тестовых функций, 5 новых; effect 100% statement coverage. Проверены масштабирование, снятие источника, порядок, JSON, отрицательные значения, ошибочные цели, дубли ID между видами эффектов и интеграционные примеры HP, навыков, КБ и ресурсов. Покрытие не гарантия корректности.
- SHA ability.go a419d92e0fff976ddd7f9771bcd63c38cd6b08f8; numeric.go 3be52dae1c92ad223c763ba7a7e090134dc09add; numeric_test.go 12e708227905c0a56836aaadc25383657f4f209d. 40 исходных файлов сверяются при публикации. CI ожидается.

## HB-010B1 — подтверждение
- GitHub Actions PR #15: [run 46330102283](https://github.com/Abbygree11/Hero-Builder/actions/runs/46330102283), success; head cad9842abbe46708a57313681aee3b2129c192fb, merge e212b959df92a6616774a39cb52350f7fd5131cb.

## HB-010B2
- Go 1.23.2, локальная копия /tmp/hb010b2 из /tmp/hb010b1; все 40 исходных хешей до изменений сверены с main. Red: тесты operations не компилировались до появления новых типов. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., gofmt -l . (пустой вывод) успешно для 11 пакетов. 84 тестовые функции, четыре новые; effect 98.9% statement coverage. Проверены четыре операции, сохранение значения выше минимума, явный приоритет, независимость порядка успешных расчетов, конфликт установок, составные условия, группы несовместимости, независимость целей, JSON и невалидный ввод. Покрытие не доказательство отсутствия ошибок.
- SHA: ability.go f4885e0401d394a3c3f35b8824327dd8fec34b93; numeric.go 66c716e64f7dbc81f3664fd27cbbfbadb53c2ee0; operations.go ecfc292e7031960e381806914982eb32dcd80e61; operations_test.go 3c57523f55403d00b523d2df89f76a94006cafae. Все 42 исходных файла сверяются при публикации. CI ожидается.

## HB-010B2 — подтверждение
- GitHub Actions PR #16: [run 46330939255](https://github.com/Abbygree11/Hero-Builder/actions/runs/46330939255), success; head cef6b7efa4295c9ccd61dffc2d8c4ba06a4e6500, merge fcc6c8861607b13611c7276bb69f3c0a0b7cb68a.

## HB-010B2A
- Go 1.23.2, локальная копия /tmp/hb010b2a из /tmp/hb010b2. Red: go test ./internal/rules/effect не компилировался до появления DerivedFact/ResolveFacts. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., проверка пустого вывода gofmt -l . успешны для всех 11 пакетов. 87 тестовых функций, три новые; effect 99.2% statement coverage. Проверены зависимые условия, строгая проверка отсутствующих фактов даже в неактивной ветви, самоссылка и цикл, детерминированность, JSON, дубли, границы, отсутствие мутации внешнего снимка, интеграция с обоими видами эффектов. Покрытие не гарантия корректности.
- SHA: facts.go 63d95b7b1ead8dc1ee6c85418a6497d7afbc0599; facts_test.go f0f153e07ca51bd7bab5898d00f63637a4361a27. Все 44 исходных файла сверяются при публикации. CI ожидается.

## HB-010B2A — подтверждение
- GitHub Actions PR #17: [run 46331399279](https://github.com/Abbygree11/Hero-Builder/actions/runs/46331399279), success; head 74bf09daf5807f92fdb51c6557dd203fe409cf1b, merge 4f6c259eab22b8445e1dba846f78f6fb7636bc9c.

## HB-010B3
- Go 1.23.2, локальная копия /tmp/hb010b3 из /tmp/hb010b2a. Red: go test ./internal/character не компилировался до Input/Calculate/Snapshot. Green: gofmt, go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... успешны для всех 12 пакетов; gofmt -l . пуст. 89 тестовых функций, две новые (вторая проверяет девять ошибочных конфигураций); character 88.1% statement coverage. Проверены общий пересчет, повторяемость, независимость исходников, снятие источника, ошибки без частичного результата. Покрытие не гарантия корректности.
- SHA snapshot.go 3219c9a8aa3649b60566082cfda374ac7ba507fb; snapshot_test.go b7abf736d6faaa4f8329ae318b8fc68e28457f64. Все 46 исходных файлов сверяются при публикации. CI ожидается.

## HB-010B3 — подтверждение
- GitHub Actions PR #18: [run 46332251999](https://github.com/Abbygree11/Hero-Builder/actions/runs/46332251999), success; head cb2c6ce0333470c72bf708af532b278dcddf42fe, merge b7d607f43e458f66c31d5c728b8fc429dfd4c7a0.

## HB-010B3A
- Go 1.23.2, локальная копия /tmp/hb010b3a из /tmp/hb010b3. Все 46 исходных SHA до изменения сверены с main. Red: тесты character не компилировались до добавления ResizePolicies/PreviewReconcile/ResizePlan. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... прошли во всех 12 пакетах; gofmt -l . пуст. 92 тестовые функции (3 новых), character 89.9% statement coverage. Проверены обе политики HP/ресурсов, увеличение и уменьшение, временные HP, модификатор ТЕЛ, отдельные кости хитов, повторный расчет, 14 ошибочных конфигураций, изменение входных политик, устаревшие HP и целевой максимум, измененный preview, независимость копий. Покрытие не гарантия корректности.
- SHA reconcile.go 1937080a799111af4fd76ae36bfa5e2800540124; reconcile_test.go ef83ad5239093dee277ed739f94d16c7b7d4e8bf. Все 48 исходных файлов сверяются с протестированным деревом при публикации. Удаленный CI ожидается.

## HB-010B3A — подтверждение
- GitHub Actions PR #19: [run 46333302723](https://github.com/Abbygree11/Hero-Builder/actions/runs/46333302723), success; head 7a91360b1866bcbaa7ab0afb961c8b4fd09b6df1, merge 8a218f58f0f52cb9d7b269f3cd0a9e00acddbc9a.

## Уточнение требований перед HB-010C
- Только документация: уточнение произвольного порога критов и обработки совместимых/конфликтующих источников, HB-010D2. Исходники не менялись; локальные тесты повторно не запускались. CI предыдущего исходного дерева подтвержден; CI документационного PR отдельно ожидается.

## PR #20 — подтверждение
- GitHub Actions [run 46333769232](https://github.com/Abbygree11/Hero-Builder/actions/runs/46333769232), success; head 1d55b66fccae7a6f308c6ff82a7cab6a3403476c, merge 498afc23940cb663cc7169216d9c45f15e7a1335.

## HB-010C
- Go 1.23.2, локальная копия /tmp/hb010c из /tmp/hb010b3a. Red: go test ./internal/rules/roll не компилировался до добавления типов и резолвера. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./... успешно во всех 13 пакетах; gofmt -l . пуст. 97 тестовых функций, 5 новых; roll 94.3% statement coverage. Проверены эквивалентность ручных/цифровых граней, порядок RNG, режимы d20 и равенство, кубиковые штрафы, FromCheck, произвольная формула, JSON, независимость входов и ошибки. RandomFace проверен по диапазону, не статистическим тестом равномерности. Покрытие не доказательство корректности.
- SHA roll.go 25736b7f8ed4cd243572cab4269cb7aba8e8b1e7; roll_test.go 40531d4878ad410a9c008bc6a291ef075b567bd0. 50 исходных файлов сверены при публикации. Удаленный CI ожидается.

## HB-010C — подтверждение
- GitHub Actions PR #21: [run 46334758166](https://github.com/Abbygree11/Hero-Builder/actions/runs/46334758166), success; head 1da8af8ecd8c2ff70b2052c3604405a80d750737, merge 19cf699e24e0fd26a2cd3055e04fc928bdc0df94.

## HB-010D1
- Go 1.23.2, локальная копия /tmp/hb010d1 из /tmp/hb010c. Red: go test ./internal/inventory не компилировался до ActionSpec/PrepareAction. Green: go test ./internal/inventory, go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... успешны во всех 13 пакетах; gofmt -l . пуст. 100 тестовых функций, 3 новые; inventory 94.1% statement coverage. Проверены ручной бросок с преимуществом и кубиковым бонусом, пересчет по ЛОВ, владение, динамический и фиксированный DC, действие без броска, независимость копий, JSON, ошибочные спецификации и контекст. Покрытие не гарантия корректности.
- SHA attack.go 6d41770c0e0f2575dc20f1351a2413ec10f0265a; item.go a8bc6183ff2e0218db061e389446ece4c7fb3275; attack_spec.go e2cf95f64b907b74064a111e2d53c4ea011afdd9; attack_spec_test.go 5c0f58ac8d320c21fdd7c9a4fe5d141f27429271. Все 52 исходных файла сверены при публикации. CI ожидается.

## HB-010D1 — подтверждение
- GitHub Actions PR #22: [run 46336239284](https://github.com/Abbygree11/Hero-Builder/actions/runs/46336239284), success; head 3ee444c14f0715719012cde4b49c2b1a7e0274ff, merge 996e6c4121b27258824449a55347a4e27c161b45.

## HB-010D1A
- Go 1.23.2, локальная копия /tmp/hb010d1a из /tmp/hb010d1. Все 52 исходных SHA до изменения совпали с main. Red: go test ./internal/inventory не компилировался до новых типов. Green: go test ./internal/inventory, go vet ./..., go test -count=1 -cover ./..., go test -race -count=1 ./... успешны во всех 13 пакетах; gofmt -l . пуст. 104 тестовые функции, 4 новые, inventory 94.6% statement coverage. Проверены границы normal/long/outside, отмена преимущества и помехи, явное исключение дальней помехи, шесть одновременных препятствий, отсутствие частичного предпросмотра и расхода входного состояния, обязательность фактов и доступности, дубли пулов/условий/затрат, JSON и независимость копий. Покрытие не гарантия корректности.
- SHA availability.go 6573a7ff96201be03e8c2fd4d2749a363537e976; availability_test.go 47828e1655c8a968117495d4f16b57a9aa1f6c0c; attack_spec.go b1a4d2f97cd7b3827b718585dbf6369da44faab7. Все 54 исходных файла сверяются при публикации. CI ожидается.

## HB-010D1A — подтверждение
- GitHub Actions PR #23: [run 46337634790](https://github.com/Abbygree11/Hero-Builder/actions/runs/46337634790), success; head 90f0ba89113c926a24f7090ceb531d52dec74e00, merge faf5804746dc9de663f219df8f3654249648f756.

## HB-010D2
- Go 1.23.2. Предыдущая локальная копия недоступна в этой сессии, git clone не прошел из-за DNS. Создан минимальный локальный модуль /tmp/hb010d2 с тем же module path и go 1.23.0, только новый самостоятельный пакет critical без импортов проекта. Red: тесты не компилировались до появления типов. Green: go test -count=1 -cover ./..., go vet ./..., go test -race -count=1 ./..., пустой gofmt -l . успешны **только для нового пакета**. Четыре новых тестовых функции, coverage 97.6%. Полную локальную регрессию не запускали; необходим GitHub Actions на полном дереве. Покрытие не гарантия корректности.
- SHA critical.go a0abfe7748797d0eccd5f74f2719c6afaa408532; critical_test.go 32d5a22e2f96a05f9150250cf72e2744bb7fef07. Оба новых blob совпадают с локально проверенными; остальные исходники сверены на неизменность относительно main. CI ожидается.

## HB-010D2 — подтверждение
- GitHub Actions PR #24: [run 46422097205](https://github.com/Abbygree11/Hero-Builder/actions/runs/46422097205), success; head 0dad4c1286a745eda3f3a824a0a093b555991c94, merge c8cce9ceab5bd4db39de5953ef39e8bb1fdabe93.

## HB-010D
- Go 1.23.2. Прямой git clone не прошел: DNS github.com недоступен. Полной локальной копии нет. Четыре новых файла созданы и отформатированы локально gofmt; их blob SHA совпадают с опубликованными. Локальные go test/vet/race не запускались: нет полного дерева зависимостей. CI должен выполнить gofmt, vet, тесты с race/coverage на полном дереве. Добавлены четыре тестовые функции: обычная/критическая арифметика, ручные и цифровые грани, независимость формулы и запроса, ошибки, исход по выбранной грани, конфликт порога, исключение отдельного эффекта и недоступность без RNG. Результаты CI пока не подтверждены.
- SHA: rolling.go 8999869c03ca62b5d8a9367e3beaec65642a4cac; rolling_test.go 53689e56d47bc8c6c3c729b4c7a565a5e1b30651; action_outcome.go ee5b54bca532d720fb4240f3e439875b748e93df; action_outcome_test.go 8fd7a13c002aec11a8ac78cc0d05dd6b6f1b026f. 56 предыдущих исходных blob неизменны. Всего 60 исходных файлов.

## HB-010D — подтверждение
- GitHub Actions PR #25: [run 46424312531](https://github.com/Abbygree11/Hero-Builder/actions/runs/46424312531), success; head f3e94776628de10f26dea23b2f5e87eac38f489e, merge 20dc47c4403ac5f3f45980a401520e98731312ac.

## HB-011
- Только архитектурная документация: ADR-001/002, план HB-012 и Structurizr DSL. Проверены ссылки и отсутствие изменений исходных Go-файлов сравнением деревьев. Локальные go test/vet/race не запускались; полный CI предыдущего дерева подтвержден. DSL не запускался через Structurizr CLI, браузерный WASM/IndexedDB spike и тесты БД еще предстоят. CI документационного PR ожидается.

## HB-011 — подтверждение
- GitHub Actions PR #26: [run 46426059979](https://github.com/Abbygree11/Hero-Builder/actions/runs/46426059979), success; head 4070b991ee95cf71a51b980cd3831f6f569224a8, merge 00f77d3476174b060f39eb94d439e1f160dee6f5.

## HB-012A
- Полной локальной копии нет; локальные gofmt/test/vet/race не запускались. Добавлены три тестовые функции для round-trip, ошибок согласованности и строгого JSON. Сравнение дерева с main подтверждает неизменность прежних 60 исходных файлов и добавление двух. Полный CI ожидается; не считать тесты пройденными до результата.

## HB-012A — подтверждение
- GitHub Actions PR #27: [run 46427344914](https://github.com/Abbygree11/Hero-Builder/actions/runs/46427344914), success; head fe3d7668f369f144acd8cba3e31e49d85cc2dd2f, merge 7d95949745e33dfe15eef51777ee59462e96ad38.

## Уточнение OPT-02/03
- Только документация, исходные файлы неизменны по сравнению с main. Симулятор не реализован, локальные тесты не запускались. CI документационного PR ожидается.

## OPT-02/03 — подтверждение
- PR #28: [run 46429765638](https://github.com/Abbygree11/Hero-Builder/actions/runs/46429765638), success; head a7677ecb003a66c5ce091c551393ebb9a9fdf10d, merge 4dacd72dfe2f45f6e7fa346f877d67d92b7f09f4.

## HB-012A1
- Прямое клонирование снова не удалось (DNS github.com); полной локальной копии нет. Локальные gofmt/go test/vet/race не запускались. Добавлены три тестовые функции для round-trip, вложенных точных int64, границ, ошибок и независимых копий. Сравнение деревьев подтверждает неизменность прежних 62 исходных файлов и добавление трех. CI ожидается.

## HB-012A1 — подтверждение
- PR #29: [run 46430890400](https://github.com/Abbygree11/Hero-Builder/actions/runs/46430890400), success; head b2cc53f39a0335e2b1f09134bc47a0ec30c7aaef, merge 4f4e9bd2831cb04a3f0e7adc68a19beb83eea43d.

## HB-012B / SYS-03
- Полное локальное клонирование недоступно (DNS github.com); локальные gofmt/go test/vet/race не запускались. Добавлены три исходных файла с четырьмя тестовыми функциями; CI должен выполнить полную проверку. Предыдущие 65 исходных файлов сверены по дереву. ADR-003 и обновленный C4 DSL: Google-вход запланирован, внешняя интеграция, OAuth-конфигурация и DSL CLI не проверялись. Не считать CI зеленым до получения результата.

HB-012B завершен, PR #30 влит; HB-012C: PostgreSQL Store, миграция и интеграционные тесты опубликованы, CI ожидается.

## HB-012B — подтверждение
- PR #30: [run 46432333530](https://github.com/Abbygree11/Hero-Builder/actions/runs/46432333530), success; head ca634c686085bc7f45579b3e53209a5744a26918, merge e5c61fd180d45a083120fc38a1a3bee7ae594dbc.

## HB-012C
- Локально проверена доступность среды: Go 1.23.2, proxy.golang.org не разрешается DNS, psql отсутствует; полная локальная копия недоступна. Локальные gofmt/go test/vet/race и SQL не запускались. Добавлены PostgreSQL adapter, migration и три интеграционные тестовые функции; общие тесты повторно используются на двух Store. CI расширен PostgreSQL 18 service и проверкой зависимостей; результат ожидается. go.sum взяты из двух опубликованных go.sum и должны быть проверены Go toolchain; не заявлять прохождение тестов до результата CI.

## HB-012C — подтверждение
- PR #31: [run 46433344653](https://github.com/Abbygree11/Hero-Builder/actions/runs/46433344653), success; head 89fb8ff8d059530bd9e5c5178e0f1461ed43ef84, merge 944e6acce86e66de5e207e43ccbd64fe1310b3db.

## HB-012C1A
- Go 1.23.2 в локальной среде; git clone снова не выполнен из-за DNS github.com. psql отсутствует. Локальные gofmt/go test/vet/race не запускались; полный CI ожидается. Три новых Go-файла, четыре тестовые функции, в том числе три PostgreSQL интеграционных. Fake provider проверяет передачу nonce и PKCE challenge, не подменяет реальную криптографическую верификацию. Реальный Google, браузерные cookies и HTTP маршруты не реализованы. Предыдущие исходные файлы сверены по дереву.

## HB-012C1A — подтверждение
- PR #32: [run 46434475181](https://github.com/Abbygree11/Hero-Builder/actions/runs/46434475181), success; head 45169c65fc26e179f118e3911373049a33d4bd77, merge 8894f72722c0c7616558ae4aa7d514ef7b9ee6ae.

## HB-012C1B
- Локальная среда Go 1.23.2, git ls-remote не работает из-за DNS github.com. Полное локальное форматирование/компиляция/vet/race не запускались. Добавлены четыре Go-файла, три тестовые функции; go.mod поднят до 1.25.0 по upstream, go.sum обновлен по upstream go.sum и опубликованным зависимостям. CI проверяет загрузку/verify и полную регрессию. Герметичный OIDC test с подписанными токенами, HTTP test с PostgreSQL и fake provider, origin test. Живой Google и браузер не тестировались; credentials отсутствуют. Все прежние Go-файлы и SQL миграции сверены по дереву.

## HB-012C1B — подтверждение
- PR #33: [run 46436218146](https://github.com/Abbygree11/Hero-Builder/actions/runs/46436218146), success; проверка зависимостей, форматирование, vet, tests/race. Merge 06c2bea1b6407ff0f33940fac9ef94fed5e9b1ca. PR #34 также CI success, закрыт без слияния как дублирующий.

## HB-012D1
- Добавлены unit-тесты строгого JSON и int64, интеграционный HTTP тест PostgreSQL с двумя аккаунтами. Локальные gofmt/test/vet/race не выполнены, CI ожидается. Живой сервер и Google не проверены.

## HB-012D1 — подтверждение
- PR #35: [run 46438707457](https://github.com/Abbygree11/Hero-Builder/actions/runs/46438707457), success; зависимости, formatting, vet, tests/race. Merge 24304b67868bd052b5be1f6b93b5ce269000f1e4.

## HB-012D2
- Добавлены config unit tests и server assembly integration test (PostgreSQL, fake OIDC, health/readiness, auth, Host guard). Локальные gofmt/test/vet/race не запускались; полный CI ожидается. Реальный process startup, сигналы, Google и браузер не проверены.

## HB-012D2 — подтверждение
- PR #36: [run 46439719125](https://github.com/Abbygree11/Hero-Builder/actions/runs/46439719125), success; merge 66070e13028a3e93af5fe3f3db2c7cd8a5ec7417. PR #37 (регламент дизайна): run 46441041031 success; merge c65c2b8409d37b36175f92f2fc2f888b0a8eb8ee. Живой Google не проверен.

## HB-013A — уточнение требований
- Только документация требований UI-01/02, предыдущие макеты не приняты; нет изменений исполняемого кода. Новые прототипы в чате не являются проверенным frontend; приемка пользователем ожидается.

## HB-013A — уточнения
- PR #38: Go CI success (run 46445102259), merge 0a1cbcdb7c4a4b0e1001af2f5d89ed16a031d8fa. Проверены docs/rules/effect.md, docs/modules/character-snapshot.md, internal/character/snapshot.go: sources вида species предусмотрены, автоматическая выдача из каталога отсутствует. Уточнения ORIGIN-01/UI-01/UI-02 только документация; макеты не являются production UI, браузерный аудит не выполнен.

## HB-013A — уточнение главного листа и редакций
- PR #39: [run 46447053500](https://github.com/Abbygree11/Hero-Builder/actions/runs/46447053500), success; merge 5168cc28a30bb7e1ec9e402f0679310539c13e8b. Правила 2014/2024 сверены с публичными Basic Rules D&D Beyond, ссылки в docs/modules/main-sheet-actions-spells.md. Long Story Short доступен в текстовом виде; визуальный UI не проверен. Новые требования и ADR-004 только документация; нет реализации/браузерного аудита/тестов новых механик.

## HB-013A — приемка макета и медиа
- PR #40: run 46449661766 success, merge e7d735a081e593343f2c10dc71851fb3ceaca2d9. Пользователь явно принял A «Классика» v4 для ПК и телефона, попросил отдельные второстепенные вкладки и пользовательские изображения. Зафиксированы UI-03/MEDIA-01; новых исполняемых изменений нет, CI этого PR ожидается, браузерный аудит и медиа не реализованы.

## HB-013R1
- PR #41: run 46451322054 success, merge d8945697131d277abcb96c4794b307d46c50db24.
- Добавлены unit tests registry, JSON identity, unknown/planned, legacy mapping и Document.LegacyRuleset. Локальные gofmt/test/vet/race всего модуля не выполнены; CI ожидается. Форматы и механики не менялись.

## HB-013R2 — альфа
- PR #42: Go CI success (run 46452565325), merge e38b1fdc1c892a118b4e48ec6a3ca6d22f864ac0. PR #43: run 46453588530 success, не влит, заменен по уточнению пользователя.
- Обновлены существующие тесты document/wire/service/HTTP/Postgres, добавлены отклонение отсутствующего, planned, неизвестного/дублированного профиля и старой baseline. Полные локальные проверки не выполнены, новый CI ожидается. Реальная БД не сбрасывалась. Механики 2014/2024 отсутствуют.

- PR #44 run 46455064074: dependencies success, Formatting failure (internal/application/service_test.go); vet/tests/race skipped. Исправлен отступ Config в testDocument; проверка фрагмента gofmt локально выявила точную разницу. Полный CI повторно ожидается. RULESET-02/CAMP-01 — только требования и ADR-005, без новых исполняемых механизмов кампаний.

## HB-013R3A
- PR #44 повторный Go CI run 46457519202 success, merge d4495307752616b74c56e6b2217bab53e1a1c321.
- Сверены публичные правила отдыха 2014/2024 (ссылки в docs/rules/rest.md). Тесты: различие профилей, общий бюджет мультикласса, округление, минимум, отсутствие потраченных, переполнение, неправильные распределения, неизменность входа, смена политики и конфликт override. Полные локальные проверки не выполнены, CI ожидается. Нет серверного применения и полной реализации редакций.

## HB-013R3B
- PR #45: Go CI success run 46458636202, merge a130e03c318cf0263fbbe53a8c3d56988dfb22ec.
- Сверены публичные правила 2014/2024 и errata 2014 (ссылки в docs/rules/rest.md). Добавлены тесты различий минимума лечения, стартовых HP, расхода кости при нулевом лечении, независимых overrides, конфликтов, изменения политики и целостности base-полей. Полный локальный CI не выполнен; CI ожидается. Остальные различия отдыха — аудит, не реализация. API/БД не изменены.

## HB-013R3C1
- PR #46: Go CI success run 46460041517, merge 83322c7bc7ec9c1f2452100f20c6b48c179de68a.
- Истощение: сверены публичные правила 2014/2024 (ссылки в docs/rules/exhaustion.md); тесты всех уровней, граничной скорости, восстановления, неизвестных профилей, конфликтов override. Локальный полный CI не выполнен, CI ожидается. Нет интеграции Calculate/Document/HTTP/rest transaction.

- PR #47 run 46460794484: dependencies success, Formatting failure (internal/rules/exhaustion/exhaustion.go); vet/tests/race skipped. Выравнивание методов доступа исправлено по локальному gofmt фрагмента, полный повторный CI ожидается.

## HB-013R3C2
- PR #47 повторный Go CI run 46462565212 success, merge 64b41ea35ab1947f393b12622abb996de908280f.
- Добавлены тесты независимых экземпляров, OR-завершения, точной границы времени, области события хода, отдельных счетчиков, отдыха, общего/раздельного ID концентрации, ручного завершения, некорректного ввода, порядка, переполнения последовательности и отсутствия alias. Локальный CI не выполнен, GitHub CI ожидается. Документ, API и вычислительный агрегат не изменены.

## HB-013R3C3
- PR #48: Go CI success run 46464844534, merge 9a6a90e1c81a6ec8522cb11fc33be56737114475.
- Добавлены тесты перерасчета DEX/КБ/спасброска/урона/максимума HP и ресурсов, независимых вкладов одного источника, существующих условий, отсутствия alias, ошибок привязки, полной проверки фактов до фильтрации и отсутствия частичного результата при ошибке после события. Локальный полный CI не выполнен, GitHub CI ожидается. Текущие HP/ресурсы, Document, API не изменены.

- PR #49 run 46465636461: dependencies success, Formatting failure (internal/character/lifecycle_test.go); vet/tests/race skipped. Локальным gofmt выявлено выравнивание многострочного return в lifecycleFixture; разделено на два объявления и return. Повторный полный CI ожидается.

## HB-013R3C4
- PR #49 повторный Go CI run 46466061772 success, merge c32ab73c49126bc34ea4647b6dfa157510159f4e.
- Добавлены тесты обеих пар политик при снижении максимумов, сохранения остатков при увеличении, неизменных максимумов, лишних/отсутствующих политик, исходной несогласованности HP/CON/пулов, replay, независимости копий, отсутствия частичного результата. Общий helper сохраняет прежнюю семантику resize. Локальный полный CI не выполнен, GitHub CI ожидается. Не реализована транзакция отдыха/БД или изменение форматов.

## HB-013R3C5
- PR #50: Go CI success run 46468366207, merge a759ad28f834eeb56ab8bc6942ecea3792bab3ba.
- Обновлены тесты версий storage/wire/API/baseline. Добавлены тесты сохранения активного и завершенного эффекта, int64 выше 2^53, строгих полей, неверных ссылок, несогласованного session, независимых копий, пустого lifecycle, сохранения lifecycle при обычной команде и загрузке в memory/PostgreSQL. Полный локальный CI не выполнен, GitHub CI ожидается. БД не сбрасывалась; новых серверных команд нет.

## HB-013R3C6A
- PR #51: Go CI success run 46469534574, merge 8acbd25459c95d808d5f0023889af9c8372f71b1.
- Добавлены общие тесты memory/PostgreSQL для атомарного завершения эффекта с HP и ресурсами, сохранения независимого вклада, отклонения чужого владельца, профиля, ревизии, разрыва последовательности, отсутствующих политик, неизменности состояния при отказе, повторной выдачи оригинальной квитанции после дальнейшей команды, повторного ID с другим событием/политикой/типом операции, replay последовательности и конкурентной записи. Полный локальный CI не выполнен, GitHub CI ожидается. HTTP и автоматический выбор правил не реализованы.

## HB-013R3C6B
- PR #52: Go CI success run 46472126471, merge d6fd44ca272fa61d939cd3050013f67b9acd64e2.
- Добавлены тесты strict DTO, точных decimal strings, запрета неподдерживаемых событий и клиентских политик, отказа при resize без доверенной политики, неизменности документа при ошибке, повторного использования ID после отказа, раздельных hash domains, запрета ручного завершения постоянного экземпляра и сохранения независимых вкладов. Расширен PostgreSQL HTTP test: auth/CSRF/owner/body limit/replay/conflict. Полный локальный CI не выполнен, GitHub CI ожидается. Нет автоматического разрешения произвольных политик.

## HB-013R3C — пакет C7/C8
- PR #53: Go CI success run 46472971333, merge 10d94724e3c6da181cd2018b6d29d936e0523ca3.
- Тесты активации/истечения, повторного ID экземпляра и вклада, конфликтов явных групп, совпадения источника, resize, неизменности входа, короткого/долгого отдыха, отказа при неоднозначном порядке, replay и ownership в memory/PostgreSQL, отката при отказе записи квитанции. Локальный полный CI не выполнен, GitHub CI ожидается. Отдельный gofmt фрагментов проверен. Не считать полную интеграцию состояний и редакций выполненной.

## HB-013R3C — интеграционный расчет состояний
- PR #54: Go CI success run 46474946294, merge e912e6055626968e22283e9b73290df1f46d4b54.
- Сверены публичные правила 2014/2024 о состояниях при 0 HP (ссылки в condition-integration.md). Добавлены тесты влияния истощения на снимок, отмены advantage/disadvantage, пассивных показателей, истечения вкладов, игровых переходов life-state, совместного завершенного отдыха и истощения, отказа при неоднозначном порядке/терминальном состоянии, неизменности входа. Полный локальный CI не выполнен, GitHub CI ожидается. Не изменены schema/wire/API, planned профили не включены. Переходы life-state не подключены к текущим командам HP/урона/бросков.

## HB-013R3C — интеграция состояния и завершенного отдыха
- PR #55: Go CI success run 46475937011, merge 267cb696a36fa0e7817a0dc0018e27313b0dae2d.
- Обновлены тесты alpha contract 4. Добавлены round-trip и строгая проверка life metadata/HP, запрет ненулевого истощения в development, ручные переходы HP, сохранение счетчиков, терминальное состояние, strict DTO life/rest, точность int64, ownership/CSRF/replay, memory/PostgreSQL persistence. Существующие тесты recovery/lifecycle/rollback остаются. Полный локальный CI не выполнен, GitHub CI ожидается. Не изменена доступность редакций.

## HB-013R3D — выбор происхождения
- PR #56: Go CI success run 46477205572, merge 94ec2f63c44d28273de6d80e2a93ecf8684f6eb9.
- Сверены публичные правила 2014/2024 о происхождении и ASI (см. origin.md). Добавлены тесты exact profile/version, зависимых вариантов, обязательных выборов, ASI обеих редакций, порога уровня, provenance, неверных каталогов/выборов, независимости результатов, пересчета HP и навыков, сохранения независимых вкладов, запрета двойной проекции и неизвестных фактов. Тестовые определения синтетические; официальный каталог не добавлен. Полный локальный CI не выполнен, GitHub CI ожидается.

PR #57, CI run 46478896952: зависимости прошли, gofmt отклонил internal/character/origin_test.go и internal/rules/origin/origin.go; vet/test/race не запускались. Исправлено выравнивание полей Selection/Result и литерала тестовой fixture. Повторный CI ожидается.

PR #57, CI run 46481162069: повторная проверка зависимостей success, gofmt еще отклонил internal/rules/origin/origin.go (выравнивание констант GrantKind). Локальным gofmt проверен и исправлен блок констант. Vet/test/race не запускались. Новый CI ожидается. Дополнительно проверены официальные SRD 5.1 (стр. 3–4, 61) и 5.2.1 (стр. 83–84) и страницы лицензии/правил D&D Beyond. Каталожные данные в этом исправлении не добавлены.

## HB-013R3D — стартовый SRD и черновик
- PR #57: Go CI success run 46481508206, merge d5684a685a4b95fd4cf84384f600089c46596f47.
- В текущей итерации проверены официальная страница SRD, лицензия и страницы PDF 5.1 (3, 4, 61), 5.2.1 (83, 84), включая изображения страниц; ссылки и атрибуция в docs/licenses/srd-origin.md.
- Добавлены тесты round-trip черновика обеих редакций, точных версий, неизменности доверенного каталога, скорости/чувств, максимума HP/ASI/skill grants, замены предыстории, повторного пересчета, ограничения score 20, строгих полей, повторных/неверных выборов и неподдерживаемого профиля. Проверка gofmt отдельных фрагментов выполнена, полный локальный CI не выполнен. GitHub CI ожидается. Нет изменений gameplay Document/БД/API.

PR #58: CI run 46482840291, зависимости success, Formatting failure (internal/character/origin_draft_test.go), vet/test/race skipped. Локальный gofmt 1.23.2 на точном литерале Selection показал выравнивание Profile; исправлено. Новый полный CI ожидается.

## HB-013R3E — расчетное ядро магии
- PR #58: повторный Go CI run 46488206143 success, merge a1b53c5ea62fd301b130a3fa60f3dbe95767cd45.
- Сверены публичные таблицы и правила D&D Beyond 2014/2024 (см. magic-core.md), включая отдельную прогрессию Pact Magic, индивидуальное знание/подготовку, взаимный расход, дробные уровни и ограничения хода. Неоднозначные случаи округления выделены в явную политику, а не утверждены официальной трактовкой.
- Добавлены тесты обеих редакций, single/multiclass, half/third/pact progression, ambiguous rounding, недопустимых уровней, взаимного расхода, восстановления через ресурсный модуль, source class ability, запрета доступа к более высокому заклинанию, cantrip scaling, подмены пула, ограничений хода и независимости результатов. Локальный gofmt 1.23.2 проверен на отдельных выражениях/литералах, полный локальный CI не выполнен. GitHub CI ожидается. Не изменены schema/wire/API и доступность профилей.

PR #59: Go CI run 46489453661 остановился на gofmt internal/rules/magic/slots.go, зависимости success, vet/tests/race skipped. Локальный gofmt 1.23.2 на точных выражениях показал формат (c.Level + 1) / 2 для +=; исправлено. Повторный CI ожидается.

PR #59: run 46490270023 снова остановился на форматировании. Проверен весь slots.go локальным gofmt 1.23.2, diff содержит только пробелы в двух выражениях += c.Level / 2 и / 3; исправлены оба. Новый CI ожидается, семантика не менялась.

## HB-013R3E — starter spell catalog
- PR #59: Go CI success run 46490584785, merge 2121911aba67f0a50b4744aca7c28c7841f0f3e7.
- Проверены официальные SRD 5.1/5.2.1 и публичные Basic Rules, включая страницы Cure Wounds/Fire Bolt, лицензирование CC BY 4.0. Добавлены тесты различий Cure Wounds, группировки классов/источников, source ability/DC, upcast, cantrip scaling, Shield preview, расход pact и turn restrictions, неизменности каталога, invalid/missing/duplicate grants, исчерпанных ячеек. Полный локальный CI не выполнен, GitHub CI ожидается. Не изменены Document/wire/API.

## HB-013R3F — экономика действий
- PR #60: Go CI success run 46491502343, merge dc9929d0b588119f86be9347084689bafede16d7.
- Проверены публичные правила 2014/2024 о действиях и реакциях (см. action-economy.md). Добавлены тесты отдельной цены Attack action/attack parts, бюджета движения/bonus, смены собственного и чужого хода, подтверждения реакции, отказа при нехватке ресурса без частичного перехода, запрета общего расхода spell slots, независимости данных, ограничения 2024 при касте и untracked режима. Полные локальные проверки не выполнены, CI ожидается. Нет серверного ledger и активации профилей.

## HB-013R3F — единый ActionView
- PR #61: Go CI success run 46493094635, merge 189e75e6e2c0a8756ae7965b726c9b90e87ab3fa.
- Добавлены тесты parity PreviewUse/Apply и PreviewSpells/Cast для обеих редакций, недоступных/исчерпанных вариантов, нескольких источников, отсутствующей реакции/условия, расхода бюджета, единого списка с item ActionSpec и trusted grants, согласованности class history/ресурсов, сохранения legacy без цены, независимости результатов. Полный локальный CI не выполнен, GitHub CI ожидается. Не изменены Document/wire/API и доступность профилей.

PR #62: CI run 46495009224 остановился на gofmt action_view.go и action_view_test.go; зависимости success, vet/test/race skipped. Локальным gofmt проверены точные фрагменты литералов, исправлены выравнивание Key и отступы fixture. Повторный CI ожидается.

PR #62: повторный CI run 46495294259 остановился на форматировании action_view_test.go. Локальный gofmt 1.23.2 на точном блоке TestActionViewInvalidContext показал необходимость многострочного function literal; исправлено. Тесты не запускались, повторный CI ожидается.

## HB-013R3G — прогрессия
- PR #62: после исправлений форматирования Go CI run 46496745467 success, merge 899dacf4780a9dcda615f4f1c7e217dd45859845.
- Сверены публичные официальные правила о multiclass prerequisites, wizard subclass timing 2014/2024, ASI и Extra Attack, Tough 2024 и ретроактивном CON. Источники в progression-core.md. Реализован ограниченный набор механических фактов, без описательной прозы.
- Тесты: различия редакций, обязательные/преждевременные выборы, cap 20, ordered prerequisites, explicit multiclass restriction, варианты следующего уровня, неверные HP modes/rolls, масштабирование Tough, immutable actual/future, HP/slots/Extra Attack, объединение origin и progression, повторный расчет и замена выбора. Полный локальный CI не выполнен, GitHub CI ожидается. Нет изменений Document/wire/API и доступности профилей.

## HB-013R3G — starter session
- PR #63: Go CI run 46498213894 success, merge 4c204f860c6fd1ab94a796b67c643fea5664a123.
- Сверены публичные таблицы Fighter 2014/2024, восстановление Second Wind и спасброски первого класса. Добавлены тесты инициализации hit dice/slots/class pool, сохранения независимых потраченных ресурсов, расхода bonus, подтвержденного лечения с cap, short rest, отказа при подмене метаданных/неверной грани/недоступности, различия порядка классов. Полный локальный CI не выполнен, GitHub CI ожидается. Нет изменения schema/wire/API или доступности профилей.

## 2026-12-01 — перенос контекста и продолжение HB-013R3G
- Проверены точные heads PR #64/#65 и Go CI: 46499266139 / 46504888179 success. Оба PR влиты; merge SHA записаны в current-state. До работы main была чистой, новых чужих изменений не обнаружено.
- AdvanceStarterSession: регрессии обеих редакций, ASI/CON, сохранение потраченного Second Wind/ячеек/костей хитов, нового класса и новых пулов, канонического порядка, повторного уровня, независимости истории, границ новых остатков, неверных политик/метаданных/шага, нулевого HP и счетчиков death saves. `go test -count=1 ./internal/character` — success.
- Go 1.26.2 windows/amd64 найден в установленном toolchain вне PATH. После загрузки зависимостей `go test -count=1 ./...` и `go vet ./...` — success. Первичный запуск в песочнице блокировался на записи module cache, затем на локальном OIDC discovery; повтор вне сетевых ограничений прошел. Реальный Google login не проверялся.
- `go test -race -count=1 ./...` локально не выполнен: Go сообщает, что требуется CGo; gcc/clang в PATH отсутствуют. HB_TEST_POSTGRES_DSN не задан, интеграционные PostgreSQL тесты локально пропущены; race и PostgreSQL проверяет штатный CI.
- Новые Go-файлы полностью обработаны gofmt. В старых файлах `gofmt -l .` показывает CRLF из core.autocrlf=true; содержательные изменения форматирования отдельно проверяются с нормализацией LF, без массового изменения старых файлов.
- Дизайн: прочитаны README и HTML A «Классика» v4. Browser tool запретил file://; фактический просмотр и desktop/mobile аудит не выполнены, ограничение не обходилось. Макет не изменен.
- CI нового пакета ожидается. Полные классовые выборы, подготовка заклинаний, gameplay persistence, API и UI этим пакетом не реализованы.
- Проверка gofmt всех 151 Go-файлов через stdin с нормализацией CRLF→LF: различий нет. git diff --check: success.

PR #66: Go CI [46518486621](https://github.com/Abbygree11/Hero-Builder/actions/runs/46518486621) success для f00cf545ae94881033dcae2883191f368bbed273, включая formatting, vet, race и PostgreSQL. Код пакета проверен; PR открыт. Эта запись меняет только документацию; статус последнего head перед слиянием проверить в GitHub.

## 2026-12-01 — классовые выборы
- PR #66: head 5c2204618ec9e62cd4095de1477c809b72e18f46, Go CI 46518870804 success, merge 30a5436f34b730cf246748ea05deff17475cf7e1.
- Источники SRD/официальные правила 2014/2024 сверены для списков навыков, квот заговоров/книги и подготовки; ссылки в starter-choices.md. Никакой описательной прозы не импортировано.
- Регрессии: навыки и отличия редакций, дубликаты и неполные выборы; таблица подготовки уровней 1–20 обеих редакций, классовый/общий уровень, unknown/wrong class/version, уровни приобретения, невыученная подготовка, стабильные grants; общий preview навыков/магии и отсутствие накопления. Первичная компиляция теста выявила опечатку DnD5E (исправлено на DnD5e). Полные go test -count=1 ./... и go vet ./... прошли на Go 1.26.2. Локальный CGo/DSN отсутствуют, race/PostgreSQL проверит CI. Новый CI ожидается.


## 2026-12-01 — единый черновик конструктора
- PR #67: подтвержден Go CI [46522453002](https://github.com/Abbygree11/Hero-Builder/actions/runs/46522453002) success для head 911a963e0350fbbf414419cc13a053ab4124f5ee, влит. Проверены шаги formatting, vet, tests/race; PostgreSQL service штатного CI.
- Добавлены регрессии BuilderDraft: обе редакции, round-trip, расчет всех навыков/спасбросков, повторяемость, неполные выборы, подмена полей/версий/редакции, неизвестные заклинания, превышение объема и некорректный JSON.
- Локальная среда текущего чата имеет Go 1.23.2, сетевой доступ к GitHub из shell отсутствует. Репозиторий доступен через GitHub connector, полная локальная сборка/test/vet/gofmt не выполнены. Новый пакет не сливать до подтверждения CI точного head.


## 2026-12-01 — сохранение starter-билда
- PR #68: head 54f7dc299b861608eb8c06b0a319fd3933251840; [Go CI 46527008375](https://github.com/Abbygree11/Hero-Builder/actions/runs/46527008375) success, formatting/vet/tests/race, PostgreSQL service; merge 1f2b26e51cfa002dde4a188a8ea1316e3079197e.
- Добавлены регрессии SavedStarterBuild: обе редакции, spent resources и Hit Dice, временные HP с точным int64, исчерпанные spell slots, независимость входов, точный набор ID, несовместимые метаданные/максимумы, invalid life/exhaustion, строгий JSON и нулевые HP/счетчики после level-up.
- Локальная среда текущего чата Go 1.23.2; полная локальная сборка/test/vet не выполнялись, штатный CI нового head обязателен. Не считать тесты успешными до результата.


## 2026-12-01 — переходы над сохраненным билдом
- PR #69: head c146a0845fd145a4582f76cc8079d09fb377207c, [Go CI 46528038210](https://github.com/Abbygree11/Hero-Builder/actions/runs/46528038210) success, formatting/vet/tests/race, PostgreSQL service; merge 338907ba4d0d6e775ffdf6a2a59ecff2a617c33f.
- Регрессии: saved transition в обеих редакциях, расход action/reaction/bonus и слотов, запрет невыбранного spell, независимость, round-trip, новые book entries с фактическим уровнем и сохранение прежних выборов, ошибки acquisitions, short/long rest и allocation 2014, terminal refusal. Локальная полная сборка/test/vet не выполнялись, текущий Go 1.23.2. Новый CI ожидается.

## 2026-12-01 — стартовый каталог v2
- PR #70: head a90eba84f1676a3152ab3e1d156d5766fce1c4bb, [Go CI 46528832609](https://github.com/Abbygree11/Hero-Builder/actions/runs/46528832609) success; merge 4440ffd343cd8e28983394b5e452180b3fe6c9c5.
- Списки wizard сверены с SRD 5.1 (spell lists) и SRD 5.2.1 (wizard spell list), лицензии CC BY 4.0; тесты обеих редакций, квот уровней 1–2, неизменности v1, ручного эффекта и версии в переходе. Полные локальные test/vet не выполнялись (Go 1.23.2); CI нового head ожидается.

## 2026-12-01 — подготовка wizard после отдыха
- PR #71: head 742790d1f858191dedb410f24913feea3ceb0537, [Go CI 46529835803](https://github.com/Abbygree11/Hero-Builder/actions/runs/46529835803) success; merge 94ae597df5c1441f06efbeb2ecf865c15c9d5a34. Formatting/vet/tests/race, PostgreSQL service.
- Проверены официальные Basic Rules 2014/2024 (Wizard preparation). Добавлены тесты обеих редакций, квот, времени, неизменности книги, short rest refusal, ошибок без восстановления, реального spell access после замены, round-trip. Локальные test/vet нового пакета не выполнены, CI ожидается.

## 2026-12-01 — уточнение границ профиля
- PR #72: head fbb26d7728cde5050f467882e4e027d7429e57fa, [Go CI 46532158538](https://github.com/Abbygree11/Hero-Builder/actions/runs/46532158538) completed/success; merge c0b9bfac75496f91e2ee70970a50b052b5ff96b0.
- Текущий пакет меняет только документацию, новые тесты механик локально не запускались. Не является реализацией кампаний или новых систем.

## 2026-12-01 — независимый контент типа кампании
- PR #73: head 443f31a02ec287a89f8db805f13efbf0082877bb, [Go CI 46534219219](https://github.com/Abbygree11/Hero-Builder/actions/runs/46534219219) completed/success; merge 51d39e7cc3ac0eeff806d9b133c447b178e7a9e0.
- Новый пакет только документационный. Не является проверкой полной изоляции существующих каталогов, реализацией наследования или редактора. Новые тесты механик локально не запускались.

## 2026-12-01 — классовые владения и Scholar
- PR #74: head fb09d6095291c3a3bd71256003d87c7eb680fba9, [Go CI 46534700287](https://github.com/Abbygree11/Hero-Builder/actions/runs/46534700287) success; merge b1cb3d990e5e28e9bab41321a59304e7afd0c0a3.
- Источники: официальные Basic Rules 2014/2024, class traits, multiclassing, Scholar. Регрессии: edition/order grants, independent slices, Scholar timing/ownership, числовая expertise, codec, level-up without refill. Локальные test/vet не запускались; новый CI ожидается.

## 2026-12-01 — боевые стили
- PR #75: head 60963f7b797b5ba704d9346f476570649ff50491, [Go CI 46535233188](https://github.com/Abbygree11/Hero-Builder/actions/runs/46535233188) success; merge eccfaadbee0e74c01ee755edb199d341d16ce303.
- Сверены official Basic Rules 2014/2024, Fighter/Champion и Fighting Style Feats. Добавлены тесты уровня/редакции, дубликатов, замены, независимости каталога, Defense с/без брони, повторяемости и сохранения spent slots после level-up. Полные локальные проверки не запускались; новый CI ожидается.

## 2026-12-01 — профильное оружие и mastery
- PR #76: head da978015616f59c36e508792c4b546baa1665689, [Go CI 46536007747](https://github.com/Abbygree11/Hero-Builder/actions/runs/46536007747) success; merge 2d649cacd183271fd6746322b79c8bbdef07785c.
- Сверены официальные Basic Rules 2014/2024 Equipment и 2024 Fighter. Добавлены тесты exact profile/version, independence, trident edition delta, mastery quota/duplicates/timing, NextOptions, codec and saved advancement. Полные локальные проверки не запускались; CI ожидается.

## 2026-12-01 — замена Weapon Mastery
- PR #77: head ad3a348050c688d91b9730e571863b22be9577f0, [Go CI 46629959309](https://github.com/Abbygree11/Hero-Builder/actions/runs/46629959309) success; merge 9ec0ca79f175e0dbe31978c419da0ab057326b51.
- Сверено official Basic Rules 2024 Fighter Weapon Mastery. Добавлены тесты chronological replay/reacquisition, wrong edition/level/duplicate, options, сохранение истории и остатков, совместная подготовка и отказ без частичного восстановления. Локальные проверки не запускались; новый CI ожидается.
- PR #78 initial CI 46631178641 failure: formatting/vet success, TestSavedMasteryRestAndSubsequentAcquisition omitted explicit Second Wind resize policy at fighter 4 (capacity 2→3). Исправлена тестовая политика PreserveRemaining, чтобы проверить сохранение нулевого остатка; проверки движка не ослаблены. CI исправленного head ожидается.

## 2026-12-01 — предпросмотр атаки оружием
- PR #78: corrected head 811f9c8f922af409ee4a6854c59c2132bfd1405c, [Go CI 46631982879](https://github.com/Abbygree11/Hero-Builder/actions/runs/46631982879) completed/success; merge 1c8a8bcb43bebc6b6dd8fb9f527a7f7905734992.
- Сверены official Basic Rules 2014/2024 equipment/combat/class/feat and dwarf training. Добавлены регрессии класса/происхождения, PB once, finesse/thrown, grip/range/heavy, Archery/Dueling, GWF policy, active mastery after rest, invalid contexts, pure preview. Локальные проверки не запускались; новый CI ожидается.

## 2026-12-01 — объединенный боевой блок
- PR #79: head effbd5af7ad6d216389eac0d16ef9eb616f8a075, [Go CI 46633492251](https://github.com/Abbygree11/Hero-Builder/actions/runs/46633492251) completed/success; merge 781978c6da0c14af12a2f071aaa40b2cd0637293.
- Первый коммит группы: exact weapon damage distribution, manual/digital GWF, critical dice и floor; добавлены regression tests, CI всей группы ожидается. Локальные тесты не выполнялись.
- Второй коммит группы: natural roll/critical, Champion thresholds, Tactical Master and typed hit/miss mastery candidates. Добавлены тесты, CI группы ожидается; нет автоматического применения состояния цели.
- Третий коммит группы: weapon attack ledger в существующем action.State, ordinary/Light/Nick and loading budget tests, 2014 other-hand restrictions. CI группы ожидается; persisted ledger еще не подключен.

- Четвертый коммит группы: canonical owned item refs, compatible ammunition, Light extra damage/TWF and thrown transfer, profile rejection, atomic failed roll, ledger/preview integration tests. Общий CI группы ожидается; локальные test/vet не запускались. Не является полной encounter transaction.
- Initial integrated CI 46636105899 failure at Formatting (owned_weapon.go); corrected struct alignment. Vet/tests not run in that attempt; retry required.

## 2026-12-01 — применение боевых эффектов
- PR #80: head 444280e8a7bf06e136a6cb51912b819b2e474eec, [Go CI 46636305743](https://github.com/Abbygree11/Hero-Builder/actions/runs/46636305743) completed/success; merge c3170433ceb7b9dd57d8ccc669fa40f0f9e2880f.
- Первый коммит: typed mitigation, life damage and zero HP policy, regression tests. Общий CI ожидается; локальные test/vet не запускались.
- Второй коммит: shared lifecycle-based timed mastery, source-scoped refresh/expiry, Slow nonstacking, Sap/Vex factors/consumption, tests for invalid and out-of-order state. Общий CI ожидается.

- Третий коммит: integrated owned attack/target candidate, profile and life guards, mitigation incl temporary HP, mastery positive damage gating, Topple manual save/prone, confirmed Push, regression tests. Общий CI ожидается; полные локальные проверки не запускались.
- Initial integrated CI 46639582248 failure at Formatting (weapon_target_state_test.go); corrected target fixture alignment verified with local gofmt snippet. Vet/tests not run in that attempt; retry required.

## 2026-12-01 — требования локализации
- PR #81: corrected head a2afaf770f8c3dd6f639eaf3614cdfa795022a49, [Go CI 46639803916](https://github.com/Abbygree11/Hero-Builder/actions/runs/46639803916) completed/success; merge 3f980fb7b98dcdac75f15eff6ef35512efaa1332.
- Новый пакет только документационный: I18N-01–04, ADR-006, roadmap, workflow и будущая приемка. Не заявлять реализацию переводов, проверку глоссария или переключателя; локальные тесты не запускались. CI ожидается.
## 2026-12-01 — обязательные origin choices
- PR #82: head 3d0bf2e2e07f112ab56d0b891e3e31bd85b2e850, Go CI 46642219510 completed/success; merge b51f3e8f5e899021b39a27ed1f19a2ffb0a88096.
- Первый коммит: выбор языков 2024, дубликаты навыков, замена 2014, missing diagnostics, codec tests. Общий CI ожидается.
- Второй коммит: exact origin v2 pool projection, Stonecunning spend/expiry/recovery/codec and v1 isolation regression tests. Общий CI ожидается.
- Третий коммит: Magic Initiate background list/ability/choices, 2024 spell catalog v3, free cast and slot cast in same action ledger, restore and recovery, fighter without slots, rejection tests. Общий CI ожидается.

- Четвертый коммит: creation-only equipment and gold entitlements from first class/background, 2024 packages, 2014 Acolyte prayer choice, explicit Pending/Missing, codec and quantities tests. Локальные полные проверки не запускались; общий CI ожидается.
- Initial integrated CI 46646209410 failure at Formatting (starter_choices.go); corrected equipment field alignment using local gofmt snippet. Vet/tests not run in that attempt; retry required.
## 2026-12-01 — завершение части starter gaps
- PR #83: corrected head 2218cdca5ae63c2a6850ba8f4e02069c45f3cdfa, Go CI 46646390546 completed/success; merge f96387ac0458c4aca8a4be0e246a822f26656b2f.
- Первый коммит: explicit 2014 fighter/wizard standard equipment and alternate confirmed starting wealth, unique item instances, profile guard, codec and validation regression tests. Общий CI ожидается.

- HB-013R3G: CI #83 success, run 46646390546, merge f96387ac. Тесты новой группы: 2014 gear/gold, Magic Initiate replay/level exchange, invalid history, codec round-trip and spent balances. Полный локальный прогон недоступен; GitHub CI ожидается.

## HB-013R4A — постоянные черновики
- #84 head f9925f299490d1383506d8051d03fa7af2ee5300, CI 46647472954 success, merge ba995f947e77cb0d873bddca184ab86ea324a70c.
- New tests: strict schema5 builder document, profile isolation, legacy schema4 unchanged; migration 4→5 with original receipt replay; Memory/Postgres draft operations; HTTP v5 auth/CSRF/revision/replay/strict JSON. Full local checks unavailable; integrated Go CI pending.

## HB-013R4B — initialized starter state
- #85 head e30629a09d0b4b5499fb5da6319102b34bea7461, CI 46649328532 success, merge 37c90fc4db5df9c5b6ee8b041493988eeda38df4.
- Tests: initialized schema5 canonical roundtrip both editions, no implicit refill, exact large int64, item/ownership/profile/turn validation, missing creation gaps, Memory/Postgres internal initialization and HP/Second Wind transaction receipts, draft overwrite rejection. Full local checks unavailable; integrated Go CI pending.

## HB-013R4C
- #86 head 5ddc9b0342dc09cf9e9434fb13a748737f1f6e0d, Go CI 46650411053 success, merge 441f3ff26999ed5aca6e38d8cfb3d8ee17061680.
- Tests for persisted clock/rest sequence, Stonecunning expiry and recovery, action/bonus use, free cast, replay and owner guard in Memory/Postgres. Local full tests not run; integrated CI pending.

## HB-013R4D
- #87 head 798ce4f109d251c41a78f49b41174f11f73f2c4f, Go CI 46653261944 success, merge 0330fe4e310c96ada571e9ea1a9154ede1b8d1eb.
- Tests: inventory/coin atomic purchase, equip/AC, removal, quantity, ownership and replay; persisted level-up across both editions, new wizard pools, spent balance preservation, missing choice rejection, preparation timing. Full local checks unavailable; integrated CI pending.
- Initial integrated CI 46654202584 failed inventory empty-state regression in Memory/Postgres (non-nil empty slice after last removal). Normalized last-item removal to nil, preserving original empty-inventory representation. Formatting/vet and other tests passed in initial run; retry required.

## HB-013R4E
- #88 corrected head f0c847858db442d88e0f6a12c12a68819f0d1f82, CI 46654547134 success, merge 533283bbd25598433f674ecaf2c4dc96b5e7338b.
- Tests: temp HP absorption, zero/instant death, natural death save 1/20, tracked duplicate rejection, stored evidence validation; Memory/Postgres weapon miss/critical ammo spend, failed damage faces atomicity, replay/ownership and life persistence. Full local checks unavailable; integrated CI pending.
- Initial integrated CI 46657177762 stopped at Formatting (starter_combat_command_test.go); corrected field alignment using local gofmt snippet. Vet/tests not run in that attempt; retry required.
- Retry CI 46657391378 passed formatting/vet and character tests, failed Memory/Postgres combat fixture 2024: DEX 12 + Heavy longbow correctly requires two d20. Updated fixture to confirm disadvantage and supply both faces (including two natural 20s for critical); no rules change. Retry required.

## 2026-12-01 — scope clarification
- #89 corrected head 277d804adae585527348ba23ba7f57e95110683f, CI 46657789011 completed/success, merge 8e58e12d21440020350cb0d3839689a82e9b0cc7.
- Documentation-only scope update: user-confirmed smart sheet, no VTT/encounter dependency. Existing tests and code preserved; no new runtime behavior claimed. CI pending.

## HB-013R4F — первый подэтап
- #90 Go CI 46664859965 success, merge a1094c409f37f2fd880ca2be5230a9cc1e057521.
- Added regression coverage for unknown AC (both editions, manual/digital pure roll, optional damage, natural 1/critical, contradictory target), targetless persisted ammo spend/replay and own-turn inference in Memory/Postgres fixtures. No local full test run; integrated CI pending. No public activation.

## HB-013R4F — personal end-turn and manual action budget
- #91 head 6184bfe5c4b583e3600b508103a0b23cb206e94a, Go CI 46671082840 success, merge 5f3becbdceeaa343af93eb378cdcc9c2c7a63541.
- Added both-edition tests for closing own turn, preserving/spending/refreshing reactions, invalid/duplicate costs, no actor requirement, document roundtrip, untouched inventory/resources, Memory/Postgres receipts and ownership. Full local checks not run; Go 1.23.2 in sandbox and GitHub DNS unavailable; integrated CI required.

## HB-013R4F — digital rolls and personal history
- #92 head 12380426f927559c9271187ec3fe9506730204fa, Go CI 46672283846 success, merge 69fa75635847aa979019174bc1608472ca6031bb.
- Added regression coverage for journal retention/order/evidence validation, free roll unchanged balances, Memory/Postgres digital receipts/replay/conflict/owner/failure, digital weapon critical and death save. Full local checks not run; integrated CI pending.

## HB-013R4F — starter sheet read model
- #93 head 97ced555f4f69bc2051209b86a494d62e3d540f1, Go CI 46674353808 success, merge 9a0a9a614450da2ffbef66f6107998934ec265bc.
- Added both-edition projection tests (current balances, spent attack, spell identities, all checks, roll history, exact int64, deterministic bytes and detached output), Memory/Postgres owner and draft gates, read-only revision check. Local full checks not run; integrated CI pending.

- Go CI 46675560799 failed at Formatting (`internal/character/starter_sheet.go`); corrected composite literal alignment; follow-up CI required before merge. No tests ran in failed attempt.

- Go CI 46677250771 failed at the same Formatting step. Reproduced all struct declarations and functions of the changed file in local gofmt; corrected remaining Passive field alignment. Local gofmt reports no differences in those reproduced sections; full build/test still requires CI.

## HB-013R4F — starter preview HTTP
- #94 head 1b1a9473d5fa2e5c0b5653acb78fca615b3d175f, CI 46677716608 success, merge d5c5a92778c4db7d69c9c2bc80a61a4503b416b2.
- Added strict payload tests and PostgreSQL HTTP integration with both profiles, real server auth sessions, CSRF, owner isolation, initialization, digital replay, conflict, own turns, body limit, and disabled-by-default server route. Local full checks not run; CI pending.

- #95 head b9536df24ffa83562787c40f0fd300c3ae9c4e46, CI 46682498008 success, merge 362808850b5b25696bbbb7a88fbb52f618d5623b. Rest and advancement HTTP integration tests added, local full tests not run, CI pending.

- Check identity/total/unchanged state and correction bounds tests for both editions, plus owner/replay HTTP coverage. CI pending.

- Weapon preview HTTP tests: owner, stale revision, blocked untracked, available on own turn, repeated reads keep revision. CI pending.

- CI 46684491090 failed at Formatting (starter_weapon_view.go); reproduced exact file locally with gofmt -d and fixed the reported alignment. Full build/test not run in that attempt; follow-up CI required.

## HB-I18N foundation
- #96 head 530e0201ecc925a4998f9ab2cd03eb75da58c5b5, CI 46686221002 success, merge c0fe6b282e42ce2479f3922058f2089f5963697a.
- Added catalog name coverage, translation key/parameter parity, exact fallback and detached resource tests, HTTP resource tests and Node browser module tests for preference, cache, formatting, plural and unavailable storage. Full checks not run locally; CI pending. No actual browser/mobile/accessibility verification yet.

- HB-I18N search: client matches English and Russian names in exactly the requested profile/catalog/version/kind, case/whitespace and ё/е tolerant, locale-aware sorting and stable IDs. Tests for cross-edition/version exclusion and translated query after switching locale. Explicit alias resources and full-text description search remain pending. CI required.

## HB-UI Classic v4 live preview
- #97 head 4a34f2512e54adcf18014e5858cc2d857a7d5e49, CI 46689051716 success, merge dee449f993385f5b48a180091997bc8133eb9741.
- Added Node controller tests for ambiguous response exact replay, revision conflict, draft initialization, precise decimal values, read-only preview; JS syntax CI step, Go static shell route/security headers test. Full tests and browser/device verification not run locally; CI pending. Static assets gated by development preview configuration.

- #98 head 381a8e9fbb637ced9419b9e65579bc5c54fbd504, CI 46692262030 success, merge 68e9c7ccefb3eb17318c10d0467b607402c6c10c. Added rest preview owner/stale/read-only/commit equivalence tests both editions and client detached preview test. CI pending.

- Node sheet input tests cover inventory canonical IDs/price/quantity, short rest faces and choice, full pool exclusion, 2014 allocation vs 2024, manual attack evidence and invalid combinations. Go API candidate tests and embedded assets updated. Full CI pending; no browser test yet.

- API projection/rest candidate commit 7aa4100fec332d7169e03353676dbc627b034403: CI 46693563256 success. Added browser integration using runner Chromium/CDP, real PostgreSQL and fixture identity; final CI pending. No claim of browser pass until run succeeds.

- #99 head 2777c9d6bd62d1cf00d55eaecdc19a9c2faab890 CI 46694293998 success, merge ab000f2635bc8759a8089479108db94753730b1e. Added owner-scoped read-only plan/preview HTTP tests for both editions, no local full run; CI pending.

- Node input tests added for explicit class/ASI/mastery/HP selection, pool policies, new wizard acquisition/preparation membership, opt-in rest preparation and mastery. Browser test extends actual two-edition fighter level-up through plan/candidate/commit, no mutation on preview, inventory/roll history retained. CI pending; no full local run.

- CI 46696797179 (#224): Go tests, race detector and Node tests passed; Chromium integration failed before page load (`Chrome did not start`, no DevToolsActivePort in 10 s). Increased bounded startup window, captured browser stderr/exit details, extended outer test timeout. No browser pass claimed for #224. Added first wizard acquisition plan and learned-book projection assertions to persisted advancement tests. Follow-up CI required.

- #100 head a8f6aa2dfe52a4d7d26bc8845380b2a19632c691 CI 46697455983 success, merge 2fe60698231a12e6a00f344c97d605b1b158d8c0. Added initiative journal/no state changes, base speed/AC breakdown projection and Chromium initiative/bilingual search checks, both editions. CI pending; no local browser run.

- Theme unit tests: all preset contrast thresholds, custom rejection, persistence and corrupt/unavailable storage. Browser checks actual computed CSS values, valid saved preference, rejection and unchanged revision. CI pending.

- #102 head d57ca4ea0ef0ef6200708194a26eed40546756a2 CI 46714067124 success, merge ba37b47cd169774357861c23071b5fe790c51fa8. Added personal text round-trip, old shape, invalid field/text/limit, no gameplay changes, HTTP owner/revision/replay/clear tests. CI pending.

- Added media unit tests for actual format, PNG alpha, JPEG comment/trailing data removal, dimension/pixel/encoded byte limits, truncation and active content rejection. CI pending; no end-to-end upload/read/owner test until storage/API exist.

- #103 head 98448ae357c5050e3ee86bd1874a8f8f4eb40e78 CI 46716196243 success, merge c3015a119dd5674e071a5a2f1373de838b3d85fb. Added media DB5 upgrade/preserved receipt, private manifest/read, replacement/deletion, replay/reuse/stale, transactional rollback, slot order and gameplay independence tests. CI pending.

- Added real PostgreSQL media HTTP owner/session/Origin/gate tests, input format/size/revision, receipt replay, binary security headers and deletion, gameplay revision independence. CI pending.

- Media storage CI 46717233442 (#236) success. Added Node binary retry/conflict/refresh tests and actual Chromium upload/preview/reopen/replace/remove for both editions, asserting unchanged gameplay revision. Final CI pending; no claim of manual browser check.

- CI 46717581333 (#237) passed authenticated media HTTP integration. Additional browser-client unit test protects exact binary replay after a malformed successful receipt; invalid response is an unknown commit outcome, not a rejected command. Final CI pending.

- #104 final head f0a461331e27769f62a91d8b785a18709f026001, CI 46718464321 (#239) success including Chromium, merge ac88f1604d829d471f8d82a63c0f040fb3fa454b. User scope clarification is documentation-only; no additional media UI implementation or manual local test claimed.

- Docs-only PR #105 CI 46719722032 (#241): non-browser checks passed, Chromium failed before page load (`Chrome did not start: exit=null`). No browser pass claimed. Added compression/cache-aside requirements and acceptance scenarios, no runtime changes; follow-up CI required.

- #105 head e025c0624ab8bb82da30a2666f8cd29a9b0d7918 CI 46720885818 success, merge f839d0da0288d41f6a31f1ccdc877e533561261d. Compression tests: synthetic detailed JPEG byte reduction and profiles, premultiplied alpha area reduction, PNG alpha, no upscale, PostgreSQL stored dimensions and replay/read equality. CI pending; no real-photo visual review.

- Node private cache loader tests for manifest gate, cache hit/dedup, replacement/prune, owner mismatch, denied response, unavailable cache fallback, late response cancellation. Actual IndexedDB transaction/eviction and browser reload tests still to be added. CI pending.

- CI 46721719070 (#244) success for compression profiles. Added actual Chromium request counts with page reload and explicit cache purge, replacement/deletion, LRU transaction and logout cleanup. Final CI pending. No claim of full offline or exhaustive cross-tab tests.

- #106 final head d4f104f26fcd212ec3316beca16075bd85611720 CI 46722679216 success, merge b2f5e8158afbbfff595f812b8f757ff55845a7d4. Added standalone design mockup only; no runtime change. Design selection, manual browser and EN/contrast audits remain pending.

- Prototype v1 CI 46725749255 (#248) success. V2 design-only revisions published; no gameplay or browser validation of revised prototype claimed. CI pending.

- V2 CI 46728234239 (#249) success. V3 design-only prototype; no claim of runtime changes or manual visual verification. CI pending.

- Expanded design-only level-up mock choices and summary. CI pending; no browser verification claimed.

- PR #107 head 2f0e476271f0bd72e1e74383a8ed6c96f5acbada CI 46735175329 (#251) success. PR diff reviewed: documentation and standalone prototypes only; no runtime sheet files changed. Recorded explicit scope clarification preserving Classic v4; new docs-only CI pending.

- #107 head f8089930f81fae1bbc649326013e84b7d96ed2ca CI 46736127243 success, merge 1e60531d630c9ea93ed3f5bab50fd6385f6d954b. Creator service tests on Memory/PostgreSQL for pinned catalog, incomplete rejection, pure preview, exact candidate equality, initialized first record, receipt replay/reuse, ownership and no draft exposure; strict request and disabled production route tests. CI pending, not browser tested.

- CI 46737306429 (#254) stopped at gofmt on creator_view.go; corrected struct alignment. Added authenticated HTTP catalog/preview/confirmation/replay, Origin and owner checks for both editions. New CI pending.

- Node creator model tests: blank state, exact payload, score mode validation, preview invalidation, no confirmation before ready unchanged preview, ambiguous retry exact body. CI pending.

- Creator backend CI 46737664667 (#255) success. Added creator shell/module asset checks and Node syntax check; actual end-to-end creator browser test remains to be added. CI pending. No manual local visual check.

- Creator model CI 46738025759 (#256) success. Added Chromium fresh editor flows 2014 fighter and 2024 wizard with real options, empty initial state, preview and atomic creation, note and portrait persistence, return to existing Classic. Added upload acknowledgment after failed manifest refresh and UI interaction lock. Final CI pending.

- #108 final CI 46739320804 (#258) success; #109 final CI 46740533416 (#260) success, merged a544aac692658292e497f779c5d0513be1a91b5b. Approved v7 exact HTML: local Node syntax check and actual Chromium (conditional variant, source-local choices, 2/2 class skill cap, replacement after unchecking, ability modifier, 390px mobile layout, stage scroll). No page errors. Git blob df955350bb155dcc2b33d991f576dce0f08c151f matches local file. These prototype tests are not real API tests. PR #110 adds model cap/conditional steps/ability tests and updates 2014/2024 browser creation scenarios; CI #262 syntax/localization/formatting passed, full CI pending at time of record. Local clone unavailable (DNS), no local runtime build claimed.

- #110 final CI 46752546399 (#263) success, merged b65236ce862f9efe6b0d19f5013d72b4797ab1b8. Next desktop/source group: source mapping tests for both editions, client filter regression, separate Compose config/build CI job. Local environment lacks Docker and git clone DNS; no local container startup, browser or Google login claimed. CI pending.

- #111 final CI 46754112260 (#266) success, merged 3420097abe38d4486e8edcc9118563e5824ad470 (including Compose config/build checks). Grouped source follow-up: model regression across two Plane Shift document fixtures, different worlds and unavailable category, exact book and group selection, real 2014/2024 browser flow updated. Fixtures only, no claim of installed supplements. CI pending; no local Docker or runtime verification.

- #112 CI 46754950435 (#268) success, merged 77d8436897857f06e7f833985524d65bf6e58dff. HB-CONTENT tests: manifest scope, edition separation, shared concepts, query paging and blob corruption. Docker CI downloads/validates pinned reference data; no claim of completion until CI reports success. Local environment lacks Docker/clone connectivity; source tree and sample records inspected via GitHub API.

- #113 initial Docker CI #270 failed at SRD-2014 SpellCastingOption.json: upstream uses integer primary keys. Confirmed upstream sample pk=5005; corrected reader to normalize integer PKs without float conversion, added negative and large-ID regression. Re-run pending; no full import success claimed.

2026-12-02: #113 CI #272 success, merged cf5e113fbf7a260b02594d7393f2077266f4e982. User explicitly rejects SRD-only catalog scope. Expanded factual subclass source index (docs/rules/subclass-source-index.json/.md): 118 official 2014 names, 56 official 2024 names, 96 2014 and 1 2024 additional source records from pinned Open5e. Not exhaustive, not mechanically enabled; commercial texts not bundled, OGL candidate license review pending. Next broad licensed package import and rules coverage; frontend unchanged.

- #114 CI 46757885739 (#274) success, merged 97cf78c84784e6b40be253c98578f7aa080a68b6. Next source registry: 23 actual Open5e document records and 199 fixture paths from pinned tree; supplemental CC BY attribution checked against Open5e and Foundry package pages. Added tests for edition isolation, candidate vs installed state, and separate replacement spell lookup. Docker build must verify 84 fixtures and offline read; CI pending. No new gameplay or local Docker startup claimed.

- Source filter: actual advancement class and subclass option metadata from the same trusted starter source as creator; browser test asserts class filter and retained choice. Subclass-specific UI still needs browser scenario at applicable levels and expanded real class catalog. No complete gameplay coverage claimed.

- #116 CI #278 success, merged c3bf90d6a2dcefb11513a7d5f459cc967248ad3e. New origin group adds rule tests for race ASI/speed/duplicate languages and real create/restore projection for all newly selectable species. JS model regression for source-local language filtering. Localization pairs updated; CI pending. Conditional features use manual adjudication and are not claimed as automated. No local browser/Docker run claimed.

- #117 CI #281 success, merged 17593fda4fc105864b8e37f7f58e6c339dda3af1. Half-orc group: added tests for melee/versatile vs thrown/ranged critical dice, no extra flat bonus, distribution mass, endurance eligibility, resource use, round-trip and short/long rest. CI pending; no local Docker or browser run claimed.

2026-12-02 — batch origin coverage after #118 green CI #283, merged 18ab6db1e0226c38ff609feaa4d012e6ea8004ed. Adds all nine open SRD species per edition, 2014 High Elf/Rock Gnome and ten Dragonborn ancestries, 2024 elven/gnomish/tiefling lineages, ten Dragonborn and six Goliath ancestries. Actual selected ASI, skill/language conflict validation, level-gated spell entitlements, elven weapon proficiency, Orc endurance. Manual-use resource pools for breath, adrenaline, giant boons, flight and forest gnome spell, rest recovery. Contextual abilities, spell casting, heroic inspiration and nested human feat choices remain explicitly manual, not full automation. Source: SRD 5.1 and 5.2.1 CC BY 4.0, https://www.dndbeyond.com/srd; pinned Open5e. No claim of all non-SRD official/supplemental species (including Aasimar 2024, other 2014 subraces, UA etc.). Tests exercise all 46 current species/lineage combinations. CI pending. No legacy compatibility work or frontend redesign. User requests full functional groups per interaction, not one race per turn.

- #119 CI #285 passed initial full matrix and Docker build. Follow-up fixes current-level resource resolution and adds regression tests for level-5 flight, gnomish mental saves and Alert initiative. Re-run pending; previous green does not certify new head.

2026-12-02 — #119 green CI #287 merged 5e92bbb3559d06f1bfc36d787fb1ba956b141130. Class foundations group, first commit: 12 base definitions per edition and one SRD subclass each, correct subclass timing, primary ability prerequisites, first-class skill quotas, saving throws, hit dice, basic weapon/armor training, nonstacking Extra Attack, spell slots through existing magic engine. Specialized spells, feats, class choices, subclass effects and multiclass skill grants still manual. Creator/equipment integration follows in same branch before PR. SRD 5.1/5.2.1 CC BY 4.0. Tests added for 24 histories through level 20; CI pending.

2026-12-02 — #119 green CI #287 merged 5e92bbb3559d06f1bfc36d787fb1ba956b141130. New class group integrates 12 base classes per edition and one open SRD subclass per class, correct class/edition selection level (2014 level-one subclass stage), first-class saves, hit dice, skill counts, starting gold, initial and multiclass weapon/armor training, nonstacking Extra Attack, spell/pact capacity via existing magic engine. New classes explicitly marked manual for incomplete class choices, spell acquisition, special actions, tools, subclass effects and multiclass skill grants. Only gold alternative enabled for new classes; no fabricated equipment packs. 2014 rogue Performance allowed, 2024 not. No claim of full class automation, full PHB or supplemental coverage. SRD 5.1 and 5.2.1 CC BY 4.0, https://www.dndbeyond.com/srd; verified pinned Open5e core traits. CI pending. No legacy compatibility layer or sheet redesign.

Same class batch: imports factual names and explicit level-acquisition rows from pinned Open5e ClassFeature/ClassFeatureItem tables (not protected commercial text). 187 2014 and 188 2024 additional manual feature-level records; excludes numeric table columns, duplicated implemented features, and generic subclass/ASI markers. Displays at actual acquired levels and first-level subclass stage. Some RU feature names fall back to English with explicit manual suffix. Dedicated feature actions and missing table rows require further audit. CI pending.

Same class batch: 187 (2014) and 188 (2024) manual level-feature records imported from pinned source; added manual class resource counters for 2024 Rage/Wild Shape, both editions' Bardic Inspiration, cleric/paladin Channel Divinity, Ki/Focus, Lay on Hands, Sorcery Points, 2024 Innate Sorcery. Actual capacity and rest rules, manually corrected balance, no claim of action/effect automation. 2014 Rage/Wild Shape omitted from counter group pending unlimited capstones. Tests for 20 additional class creation/save/restore paths, first-level subclass client payload, resource recovery definitions. Prior CI #289 success on initial class foundation head fff07ca59e0eca48cdc3f587fda345164934a4ad; new head CI pending. Some untranslated feature names fall back to English; explicit manual suffix. Full non-SRD subclasses remain unimplemented.

2026-12-02 — #120 final CI #291 green, merged 79ae1eb71ea04abc39ccea53a9eeab088b0b1d09. Full open spell metadata catalog v4 contains 319 SRD 2014 and 339 SRD 2024 entries; factual spell definitions from 5e-bits/5e-database pinned a6212beb4b278917c2cff41c2b04c4ef4f3e0d6f (base class lists including Paladin; Open5e source alone omitted Paladin 2014 and included subclass-granted spells), Open5e pinned save metadata, CC BY 4.0 SRD 5.1/5.2.1. Existing tested numerical formulas retained; other effects explicitly manual. Wizard creator and new wizard level entry use full catalog. Long-cast timing metadata retained, action engine currently rejects Other. Data provider discrepancies beyond tested examples require ongoing audit. No full automation or non-SRD spell claim. CI pending.

2026-12-02 — #120 final CI #291 green, merged 79ae1eb71ea04abc39ccea53a9eeab088b0b1d09. Magic batch: full open spell metadata v4 (319 2014, 339 2024), verified base class list source 5e-bits/5e-database a6212beb4b278917c2cff41c2b04c4ef4f3e0d6f and Open5e pinned save metadata. All ordinary casting classes have class-level quotas and validated first-level selections, actual casting ability and compatible slot calculation, confirmed cast spends current resource, restore overlays balances. Long casting only allowed when untracked and confirmed. Existing spellbook remains distinct. Manual effect metadata only for most spells; subclass grants, ritual/concentration automation, higher level selection and rest replacements for non-wizards not yet wired. CI pending. No UI redesign or local acceptance claim.

#121 CI #293 stopped at Go map alignment, fixed; subsequent #294 passed Docker build and reached tests. Follow-up adds ordinary class spell acquisition plan/preview/confirmation and focused regression. New head CI pending.

Same magic batch: ordinary class spell additions are integrated in actual level-up plan, candidate preview and confirmed command; previous 2014 daily prepared lists may defer filling expanded quota until long rest. Daily preparation now supports Cleric/Druid both editions, Paladin 2014 unrestricted, Paladin/Ranger 2024 one replacement; verifies actual class list, capacity, spell level, duplicate picks, 2014 study time, confirmed long rest and current resource balances. Level-up replacements, class-specific always-prepared spells, extra cantrips and Mystic Arcanum remain outstanding. Added pure rule/advancement regression tests. Latest CI pending; no full local startup claim.


2026-12-02 — #121 final CI #296 green (run 46774215469), merged. #122 regression matrix covers concrete acquisition counts, canonical templates, ownership validation, armor formula/cap, magic metadata, family rejection and immutable snapshots. Source snapshots pinned and selected discrepancies corrected against official rules. Full local checkout unavailable; remote CI pending.

#122 CI #299 (46847190509): Docker build, offline compendium and JS checks passed; Go test job stopped at gofmt in item_catalog_test.go before vet/race/browser. Fixed spacing; rerun pending.

#122 CI #300 (46847525061): formatting, vet, Docker and offline compendium, JS, application, character, localization and weapon packages passed; race run failed only on old progression mastery option count (16 vs 34). Updated expectation for new catalog and added reach plus magic acquisition/persistence/isolation regressions. New CI pending; browser step not reached on #300.

#122 CI #301 (46847969914): Go/race and Compose passed; browser failed selecting exact Dagger label now augmented by price. Changed browser scenario to stable acquisition index plus search; same group added attunement validation/persistence and weight projection. Memory/Postgres tests cover cap, duplicates, release and removal; current head CI pending.

HB-ITEMS browser regression now dispatches actual search input event and checks filtered choices; adds confirmed cloak attune/release and weight projection in both editions. Known subtotal checks overflow. New tests not yet verified by CI.

#122 CI #303 (46848825552): Go/race and Compose passed; browser failed missing itemSearch. 2024 Luckstone ID contains parentheses rejected by localization contentKey; normalized ID and added key grammar regression, browser wait. Added actual armor check regression including cancellation and removal. Current head CI pending.

HB-ITEMS passive item integration tests: acquisition versus attunement versus worn use, cumulative compatible AC/save bonuses, actual save roll, luckstone initiative, bracers blocked by armor, cleanup after release/removal; browser cloak wear/release. CI pending.

#122 CI #304 (46849627453): Compose passed, Go formatting parser failed because the inserted regexp literal was malformed. Repaired literal and aligned new Go fields; #305 superseded by latest head. Full CI still required.

Healing potion tests both editions: invalid dice, real tracked action or bonus use, second use rejection, cap HP, digital roll and final stack removal. New head CI pending.

#122 CI #306 (46849999334) success including Go/race, Compose and desktop/mobile Chromium for armor and passive magic items head 91e9314. New charge accounting tests cover real capacity/spend, attunement, action, daily recovery/cap, duplicate dawn, 2024 limit, final destruction and removal. Potion and charge code not yet verified by final head CI.

HB-ITEMS CI #307 (46850344557) success for potion head 3ffab9a including Go/race, Compose, desktop/mobile browser. Expanded service tests in Memory/Postgres for potion/charge persistence, replay, owner and duplicate dawn; browser scenario uses actual healing and wand recovery in both editions. Final head CI pending.

HB-ITEMS #122: runs #308 (46850707176) and #309 (46850933603) passed test and local-compose jobs; integrated browser potion/charge interactions and Memory/Postgres checks passed. Edition-specific shield AC regression added afterward; final run pending. Local user acceptance not performed.

#122 final CI #310 (46851575079) green and merged. HB-PACKS tests verify every recipe's catalog references, quantities and unique owned IDs, one transaction debit, no duplicate acquisition, consumable decrement, document round-trip, updated starting equipment expectations. CI pending.

Modern starter package matrix covers all 12 classes and 13 standard packages, exact gold, no pending contents, invalid/missing variable choices, unique item IDs and focus ownership. Creator receives actual package list, not duplicated JS class tables. CI pending.

HB-PACKS #123 pack-only CI #312 (46852481764) green. Added standard carry limit/known-overload and size/Powerful Build tests. Current head CI pending.

2014 grouped class package matrix for all 12 classes: resolved items, exact gold, no pending contents, unique IDs, owned focus and rejection of unknown groups. CI pending.

HB starter equipment and packs: runs 312, 313, 314 and 315 passed (pack recipes, modern and legacy standard class equipment, carrying capacity). Container placement adds regression tests for cycles, nested weight, persistence, overcapacity and released contents. Final CI required before merge.

#123 final #317 green and merged. HB-MAGIC-ITEMS: scroll catalog validation, actual scroll action/no slot/check and failure transitions, persisted outcome. New head CI pending.

Scroll integration regressions cover a complete Wizard in both editions: actual stack decrement, normal spell and required high-level check, failed check consuming action and item but no cast record, digital roll, no slot spend, noncaster rejection and persisted result. Final CI pending.

CI #319 (46855967151) green on initial scroll code, including Compose and Chromium. Typed resistance and potion lifecycle group adds regression tests in same PR; final CI pending.

#320 (46856423808) passed scroll regression head. New resistance tests cover 2014 vs 2024 attunement and action cost, nonstacking damage halving, Magic Missile immunity, explicit game seconds expiry and protection death save. Pearl tests cover actual slot use/restore, full slot rejection, action, daily balance, fixed dawn and duplicate event. CI pending.

#124 CI #321 (46856876708) green, including browser and Compose; #322 (46857238662) stopped at Go formatting, Compose green. Fixed alignment and extended service Memory/Postgres and browser regression coverage. Final head CI pending.

2026-12-02 — PR #124 влит после зеленого CI №323 (46858004149), включая Go с race detector, PostgreSQL, desktop/mobile Chromium и сборку Compose. HB-EFFECTS: локальные проверки описаны в PR. Регрессии обеих редакций покрывают таймеры, слоты, свитки, КД, иммунитет, скорость, исходы концентрации, временные HP, недееспособность и ручное понижение HP до нуля. Общий тест Memory/PostgreSQL проверяет отображение и повтор квитанции Magic Initiate. Локальная ручная приемка не проводилась.

HB-EFFECTS: PR #125 влит после зеленого CI №326 (46861332995). Продолжение покрыто сценариями обеих редакций для смены скорости, раздельного снятия условий, сохранения пройденного расстояния, проверок с помехой, длительностей и концентрации от круга. Добавлен браузерный сценарий постановки и снятия опутывания в Classic. Локальный OIDC discovery недоступен. Полный CI продолжения ожидается.

HB-EFFECTS: #126 влит после зеленого CI №328. Добавлены проверки обеих редакций для временных характеристик, расчета бросков и заклинаний, снятия предметов, Mage Armor при надевании брони и False Life с сохранением источника временных HP. Браузерный сценарий читает свиток False Life и проверяет хиты, историю и баланс ячеек. Ручная приёмка не проводилась. CI ожидается.

HB-EFFECTS: #127 влит после зеленого CI №330. Добавлены проверки обеих редакций для создания, настройки, активации, редактирования и удаления собственного предмета, модификаторов Силы, КД, оружия и магии. Браузерный сценарий добавляет бонус в Classic, активирует и редактирует аксессуар. Полный CI ожидается.

PR #128 влит после зеленого CI №332. Для свойств предметов проверяются обе редакции, независимые строки урона, вклад эффективной характеристики, ручные и цифровые кубики критического попадания и сохранение типов в истории. В браузерном сценарии добавляется отдельная строка урона заклинания. Полный CI ожидается.

PR #129 влит после зеленого CI №334. Регрессия независимых одноцелевых строк проверяет две прибавки Силы и две строки КД (фиксированная и масштабируемая), сохранение строк на листе, редактирование и удаление в обеих редакциях. Локальное выполнение не проводилось; CI ожидается.

Дополнена регрессия общего источника: две отдельные прибавки Силы меняют модификатор дважды, реальный спасбросок должен принять итоговый вклад; две строки КД агрегируются по предмету. CI нового коммита ожидается.

PR #130 влит после зеленого CI №337 (46877234461). HB-EFFECTS: новая регрессия в обеих редакциях для CON и максимума HP, активации без лечения, Second Wind, отдыха, повышения уровня, снятия и ограничения HP. Локальные тесты не запускались; CI ожидается.

Регрессия также проверяет каталоговый Amulet of Health обеих редакций, обязательную настройку, минимум CON 19, общий пересчет максимума HP и снятие эффекта. CI ожидается.

PR #131 влит после зеленого CI №340 (46878875022). HB-EFFECTS: регрессии обеих редакций для собственного доспеха/щита, экипировки, настройки, условных AC/HP и типизированного урона, контейнера и неверных условий/полей. Локальные тесты не запускались; CI ожидается.

HB-EFFECTS: CI #342 (46881375914) зеленый для неоружейной части. Добавлены обе редакции: отдельные бонусы двух экземпляров одного типа, настройка, ручной и цифровой бросок, сохранение имени и типов урона, очистка при метании и ограничение HP. Browser-сценарий создает щит с условием и оружие через Classic. Итоговый CI ожидается.

PR #132 влит после зеленого CI №345 (46882332979). Новый пакет: регрессии обеих редакций базовой формулы, нескольких типов, именованных атак, ручных/цифровых бросков, крита, сохранения истории после редактирования и восстановления наследования. Chromium-сценарий создает переопределенный урон и именованный вариант. Локальные тесты не запускались; CI ожидается.

CI №347 выявил синтаксическую ошибку в списке полей адаптера атаки; исправлено. Повторный CI ожидается.

PR #133 влит после зеленого CI №348 (46884156073). Новый пакет: регрессии обеих редакций пользовательских зарядов, настройки, бюджета бонусного действия и реакции, рассвета и отдыха, изменения емкости, удаления; временные эффекты, расходник, повторное применение, сохранение снимка, истечение и ограничение HP. Chromium создание собственного пула и расходуемой способности. Локальные тесты не запускались; CI ожидается.

PR #134 merged after green CI #350. Новый пакет: ручные/цифровые броски, промах/крит, Сл от текущих характеристик, типизированное уменьшение при спасброске, транзакционный rollback неверных граней, лечение и временные HP, сохранение истории после удаления предмета; Chromium автоматическая выдача временных HP через редактор. Локальная ручная проверка не проводилась, CI ожидается.

CI №352 остановился на gofmt теста starter_action_resolution_test.go; выравнивание исправлено, повторный CI ожидается.

CI №353: Go/Race и Docker пройдены, Chromium обнаружил неверное ожидание замены ранее имеющихся временных HP (9) на 4 при режиме сохранения большего. В браузерном сценарии явно выбран replace; проверяется фактическая замена. Повторный CI ожидается.

PR #135 влит после CI №354. Новый пакет: регрессии обеих редакций для числовых проверок и инициативы, advantage/disadvantage и реальных бросков, типизированных защит, условий All/Any/None, остатка движения и ограничения HP, локальности оружия, отказа неверных строк. Chromium создание расширенных свойств. Локальная ручная проверка не проводилась, CI ожидается.

CI №356 выявил оставшийся вызов прежней сигнатуры проверок при использовании свитков. Адаптер свитка переведен на тот же числовой результат и режимы преимущества/помехи; повторный CI ожидается.

PR #136 merged after green CI #357. Новый пакет: регрессии обеих редакций раундов/секунд, начала/конца хода, снятия состояния, отдыха, группы замены, концентрации и ограничения HP. Chromium создание и завершение эффекта по раундам. Ручная локальная приемка не проводилась; CI ожидается.

CI №359 остановился на gofmt starter_sheet.go; выравнивание полей нового представления триггеров исправлено. JavaScript 35/35, повторный CI ожидается.

PR #137 merged after green CI #360. Новый пакет: регрессии обеих редакций иммунитета и преимущества против состояния, невидимости, ослепления/оглушения слуха, автоматических провалов, концентрации и движения, окаменения, HP при ручной потере сознания. Chromium наложение/снятие паралича. Ручная локальная приемка не проводилась, CI ожидается.

CI №362 остановился на gofmt starter_extended_properties.go (лишняя пустая строка). Исправлено, повторный CI ожидается.

PR #138 merged after green CI #363. Новый пакет: регрессии обеих редакций личных ресурсов, бюджета бонусного/реакции, изменения емкости, фактического повышения уровня, отдыха, сохранения снимка после удаления источника, повторных спасбросков с успехом/провалом, автоматического провала без кубиков и сохранения истории. Chromium редактор повторного спасброска и независимой группы. Ручная локальная приемка не проводилась, CI ожидается.

CI №365 остановился на gofmt starter_personal_abilities.go; поля структур разделены и выровнены, повторный CI ожидается.

PR #139 merged after green CI #366. Новый пакет: существующие сквозные тесты всех видов/родословных проверяют расход и формулу дыхания и Orc Adrenaline Rush; тесты создания классов проверяют Bardic Inspiration, Lay on Hands, уровень 2 монаха/плута, расход и Рывок после уже пройденного движения; отдельные регрессии классового масштабирования, выдачи подклассов, запрета до приобретения. Chromium дополнен выбором класса в личной группе. Ручная локальная приемка не проводилась; CI ожидается.

CI №368 прошел форматирование, остановился на Vet из-за отсутствующего импорта action в расширенном тесте видов; импорт исправлен, повторный CI ожидается.

PR #140 merged after green CI #369 (46905287809); test and local-compose jobs succeeded, including localization, syntax, dependencies, gofmt, vet, tests/race and desktop/mobile Chromium. Merge a10f8e4664a16afeecf87ccc26af9437d0cf390f. New HB-FEATURES slice: added both-edition class creation/poison removal tests, edition and level gates, duplicate/inactive condition rejection, current CHA and consciousness/incapacitation aura tests. These new tests and browser changes have not yet been executed; CI pending. No manual local acceptance.

PR #141 intermediate CI #371 (46911412574) passed all checks for paladin slice e7be2aa. Rage slice 51386ed passed all CI #372 (46917935234). Action Surge CI #373 (46918408293) stopped at gofmt starter_item_slot.go and weapon.go; Flurry CI #374 (46918962185) stopped at gofmt starter_item_slot.go only. Fixed both in branch. Added regressions for canonical Rage uses, damage scaling, resistance/check modes, independent second Attack action and Loading, edition-specific Magic restriction, Flurry shared point and per-strike budget, Martial Arts die, conditional race saves and class/subclass gates. Final combined CI pending. No manual local acceptance.

CI №375: Docker Compose, локализация, форматирование и Vet прошли; старые тесты повышения воина до уровня 2 не передавали начальное значение нового пула Action Surge (Memory, PostgreSQL, HTTP и character). Исправлены входы тестов с сохранением строгой проверки новых балансов. Добавлена обработка снятия конечного пула Rage на уровне 20 (2014), отображение в плане, регрессии Go/JS и исключение Persistent Rage 2024 от завершения при простой недееспособности с уровня 15. Повторный CI ожидается.

CI №377 (46920634114): форматирование, Vet, Go Tests и Race Detector, Docker Compose прошли. Chromium остановился на подтверждении повышения воина: браузерный сценарий не заполнял обязательный начальный остаток нового пула Action Surge. Сценарий заполняет поле и проверяет сохраненный баланс. Повторный CI ожидается.

Внутри HB-FEATURES добавлены регрессии классовых альтернатив КД, щита, порядка 2014, мультиклассового масштаба Draconic Resilience и создания персонажей. CI нового среза ожидается; ручная приемка не проводилась.

Новый срез скорости: пороги уровней монаха, выключение щитом, комбинация классов, Roving только 2024, сохранение потраченного движения и Dash, повышение монаха до 2 уровня в тесте создания. CI ожидается.

Дополнены регрессии всех историй классов до 20 уровня с приобретением спасбросков, Jack of All Trades и Remarkable Athlete, отсутствие двойного мастерства, пассивные проверки и различия редакций. CI ожидается.

PR #141 merged after full green CI #379 (46922941482), head 0ecee3f7a741c9909e6920b822c49017fb291fdb; merge 01dc4ebc554db9e3db975c121c7e7a9424ce3785. Both test and local-compose jobs succeeded including localization, gofmt, vet, race and desktop/mobile Chromium. Follow-up fixes Rage termination when HP is set to zero manually or a life transition makes the character unconscious. Added class creation regression. New CI pending.

HB-FEATURES skill slice: хронологическая валидация новых владений и Expertise, Creator и level-up UI, HTTP decoder, общая проекция check.Rank. CI ожидается.

PR #142: коммиты 3212c2c (Rage), 06c6b73 (хронологические владения/Expertise), f42d85f (Creator/level-up RU/EN), 3114937 (Reliable Talent), 423ea00 (Sneak Attack). Добавлены тесты Go и JS: порядок/квоты выбора, отсутствие повторов, соответствие расчета листа и броска, минимальная грань с replay, критический урон Sneak Attack, промах и сброс на границе хода. На 3114937 run 46925369251 прошел локализацию, синтаксис, зависимости, gofmt, Vet и local-compose; Go Tests/Race выполняются. Итоговый CI ожидается. Ручная локальная приемка не проводилась.

CI #381 (46925369251) на 3114937 полностью пройден (Go, race, браузеры, Compose). На 423ea00 и 10c1dc6 проверки не зарегистрированы, PR #142 закрыт и сразу переоткрыт без изменений истории. Cunning Strike core 4320014 и UI/tests: проверка уровней, цен, двух эффектов, внешних подтверждений, расход до критического удвоения, нулевой остаток к6, отсутствие последствий промаха. Итоговый CI ожидается.

CI #382 (46927057981) на 10c1dc6 полностью зеленый. Последующие Cunning Strike и optional AC + подтверждение требуют итогового CI. Новые тесты: режимы tracked/untracked, подтверждение попадания/промаха с теми же кубиками, без второго расхода действия, запрет повтора, сохранение, Evasion/Uncanny Dodge и реакция. Ручная приемка не проводилась.

HB-FEATURES PR #142: Indomitable и monk save reroll, canonical pool, evidence replay, UI/API. CI ожидается; предыдущий run #384 на 5840a5e остановился на gofmt; последующий 3cd73e6 не подтвержден CI. Не сливать до зеленого head.

HB-FEATURES: monk Deflect/Slow Fall, reaction and incoming damage pipeline, manual/digital reduction journal, tests for levels, edition/type and reaction exhaustion. CI pending.

HB-FEATURES: Uncanny Metabolism canonical long-rest counter, initiative-triggered Focus/Ki/Bardic Inspiration refill, manual/digital healing journal, level/edition tests. CI pending.

CI #387 (46930853934) на 3cd73e6: Compose green, formatting only starter_weapon_view.go; выравнивание composite literal исправлено. Champion Survivor/Defy Death, Preserve Life allocation, Turn Undead; tests for thresholds and budget. Итоговый CI ожидается.

## HB-FEATURES PR #142 — проверка защитных способностей и классовых ресурсов

- На `d5c60ba` локально прошли все 38 тестов JavaScript из задания Go CI и проверка синтаксиса `classic.mjs` и `creator.mjs` (Node.js 24.22.3).
- На `3cd73e6` [CI №387](https://github.com/Abbygree11/Hero-Builder/actions/runs/46930853934) подтвердил `local-compose`; задание `test` остановилось на `gofmt`, до Vet, Go/Race и Chromium. [CI №388](https://github.com/Abbygree11/Hero-Builder/actions/runs/46932850559) на `d5c60ba` прошел Compose, форматирование и Vet. Go/Race остановился на устаревшем ожидании `TestStarterPreviewHTTP` для обычной атаки без учета ходов. Chromium был пропущен.
- Локальные Go, Docker Compose, Chromium и ручная приемка для `d5c60ba` не выполнялись.
- HTTP-регрессия теперь проверяет доступность обычной атаки без учета ходов, отсутствие расхода бюджета и изменения ревизии в предпросмотре, запрет до начала своего хода в режиме учета и доступность после его начала. Повторный полный CI ожидается.


## HB-FEATURES — возврат после полного отражения

- PR #142: успешный [CI №389](https://github.com/Abbygree11/Hero-Builder/actions/runs/46937230133) на `21f260b`, включая Go/Race, Docker Compose и Chromium. Merge `87dfc4d`.
- В новом срезе локально прошли обе редакции `TestMonkReturnUsesOneReactionAndExistingPool`, `TestMonkDefensiveReactions`, `go vet ./...`, 38 тестов JavaScript и синтаксис Classic. Общий локальный прогон остановился на `TestOIDCVerification` при локальном discovery. PostgreSQL и Chromium входят в CI. Ручная приёмка не проводилась.


## HB-FEATURES — переброс спасброска концентрации

- PR #144: успешный [CI №391](https://github.com/Abbygree11/Hero-Builder/actions/runs/46940858173), head `9b987d7`, merge `d26e49b`.
- Регрессии обеих редакций проверяют успех оригинала без расхода, успех повторного броска с сохранением эффекта, провал с завершением эффекта и журнал с обеими попытками. Полный CI нового среза ожидается. Ручная приёмка не проводилась.

## HB-FEATURES — классовые магические ресурсы

- PR #145 влит после [CI №394](https://github.com/Abbygree11/Hero-Builder/actions/runs/46945968511), включая Chromium. Merge `c2b7b91`.

- Локально прошли целевые регрессии создания/повышения уровня и применения преобразования в обеих редакциях, округления и пределов восстановления Магии договора, синтаксис Classic и 38 тестов JavaScript. Полный CI ожидается. Ручная приёмка не проводилась.

## HB-FEATURES — временные ячейки чародея

- PR #146 влит после [CI №398](https://github.com/Abbygree11/Hero-Builder/actions/runs/46949711624), head `80ba62b`, merge `54a3991`.
- Регрессии обеих редакций проверяют создание при полном запасе обычных ячеек, трату бонусного действия, восстановление из сохранённого документа, расход при применении или преобразовании, сохранение после короткого отдыха и исчезновение после продолжительного. Отдельно проверены пороги 2014/2024 и применение ячейки для Magic Initiate 2024. 38 локальных тестов JavaScript прошли. Полный CI ожидается. Ручная приёмка не проводилась.

## HB-FEATURES — Дикое возрождение друида

- PR #147 влит после повторного [CI №400](https://github.com/Abbygree11/Hero-Builder/actions/runs/46952787558), включая Chromium. Merge `920a17e`. Первый сбой произошёл до браузерного сценария при старте Chrome.
- Добавлены регрессии проекции источников ячеек, редакции/уровня, исчерпания лимита и границы хода. Локальный прогон в текущей среде не выполнялся; итоговый CI и ручная приёмка ожидаются.

- Тот же пакет: добавлены проверки полного сценария друида (создание, повышение уровня, обмен, перезагрузка, граница хода, оба отдыха), проекции и пределов Источника вдохновения барда. Локально не запускались; окончательный head требует полного CI.

## HB-FEATURES — классовые восстановления

- PR #148 влит после [CI №403](https://github.com/Abbygree11/Hero-Builder/actions/runs/46965457805), включая Chromium. Merge `4b42f8f`.
- Добавлены тесты лимитов чародейского восстановления, соответствующих ресурсов 2014/2024, отсутствия конечного пула Дикого облика на 20-м уровне 2014, передачи выбора отдыха в JS. Локальный прогон не выполнен, CI и ручная приёмка ожидаются.

- Тот же пакет: Божественная искра (два типа урона, внешнее лечение) и испепеление нежити, проверка общего Божественного канала, DC, половины урона, масштабирования, ограничения Magic action. Добавлены интеграционные сценарии создания/повышения уровня жреца и чародея, расхода, отдыха и повторного чтения. Итоговый CI ожидается, локальный прогон не выполнен.

## HB-FEATURES — комплексный пакет до Homebrew

- PR #149 влит после [CI №405](https://github.com/Abbygree11/Hero-Builder/actions/runs/46968389340), merge `8ad25a5`.
- Врождённое чародейство: регрессии класса-источника, альтернативного ресурса, активации, сохранения, окончания и отдыха. Локально не запускались; полный CI ожидается.

- Метамагия: выборы, замена 2024, пропущенная квота, преждевременная и чужая выдача, тест payload. CI итогового пакета ожидается.

- PR #150: промежуточный полный CI #411 (46973537069) успешен; более поздние изменения требуют итоговой проверки. Добавлены проверки хронологии метамагии, ее ограничений на ход, изоляции Innate Sorcery, позднего бонуса варвара, выбора Alert и проекций Fiend/Stillness. Ручная приемка не проводилась.

- PR #150: [CI #425](https://github.com/Abbygree11/Hero-Builder/actions/runs/46980241625) на d7653fc завершился успешно (test, local-compose). Для подтверждаемой мультиатаки добавлена регрессия расхода одного действия, отказа при повторе и сохранения формы; новый CI ожидается, локальный прогон и ручная приёмка не проводились.


- PR #150: CI #429 (46988077422) прошел Go/Race и Compose, упал Chromium на асинхронном закрытии диалога. CI #430 (46988721076, de145bf) и #431 (46989175768, 8cf9b6d) полностью успешны; ожидание close исправлено без удаления проверки. Добавлены регрессии выбора повышения характеристики чертой, классовых/расовых действий, пулов и эффектов. Для формул урона добавлены тесты различий редакций, типа проверки и масштабирования; CI #432 (46989897047, 994c0dc) выполняется. Локальные тесты и ручная приемка не проводились; финальный SHA должен пройти CI перед слиянием.


PR #150: CI #434 зеленый (7a70472). Подключены семь эпических даров SRD 5.2.1: минимальный уровень 19, выбор характеристики +1 до 30, Spellcasting для Spell Recall, RU/EN. Fate расходует общий пул и бросает 2d4, восстановление на инициативе и отдыхе. Night Spirit и Dimensional Travel используют подтверждаемые действия; освещение, состояние невидимости, внешние результаты, Spell Recall, Irresistible Offense и Combat Prowess пока вручную; Truesight показан описанием. Источник: SRD 5.2.1 CC BY 4.0, https://www.dndbeyond.com/srd; https://www.dndbeyond.com/sources/dnd/br-2024/feats. Добавлены регрессии, итоговый CI ожидается.


Skilled 2024 при повышении: повторяемая черта, три явных владения из навыков и конкретных инструментов SRD (из существующего каталога), проверка уже полученных владений и неизвестных ID, хранение выбора в истории уровня, RU/EN, навыки входят в расчёт проверок, инструменты в раздел владений. Происхождение Skilled при создании и выбор инструмента для броска пока отдельно; текущий уровень не выдаёт автоматический выбор. Регрессии Go/JS добавлены; CI ожидается.


Skilled из происхождения: использует тот же серверный выбор навыков/инструментов, учитывает уже полученные владения, накапливает недостающие выборы в диагностике создания. Добавлена секция в существующем экране характеристик, RU/EN для 37 конкретных инструментов. При смене источника/класса выборы очищаются, чтобы не сохранять недействительные владения. CI ожидается.


Magic Initiate 2024 при повышении: три списка SRD v4, выбор INT/WIS/CHA, двух заговоров и заклинания 1 круга, независимый ресурс каждого списка и применение обычными ячейками. Прежний источник происхождения сохраняет v3 и свой пул. Замена заклинаний новых черт при следующих уровнях и расовый ручной вариант пока не подключены. CI #435 (дары) и #436 (Skilled при повышении) зеленые; #437 остановлен на gofmt, исправление в #438. Итоговый CI новой группы ожидается; ручная приемка не проводилась.


PR #150: CI #439 зеленый. Проверки с инструментами обеих редакций используют существующий check_roll: выбор фактически освоенного инструмента из происхождения/Skilled/вора, единый proficiency (не суммируется с навыком), преимущество при совместном владении навыком и инструментом в 2024, ручное подтверждение применимости. Проверки спасбросков и инициативы не принимают инструмент. Инструмент записывается в историю как нулевой вклад с ID; без изменения действий и ресурсов. Выборы владений инструментами иных классов остаются неполными. Регрессия добавлена, CI ожидается.


Magic Initiate: на каждом следующем уровне доступна необязательная замена одного заклинания на приобретенный источник, с тем же списком и кругом. История сохраняется в шаге уровня; исходный выбор, характеристика и остаток дневного ресурса не переписываются. Происхождение проверяется прежним replay, приобретенные при повышении черты — в хронологии прогрессии; интерфейс фильтрует доступные замены. Регрессия UI добавлена, CI ожидается. Расовый вариант с несколькими одновременными источниками пока отдельно.


Human 2024 (origin v2): вместо ручной Magic Initiate три явных варианта с выбором характеристики, двух заговоров и заклинания 1 круга на этапе вида; отдельный пул и доступ v4, замена при следующих уровнях. Совпадающий список с предысторией или чертой повышения запрещен, разные списки независимы. v1 не расширяется. RU/EN, регрессии Go/JS добавлены; итоговый CI ожидается. Ручная приемка не проводилась.

CI #440 and #441 completed successfully. CI #442: JS passed, formatting and image build failed on duplicate/misordered strings imports; corrected in this commit. No manual acceptance.


PR #150, продолжение: CI #439, #440 (инструменты), #441 (замена Magic Initiate) успешны. Расовый вариант добавлен; CI #442 остановился на форматировании и дублированном импорте, #443 прошел Compose, но не gofmt. В 58dc107 упрощена проверка неповторяемых черт происхождения и прогрессии; CI #444 запущен, форматирование и JS пройдены, полный итог еще ожидается. Сверка 23 записей источников и технического кандидата STDS (180 заклинаний) записана в [source-audit.md](../project/source-audit.md) в docs/project. Новые внешние игровые пакеты не подключены. Остаток: итоговые проверки расового варианта, недостающие выборы владений классов, прочие личные механики и источники, RU/EN, ручная приемка. Homebrew не начинался.


PR #150: CI #445 (6c467f9) полностью успешен, включая test и local-compose. Общие фиксированные владения инструментами при входе в класс: друид получает набор травника только как первый класс, плут получает воровские инструменты также при мультиклассировании (2014/2024). Источник класса сохраняется в проекции владений, проверки используют фактические ID; Skilled исключает уже освоенные инструменты при создании/повышении. Конструктор читает фиксированные владения из серверного каталога. Источники правил: https://www.dndbeyond.com/sources/dnd/basic-rules-2014/classes, https://www.dndbeyond.com/sources/dnd/basic-rules-2014/customization-options, https://www.dndbeyond.com/sources/dnd/br-2024/character-classes. Добавлены Go/JS регрессии; CI нового коммита ожидается, локальные тесты и ручная приемка не выполнялись. Выборы инструментов барда/монаха, Expertise воровских инструментов 2014, другие личные особенности и внешние пакеты остаются открыты. Homebrew не начинался.


PR #150: добавлены четыре действия внешних эффектов: Intimidating Presence 2014 берсеркера с 10 уровня и отдельное продление (основное действие, без ресурса), Turn the Unholy 2014 паладина Клятвы преданности с 3 уровня и Abjure Foes 2024 паладина с 9 уровня (основное действие и общий Божественный канал; 2024 запрещено использовать дополнительное действие Action Surge). Спасброски Мудрости с СЛ от Харизмы через общий механизм; цели, ограничения и последствия подтверждает игрок, отдельной боевой модели нет. RU/EN, регрессии проекции/редакции/ресурса добавлены. Источники: https://www.dndbeyond.com/sources/dnd/basic-rules-2014/classes и https://www.dndbeyond.com/sources/dnd/br-2024/character-classes. CI нового коммита ожидается, ручная приемка не проводилась. 2024 Intimidating Presence с отдельным восстановлением через Rage пока не подключено; остальные пробелы HB-FEATURES/HB-CONTENT не закрыты.


PR #150, HB-CONTENT: первичная лицензия STDS подтверждена авторской публикацией и закрепленным Document.json Open5e: CC BY 4.0, Ben Somers / somanyrobots, Omega Ankh; отдельно указан Kibbles' Casting Compendium 2.0. Сверка состава и версии еще необходима: 177 переработок в заявлении автора v15.0 и 180 определений в Open5e не доказывают идентичность наборов. Решение: пакет 2014 только с явным включением, без неявной замены SRD; сохранить обе атрибуции, ссылку на лицензию, исходную ревизию и обозначения изменений. Игровое подключение и перевод еще не выполнены. Подробности в source-audit.md. На момент проверки CI #446: Compose и тесты/race пройдены, Chromium выполняется; #447: Compose пройден, тесты/race выполняются. Ручная приемка не проводилась.


PR #150: CI #448 (c482368) полностью успешен. Пользователь уточнил: финальная ручная приемка только после Homebrew и остальных обязательных функциональных пакетов; Homebrew выполнять за одно-два, максимум три крупных обращения. Текущий HB-FEATURES/HB-CONTENT остается незавершенным, Homebrew не начинался. Изменение только документации; новый CI ожидается.


PR #150, HB-FEATURES: серверное ядро выбираемых владений инструментами барда (3 при первом классе, 1 при мультиклассировании) и монаха (1 ремесленный/музыкальный инструмент при первом классе) 2014/2024. Выбор сохраняется на уровне получения, проверяется по каталогу и проецируется в лист и проверки, исключается из последующих Skilled. Диагностика недостающего выбора и Go-регрессии добавлены; UI и обязательность завершения выбора еще предстоит подключить. CI нового коммита ожидается, ручная приемка не выполнялась.


PR #150, HB-FEATURES: серверный каталог вариантов владений подключен к RU/EN конструктору и форме повышения уровня. Выбор сохраняется в toolGrants, учитывается в Skilled; комплект монаха 2024 A использует выбранное владение и отвергает несовпадающий ID. Применение выбора и проекция уже доступны; обязательные серверные проверки завершенности и совместимость тестовых сценариев остаются следующим срезом. CI ожидается, ручная приемка не проводилась.


PR #150, HB-FEATURES: обязательность выбора классовых инструментов теперь проверяется на сервере при создании, загрузке игровой версии, предпросмотре и применении повышения уровня. Добавлены проверки сохранения и повторной загрузки для барда/монаха, JS-регрессии выбора; существующие тестовые сценарии выбора обновлены. Макет листа не изменен. CI новых коммитов ожидается, ручная приемка не проводилась. Необходимо проверить полный CI и отдельно закончить Expertise 2014 для воровских инструментов, остальные личные механики и внешние пакеты.


PR #150, HB-FEATURES: серверный выбор Expertise воровских инструментов для плута 2014 на уровнях получения Expertise использует общий лимит с навыками; хранится отдельно от ID навыка, не суммирует бонус мастерства с другим владением, проверяет редакцию, класс, владение и повтор. Проекция trainedTools отмечает Expertise; расчет броска использует удвоенный PB. Добавлены Go-регрессии. UI выбора и метки еще не подключены. CI ожидается.


PR #150, HB-FEATURES: Expertise воровских инструментов плута 2014 подключено к конструктору, повышению и диалогу броска. Выбор делит лимит с навыками, после приобретения не предлагается снова; UI использует существующие RU/EN термины. Go/JS регрессии, повторная загрузка и тест броска добавлены. CI ожидается, ручная приемка не проводилась.


PR #150, HB-FEATURES: берсеркер 2024 с 14 уровня получает Intimidating Presence, отдельное одно применение с полным восстановлением после Long Rest, бонусное действие и СЛ от Силы, спасбросок Мудрости. После расхода доступно восстановление за одно применение существующего пула Rage без действия и без активации ярости; повторное восстановление полного пула недоступно. Внешние цели и повторные спасброски подтверждает игрок. RU/EN, регрессии проекции. Источник: https://www.dndbeyond.com/sources/dnd/br-2024/character-classes. CI нового коммита ожидается, ручная приемка не проводилась.


PR #150, HB-FEATURES: Self-Restoration монаха 2024 с 10 уровня подключено к атомарной команде завершения собственного отслеживаемого хода: игрок выбирает не более одного активного состояния charmed/frightened/poisoned, либо пропускает выбор. Без действия и расхода Focus, с обычным событием ConditionEnded для эффектов. Сервер проверяет редакцию, уровень, состояние и принадлежность хода, опция входит в хэш операции. RU/EN, регрессии гейтов и отказа чужому классу. В неотслеживаемом режиме и для внешнего голода/жажды сохраняется ручное подтверждение. Источник: https://www.dndbeyond.com/sources/dnd/br-2024/character-classes. CI ожидается.


PR #150, HB-FEATURES: Primal Knowledge варвара 2024 с 3 уровня добавляет выбор одного классового навыка и опциональную проверку пяти допустимых навыков через Силу во время Rage. Сервер пересчитывает эффективную характеристику, владение/Expertise и применимые числовые модификаторы, затем обычные эффекты и режим броска. У Mindless Rage 2024 вход в ярость завершает charmed/frightened; 2014 сохраняет хранимые состояния для ручного разрешения при выходе. Поправлен расчет исходного владения зверя при альтернативной характеристике. RU/EN, регрессии. Источник: https://www.dndbeyond.com/sources/dnd/br-2024/character-classes. CI ожидается, ручная приемка не выполнялась.


PR #150: CI #455 (2f810fc) и #456 (6b9f0dd) полностью успешны, включая Go/race, Chromium desktop/mobile, Compose. Порядок импортов нового Primal Knowledge теста приведен к gofmt до финального CI; проверка этой механики пока не подтверждена.


PR #150, HB-CONTENT: из закрепленного Open5e Spell.json создан отдельный исполняемый каталог stds-spells/v1 с 180 определениями (2014), уникальные ID stds-*, уровни, классы, школы, компоненты, дальность, время, длительность/концентрация/ритуал. Отдельная opt-in коллекция srd-stds-spells/v1 объединяет неизмененный SRD v4 и STDS без замены. Attack/save и формулы не импортированы без проверки; все внешние эффекты пока ручные. Атрибуция docs/licenses/stds.md, регрессии изоляции, независимости данных и количества. Это ядро каталога: выбор источника в персонаже, подключение всех путей выбора/применения и RU/EN остаются отдельным срезом. CI ожидается.


PR #150, HB-CONTENT: добавлен явный сохраненный набор spellPackages (пока stds-spells/v1 только 2014, пустой набор по умолчанию). Единая проверка набора для обычных классов, волшебника, повышения/мультикласса и подготовки после отдыха. При выключенном наборе нельзя получить supplemental ID через клиентскую подмену каталога. Применение использует существующие режимы и ячейки; канонические определения и lifecycle разрешаются с учетом пакета и отдельного SourceID, лист сохраняет исходный каталог каждого заклинания. Свитки пока SRD-only. UI выбора и полная проверка сквозного сценария/переводы следующим срезом. CI ожидается.


PR #150, HB-CONTENT: в существующем экране класса добавлен необязательный явный выбор STDS, доступен только 2014 и сохраняется даже для немагических стартовых классов перед будущим мультиклассированием. Отдельная серверная проекция spellPackages содержит 41 низкоуровневое определение; при выключении удаляются только выборы из выключенного источника. Префикс STDS показывается у заклинаний в конструкторе, листе и формах развития/подготовки. RU/EN предупреждение о ручных эффектах. Нового ключевого экрана нет. Переводы имен и сквозные тесты еще отдельно. CI ожидается.


PR #150, HB-CONTENT: STDS 180 записей имеют RU/EN имена (самостоятельный перевод), исходные лицензированные EN описания и текст повышения круга доступны в листе офлайн с атрибуцией и явной маркировкой английского текста. RU описания и числовые формулы пока НЕ завершены; ручное разрешение всех 180 сохраняется. Добавлены тесты покрытия переводов, явного opt-in в конструкторе, отказа для 2024/неизвестных и дублированных пакетов, ежедневной подготовки обычного класса, применения волшебником с расходом действия/ячейки и концентрацией, сохранения/перезагрузки и завершения без возврата ячейки. Свитки, происхождение и другие специальные источники остаются SRD-only. CI #458–460 полностью успешны; #461 остановился на дублированной переменной JS, исправлено в 7660d90; #462 прошел Compose, JS, синтаксис, gofmt и vet, тесты/race еще выполняются. Итоговый CI новой группы ожидается. Homebrew не начинался; ручная приемка не проводилась.


PR #150: CI #462 и #463 не прошли два старых интеграционных теста CreatorMemory/CreatorPostgres: ожидалось ровно одно описание источника, теперь 2014 имеет второй, необязательный STDS. Исправлена проверка с сохранением требований к SRD, добавлена проверка атрибуции отдельного пакета и отсутствия в 2024. Compose был зеленым; новый полный CI ожидается.


PR #150, HB-CONTENT: 29 STDS заклинаний получили проверенные по исходному тексту числовые preview урона (включая двухкомпонентный Stinging Insects), масштабирование по кругу/общему уровню, атаки и СЛ; еще 13 получили проверенные характеристики спасбросков без выдуманной формулы. Все сохраняют ручное разрешение целей, дополнительных состояний, повторных эффектов и зависимого лечения. Draining Bolt оставлен ручным из-за противоречия 1d8/2d6 в исходном масштабировании; условные и случайные формулы не угаданы. STDS v1 еще в невыпущенном PR, уточнена реализация до первой поставки без смены закрепленного источника; SRD неизменен. Регрессии масштабирования, изоляции и ручного fallback. CI ожидается.


PR #150, HB-CONTENT: полный самостоятельный RU перевод правил всех 41 заклинаний STDS уровней 0–1 (включая текст повышения круга там, где он есть). Оригинальный EN текст сохранен. Лист выбирает точные ключи перевода описания и higher-level по редакции/каталогу/версии/ID; непереведенные уровни 2–9 (139 определений) явно показывают оригинал EN, без маскировки fallback и без изменения механики. Draining Bolt отмечает противоречие исходника. Добавлены проверки покрытия и локализации. CI ожидается.


PR #150: CI #464 полностью успешен, включая Chromium и Go/race; исправление двух тестов метаданных источника подтверждено. CI #465 остановлен на gofmt в catalog_stds_test.go; поля тестовой таблицы приведены к стандартной раскладке. CI после исправления и RU-переводов ожидается. Ручная приемка не выполнялась.


PR #150: #466 и #467 остановлены на gofmt в catalog_stds_test.go. Устранены оставшиеся пробелы в конкатенации строк аргумента lookup (проверено на локальном gofmt 1.23.2 для аналогичного фрагмента); полный CI ожидается.


PR #150, HB-CONTENT: полный RU перевод всех 32 заклинаний STDS 2-го круга, включая усиления и блок характеристик звериного духа. Итого 73/180 описаний, 107 остаются EN. Покрытие теста расширено до 2-го круга; механики не изменены. CI ожидается.


PR #150, HB-CONTENT: добавлены 14 проверенных числовых preview STDS (13 урона, 1 лечения Wellspring), в том числе раздельные компоненты Hailstorm и формулы повторных срабатываний. Дополнительно 4 характеристики спасбросков без числовой формулы. Всего 43 числовых preview, 17 только СЛ. SheetSpell передает характеристику спасброска; RU/EN лист различает начальное попадание, периодический урон, половину при успехе/промахе, лечение за отдельное использование. Это не автоматическое разрешение внешних целей или создание повторного действия, результат подтверждает игрок. Тесты upcast, двух компонентов и лечения. JS тест обновлен с учетом переведенного Adaptation и непереведенного Fireblast. CI #468 gofmt/vet прошли, race выполнялся на момент записи. Итоговый CI ожидается.


PR #150, HB-CONTENT: в существующий lifecycle добавлены изменения длительности/концентрации от круга STDS Animal Ally, Captivate, Circle of Protection и Sky Omen, включая переключение на concentration и until dispelled. Befriend Beast получает гарантированную длительность 24 часа от 2 круга; вариант дополнительного продления вместо дополнительных целей от 3 круга еще разрешается вручную, автоматический таймер отражает только базовые 24 часа. Тесты источника, round-trip и длительности; внешние цели не моделируются. CI ожидается.


PR #150: CI #468 полностью успешен, включая Chromium; #469 остановлен на старом JS ожидании английского fallback для теперь переведенного Adaptation, исправлено в a2dbcb8 (новый непереведенный пример Fireblast). #470 прошел Compose, JS, gofmt и vet, race ожидается. #471 остановлен на gofmt новой таблицы lifecycle; конкатенации исправлены согласно локальному gofmt. Новый CI ожидается.


PR #150, HB-CONTENT: CI #472 на 303e042 полностью успешен. Добавлен самостоятельный RU перевод всех 32 заклинаний STDS 3-го круга, включая усиления, шаблоны нежити и блоки характеристик призываемых существ. Всего 105/180 описаний, остаются 75 (4–9 круги); оригинальный EN сохранен. Не исправляли числовые неоднозначности оригинала (Life Drain, Greater Reanimation) при переводе. Расширены Go/JS проверки точного перевода и fallback. Механики не изменены. CI нового коммита ожидается, ручная приемка не проводилась.


PR #150, HB-CONTENT: Alter Weather отслеживает 8/24 часа и 7 дней (концентрация) при ячейках 7/8/9. Injunction отслеживает 365 игровых дней для ячеек 7–8 (договоренность о длине игрового года в отсутствие календаря) и ручное прекращение для 9-го круга; допустимые способы снятия проверяются игроком по исходному тексту. Form of Fire и Form of Ice автоматически применяют личный иммунитет к огню/холоду без флага self, через существующие типизированные защиты; концентрация, замена формы, истечение, сохранение и получение урона используют общий механизм. Прочие свойства форм, повторные действия, урон внешним целям и особые бонусы пока ручные. Добавлены Go-регрессии длительности, сохранения, иммунитета, замены концентрации и истечения. CI ожидается, ручная приемка не проводилась.


PR #150, HB-CONTENT: полный самостоятельный RU перевод всех 15 заклинаний STDS 4-го круга, включая усиления и блок характеристик духа голема. Всего 120/180 описаний, остаются 60 (5–9 круги); исходные EN тексты и механики не изменены. Go/JS регрессии полноты, формул в тексте и fallback. CI ожидается, ручная приемка не проводилась.


PR #150: CI #473–475 не прошли Go localization: TestResourceParity и TestPinnedCatalogNameCoverage. При добавлении RU правил кругов 3–4 пропущены 79 соответствующих ключей EN ресурса (оригинал присутствовал в каталоге, но не в парном JSON). Восстановлены точные EN значения из закрепленных определений STDS без изменения текста, ключи EN/RU совпадают; тесты не ослаблены. Compose проходил. CI исправления ожидается.


PR #150, HB-CONTENT: полный самостоятельный RU перевод 25 заклинаний STDS 5-го круга, включая усиления, характеристики оживленных предметов и нежити. Итого 145/180 описаний, остаются 35 (6–9 круги). В тот же коммит добавлены точные EN ключи из закрепленного каталога; перед коммитом проверены паритет ключей и параметров, Go/JS регрессии расширены. Механики не изменены. CI ожидается.


PR #150, HB-CONTENT: полный самостоятельный RU перевод 17 заклинаний STDS 6-го круга, включая шкалы погоды, элементальные формы и усиления. Итого 162/180 описаний, остаются 18 (7–9 круги). EN ключи добавлены одновременно из исходного каталога, паритет ключей и параметров проверен до коммита, Go/JS регрессии расширены. Механики не изменены. CI ожидается.


PR #150, HB-CONTENT: добавлены самостоятельные RU переводы последних 18 заклинаний STDS 7–9 кругов. Все 180 определений имеют RU/EN имена, описания и текст усиления при наличии в закрепленном оригинале. Перед коммитом проверены точное совпадение всех EN текстов с исходником, паритет ключей и параметров, непустые RU значения для всех 180. Go проверка полноты больше не ограничена кругом, JS проверяет высокий круг и отсутствующий ключ. Механики не изменены; локализация других каталогов и автоматизация STDS остаются отдельными задачами. CI ожидается.


PR #150, HB-CONTENT: добавлены 8 числовых preview (итого 51) и 14 характеристик спасброска без числовой формулы (итого 31). Пять элементальных форм показывают формулу отдельного действия, Glacial Orbs — отдельное использование, Phantasmal Nightmares и Whirlpool — повторный эффект (дополнительный 1d8 в существующем водоеме остается ручным). Corrosive Burst и Mass Freeze разделяют начальный и повторный урон; Drink Life и Rain of Fire маркированы как эффекты за срабатывание. RU/EN метки, Go регрессии. Все это preview, не автоматический расход повторных действий, не нанесение урона внешним целям. CI ожидается.


PR #150, HB-CONTENT: Deflect подключен как обязательный личный эффект реакции, с бонусом КД +5 до 21 и ростом бонуса и потолка на 1 за каждые два круга выше 1-го. Общий чистый расчет armor.Result.WithCappedBonus применяется после других бонусов, включая природный доспех, и не снижает уже более высокий КД. Отдельный SourceID хранит круг, стабильный ID заменяет предыдущую копию, эффект завершается при начале следующего собственного хода либо при явном продвижении времени на раунд. Иммунитет к Magic Missile подключен к существующей защите. Регрессии: предел, расход реакции/ячейки, повышение круга, сохранение, истечение. CI ожидается. Внешнее попадание подтверждает игрок; ручная приемка не проводилась.


PR #150: CI #476–478 полностью успешны (исправление паритета и переводы до 6-го круга). Конкатенации и вложенное арифметическое выражение Deflect приведены к выводу локального gofmt для аналогичного фрагмента. Полная локальная сборка не выполнялась. Новый CI ожидается.
