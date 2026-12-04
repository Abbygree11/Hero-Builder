# Подтверждаемые действия каталога

Один существующий серверный контракт CatalogAbilityUse: разрешение приобретения по классовому уровню/подклассу или каноническому пулу происхождения, расход типа действия и ресурса, необязательный бросок, личный временный модификатор. Не создавать внешний combat state. Источники: SRD 5.1/5.2.1, CC BY 4.0, https://www.dndbeyond.com/srd; правила классов 2024 https://www.dndbeyond.com/sources/dnd/br-2024/character-classes и происхождения https://www.dndbeyond.com/sources/dnd/br-2024/character-origins. Личные состояния, не покрытые общими свойствами, и внешние условия подтверждаются игроком; в частности, полет/изменение размера пока вручную. Stunning Strike 2024 расходует 1 Focus Point и блокируется после первого применения в каждом известном отслеживаемом ходу (своем или чужом); вне известного хода соблюдение лимита подтверждает игрок. В 2014 ограничение раз за ход отсутствует. Попадание и результат спасброска остаются внешним подтверждением. Большая форма использует общий десятиминутный эффект +10 walking_speed и преимущество STR checks, не отдельную систему трансформации. Добавлены тесты проекции и ресурсов, локально не запускались.

### Persistent Rage (2024)

