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