С уровня варвара 15 появляется отдельный ресурс `class:barbarian:persistent-rage` (1 применение, полный возврат только на продолжительном отдыхе). В контексте броска инициативы игрок может явно выбрать восстановление всех применений существующего пула Rage; сервер проверяет профиль, классовый уровень, доступность ресурса и емкость Rage. Выбор атомарен с записью броска, не активирует Rage и не тратит действие. В 2014 такой ресурс отсутствует. Начиная с 15 уровня активная ярость 2024 сохраняется до 10 минут без продлений (ранее реализовано), но прекращается при потере сознания или надевании тяжелой брони. Источник: [2024 Barbarian](https://www.dndbeyond.com/classes/2190875-barbarian).

### Danger Sense

2014: при спасброске Ловкости игрок подтверждает видимую угрозу; сервер разрешает преимущество с уровня варвара 2, если нет ослепления, глухоты или недееспособности. 2024: подтверждение видимости не требуется, преимущество действует без ослепления/глухоты как ограничений, но не при недееспособности. Автоматический провал сохраняет приоритет; преимущество и помеха разрешаются общим движком. Не требуется хранить противника или ловушку. Источники: [2014 Basic Rules](https://www.dndbeyond.com/sources/dnd/basic-rules-2014/classes), [2024 Barbarian](https://www.dndbeyond.com/classes/2190875-barbarian).

### Relentless Rage

Варвар 11+: по выбору игрока при нефатальном падении с положительных HP до нуля в активной Rage применяется обычный спасбросок CON до завершения транзакции урона. Сл 10, затем +5 за каждую попытку независимо от успеха; оба отдыха сбрасывают Сл. Успех оставляет 1 HP (2014) или 2 × уровень варвара с ограничением максимума HP (2024). Если выбраны обе защитные способности, Relentless Endurance расходуется только при провале Relentless Rage; не отменяет мгновенную смерть. История сохраняет Сл и результат, опциональный переброс разрешается внутри того же перехода. Источники: [2014 Basic Rules](https://www.dndbeyond.com/sources/dnd/basic-rules-2014/classes), [2024 Basic Rules](https://www.dndbeyond.com/sources/dnd/br-2024/character-classes).

### Instinctive Pounce (2024)

С уровня варвара 7 в диалоге входа в Rage доступно необязательное подтверждение пройденного расстояния. Верхний предел — половина текущей эффективной скорости, с учетом собственных бонусов и ограничений. Перемещение происходит внутри того же бонусного действия, не пополняет обычный запас движения и не переносится на последующие ходы. Маршрут, местность и положение внешних существ подтверждает игрок; история сохраняет фактическое заявленное расстояние. Источник: [2024 Basic Rules](https://www.dndbeyond.com/sources/dnd/br-2024/character-classes).

### Weapon Mastery 2024: классовое происхождение

Выбор хранится в истории получения уровня с идентификатором класса. Варвар получает 2/3/4 выбора на уровнях 1/4/10 (только виды простого и воинского оружия ближнего боя); воин 3/4/5/6 на уровнях 1/4/10/16; паладин, следопыт и плут по два на 1 уровне среди оружия, которым персонаж владеет. Движок проверяет доступность по текущим классовым proficiency grants, независимо от владения экземпляром оружия. Список для атаки — объединение классовых выборов, но квоты и замены независимы. Замена одного совпадающего выбора не убирает мастерство, полученное другим классом. На подтвержденном продолжительном отдыхе воин/варвар могут изменить по одному выбору, паладин/следопыт/плут — по два. Все замены проверяются относительно исходного состояния и записываются атомарно вместе с отдыхом; прежние записи истории атак не пересчитываются. Источник: [2024 Basic Rules, Character Classes](https://www.dndbeyond.com/sources/dnd/br-2024/character-classes), SRD 5.2.1.

### Frenzy 2024

Общее личное право на дополнительный урон вооруженной или безоружной атакой Силой: Reckless Attack во время Rage, первое попадание в свой ход, число d6 равно бонусу Rage Damage, тип урона совпадает с основным. Промах не расходует право; критическое попадание удваивает кости. При неизвестном КД урон условный до подтверждения попадания, новая атака не может повторно использовать ожидающее право. Без отслеживания ходов игрок явно подтверждает применимость Frenzy и Reckless Attack к броску; движок не выдумывает историю внешнего хода. Источник: SRD 5.2.1, Barbarian / Path of the Berserker. Эффекты на внешнюю цель остаются ручными.

### Brutal Strike 2024

Порог 9 уровня варвара, улучшения 13/17. Один добровольно выбранный STR attack в собственный ход при Reckless Attack, без помехи, теряет преимущество до броска; попытка (даже промах) расходует право на ход. При попадании добавляется 1d10 (2d10 с 17), с типом основного урона; на критическом попадании удваиваются кости. До 17 выбирается один эффект, после 17 до двух разных. Forceful/Hamstring с 9, Staggering/Sundering с 13. История сохраняет выбор и фактические броски; эффекты выводятся как указания для внешней цели только после попадания или ручного подтверждения. Дополнительное перемещение Forceful подтверждается за столом без расхода обычного запаса; автоматического перемещения нет. Совместимо с Frenzy, Sneak Attack проверяется после отказа от преимущества. Источник: SRD 5.2.1, Barbarian / Brutal Strike.

## Frenzy 2014

Отдельный выбор legacyFrenzy при активации Rage берсеркером уровня 3+, тот же расход Rage. Сохраняются флаг и последовательность хода активации. Бонусная melee-атака оружием (legacyFrenzyAttack) или безоружный удар расходует обычное бонусное действие, а не действие Attack; в tracked режиме запрещена в ход активации. В untracked режиме очередность подтверждает игрок. При завершении Rage флаг снимается и один раз увеличивается истощение через общий переход; при отдыхе это происходит до восстановления. Шестой уровень использует общую терминальную очистку. Правила 2024 не меняются.

### Rage 2014: досрочное завершение

В tracked режиме завершение собственного хода при Rage до 15-го уровня требует подтверждения rageActivity: атака враждебного существа или полученный урон с прошлого хода. Без подтверждения Rage заканчивается, включая последствия Frenzy. Нельзя начать новый ход, пропустив этот переход. Persistent Rage с 15 уровня отменяет эту проверку, но не минутный предел, добровольное прекращение и потерю сознания. В untracked режиме окончание по внешним обстоятельствам подтверждает игрок через существующее управление эффектами. Не создается модель противников или общего боя.

Mindless Rage 2014 сохраняет существующее charmed/frightened в сыром состоянии и подавляет его на время Rage через типизированные свойства иммунитета; лист отмечает suppressedConditions. После окончания эффект снова действует, если игрок не снял его раньше. Версия 2024 по-прежнему завершает состояния при входе в Rage. При long rest, начинающемся во время Frenzy, Classic предлагает подтверждение еды/воды даже при исходном нулевом истощении.

### Варвар: личные атаки и завершение Rage

Retaliation (2014: Berserker 14; 2024: Berserker 10) доступна как ручной расход реакции либо как выбор retaliation в обычном предпросмотре оружия и подтверждении атаки, либо как отдельный безоружный удар. Оружейный путь требует melee и дистанцию до 5 футов, использует общий resolver и одну реакцию; не расходует Attack или бонусное действие, запрещает совмещать с Light/Nick/Frenzy. Игрок подтверждает полученный от цели урон; принадлежность врага не моделируется. Для добровольного окончания Rage 2014 добавлено отдельное бонусное действие, а существующее ручное снятие эффекта означает подтвержденное внешнее окончание/коррекцию. Feral Instinct 2014: преимущество инициативы с 7 уровня, правило внезапности показано RU/EN в диалоге инициативы и Rage, внешний факт внезапности/порядка первого хода подтверждает ведущий. У отслеживаемой Rage с триггером конца хода нельзя заменить бюджет, не завершив этот ход. Не вводятся сущности боя, инициативный список или VTT.

### Воин 2024: Tactical Mind, Tactical Shift, Studied Attacks и крит без оружия

Tactical Mind добавляет 1d10 к последней проваленной обычной проверке характеристики/навыка по подтвержденной СЛ, сохраняет исходные кости и списывает применение Second Wind только при успехе. Tactical Shift добавляет подтвержденное перемещение до половины действующей скорости в той же транзакции Second Wind, без расхода обычного запаса перемещения. Studied Attacks с 13 уровня: явный контекст следующей атаки по той же цели после промаха в пределах срока; сервер дает преимущество оружейным и личным атакам, изолирует редакции, сохраняет выбор в истории. Цель и срок подтверждает игрок, без реестра противников. Unarmed Strike Чемпиона 2024 использует порог критов 19 с 3 уровня и 18 с 15 уровня, не распространяя его на обычные заклинания/произвольные способности. Источник: https://www.dndbeyond.com/sources/dnd/br-2024/character-classes.

### Heroic Warrior и Heroic Inspiration 2024

Общее личное состояние Heroic Inspiration хранит только наличие одного вдохновения. Champion 10+ получает его при начале своего отслеживаемого хода, без накопления и без расхода действия. В ручном режиме начало хода/внешнюю награду подтверждает игрок; существующее вдохновение не дублируется. Последний обычный бросок можно перебросить по одной выбранной кости (d20 или конкретная кость терма), сохранив все другие грани и исходную историю, с обязательной заменой результата и расходом вдохновения. Уже проведенные атаки, изменения HP и иные транзакции не переписываются: для них подтверждается внешний переброс до проведения операции и вводятся итоговые грани. 2014 не получает это состояние. Источник: SRD 5.2.1, CC BY 4.0.

### Remarkable Athlete

2014: бонус к неподготовленным STR/DEX/CON checks уже рассчитывается, дополнительное расстояние прыжка в длину с разбега показывается отдельно как STR modifier. 2024: преимущество инициативы и Athletics сохраняется; после собственного критического попадания из оружейного/личного resolver сохраняется одно подтверждение перемещения до половины эффективной скорости без провоцирования атак, без расхода обычного бюджета. Повторный расход, другой бросок атаки, смена хода/режима и отдых удаляют старое подтверждение. Внешние атаки и маршрут разрешаются за столом.

Action Surge в ручном режиме списывает канонический ресурс после подтверждения дополнительного действия за столом; в tracked режиме выделяет дополнительное действие только один раз за свой ход. Ограничение действия Magic 2024 проверяется существующим action ledger; при ручном режиме соблюдение вида и лимита подтверждает игрок.

### Empowered Strikes (2024)

С уровня монаха 6 обычный безоружный удар, удары Martial Arts и отдельные удары Flurry имеют вариант с силовым уроном вместо дробящего. Вариант разрешается сервером из профиля и классового уровня, использует те же затраты действия, лимит Flurry, правила экипировки и формулу броска. Выбор сохраняется в идентификаторе каталожного действия и типе урона истории. В 2014 силовой вариант не предоставляется. Источник: SRD 5.2.1 / Monk, Empowered Strikes.

### Body and Mind (2024)

На классовом уровне монаха 20 постоянный источник прогрессии дает +4 Ловкости и Мудрости с пределом 25 для каждого свойства. Он воспроизводится из истории уровней, не записывается вторым изменением базовых характеристик и не зависит от временных бонусов экипировки. В редакции 2014 источник отсутствует.

### Monk: high-level personal actions

Fleet Step (2024 Open Hand 11+) follows a different bonus action and shares the normal Step of the Wind turn marker; the free and paid versions grant Dash without a second bonus action. Empty Body (2014, monk 18+) spends four Ki and an action, grants invisibility and all non-Force resistances for 60 game seconds. Superior Defense (2024, monk 18+) spends three Focus Points at the start of the turn, grants the same resistances (not invisibility), and ends on incapacitation or after 60 game seconds. Untracked use relies on the table's timing confirmation. The 2014 self-only Astral Projection option spends eight Ki outside tracked combat; casting and the external planar state remain table-confirmed.

Open Hand Technique consumes one opportunity per recent Flurry hit in a tracked turn (unknown target AC remains explicitly table-confirmed). The target's movement, prone condition, and reaction restrictions are external. Quivering Palm uses one persisted personal vibration marker with duration in game seconds equal to Monk level in days, no external creature object. Marking spends 3 Ki or 4 Focus Points; ending it consumes an action or, in 2024, an attack. 2014 failed saves reduce the external target to zero HP, successful saves roll 10d10 Necrotic; 2024 rolls 10d12 Force with half on success. A marker can be harmlessly dismissed. The target and external saving throw are confirmed at the table.

2014 Ki-Empowered Strikes mark personal unarmed attacks and damage history as magical starting at Monk 6; the external target determines resistance or immunity. 2014 Tranquility starts automatically on a completed long rest at Open Hand 11+, projects the Wisdom save DC, ends on known weapon and catalog/custom attacks or explicit confirmation of hostile external spell/damage, and refreshes on the next long rest. No new spell slot, resource, or enemy state is stored.

### Monk: final personal acceptance (2014/2024)

Martial Arts eligible weapons allow native die, Martial Arts die, or automatic larger die; the server checks equipment, edition and class level. Legacy bonus Martial Arts requires a qualifying Attack action with an unarmed strike or monk weapon; a grapple alone does not qualify. Legacy grapple/shove consumes an attack and resolves Athletics in the same transaction. Modern grapple/shove computes STR/DEX DC, accepts target STR/DEX save confirmation, deals no damage, and shares the normal attack, bonus or Flurry budget. Patient Defense persists Dodge and Dexterity save advantage until the next own turn (six game seconds in manual mode), ending early on incapacitation or zero speed. Heightened Focus resolves temporary HP. Target size, free hand, contest result, jump geometry, opportunity attacks and ally movement remain table-confirmed. The personal matrix distinguishes 37 implemented personal rows and 3 external reference-only rows; it does not claim encounter simulation.
