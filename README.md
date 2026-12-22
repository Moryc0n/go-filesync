# go-filesync

`go-filesync` -- консольная утилита на Go для сравнения папок, синхронизации файлов и хранения их неизменяемых версий.

Версию можно применить к папке позже, в том числе вернуть старое состояние. Для обмена версиями между компьютерами есть загрузка по SSH.

## 2 сценария работы локально

`go-filesync` можно использовать как набор отдельных шагов (для большего контроля) или сразу сохранить состояние папки как версию. Выбирай путь под задачу -- для создания версии отдельно запускать `scan` не нужно. Оба сценария рассмотрим далее:

### 1. Работать поэтапно

Первый сценарий: перед созданием новой версии хочется увидеть, какие из них изменились (в том числе удобно отслеживать работу ИИ агентов на пк). Можно отдать папку на растерзание агенту и после его работы проверить её через json, чтобы тот, кто продолжает работу, понимал где до него были изменения -- для этого есть отдельная функция scan:

```powershell
filesync scan . --json > ..\before.json
# редактирование файлов
filesync scan . --json > ..\after.json
```

По манифестам до и после считается разница:

```powershell
filesync diff ..\before.json ..\after.json
```

# Дополнительно: привести папку target к состоянию source
Для синхронизации двух папок можно отдельно посмотреть план и применить его:

```powershell
filesync sync <target> <source> --preview
filesync sync <target> <source> --apply
```

Тут `<target>` и `<source>` -- пути к папкам. source -- откуда берём изменения, target -- папка, которую надо привести к виду source.

### 2. Создать версию одной командой

Если нужно просто зафиксировать текущее состояние папки, перейди в неё и выполни:

```powershell
filesync version create .
```

Команда сама сканирует папку, собирает snapshot и сохраняет версию вместе с объектами в `.filesync`. Она печатает hash версии; отдельный вызов `filesync scan` перед этим не требуется. Дальше версию можно посмотреть, найти в списке или применить -- команды описаны ниже.

## Возможности проекта

- сканировать папку и строить JSON-манифест;
- сравнивать два манифеста (скана состояний до и после);
- показывать план синхронизации и выполнять его;
- создавать, просматривать и применять версии папки;
- скачивать опубликованную версию с другого компьютера по SSH.

## Установка

1. Открой [релизы](https://github.com/Moryc0n/go-filesync/releases/latest);
2. Выбери архив и распакуй куда-либо;
3. Добавь в `PATH` по желанию.

Добавить в `PATH`:

# windows
`Win + R` → `sysdm.cpl` → «Дополнительно» → «Переменные среды» → `Path` → «Изменить» → «Создать» → путь к папке с `filesync.exe` → «ОК». Открой терминал заново.

# mac
macOS (`zsh`): Терминал → `echo 'export PATH="$PATH:/путь/к/папке"' >> ~/.zshrc` → `source ~/.zshrc`.

# linux
Linux (`bash`): Терминал → `echo 'export PATH="$PATH:/путь/к/папке"' >> ~/.bashrc` → `source ~/.bashrc`.

## Быстрый старт

Перейди в папку, историю которой хочешь хранить. Создай версию:

```powershell
filesync version create .
```

Версия хранится по полному hash-у, а команда выведет первые 8 символов. Их можно использовать вместо полного hash-а во всех командах, где выбирается существующая версия: `show`, `apply`, `fetch`, `sync peer` и `transfer`. `filesync version show . <hash>` покажет обе формы. Если первые 8 символов совпали у нескольких версий, `list` покажет полные hash-и для выбора.

Измени файлы и создай ещё одну версию:

```powershell
filesync version create .
filesync version list .
```

Перед применением проверь план:

```powershell
filesync version apply <hash> . --preview
```

Если план подходит, флаг --apply в руки:

```powershell
filesync version apply <hash> . --apply
```

По умолчанию команда добавляет или обновляет файлы из версии, но не удаляет остальные файлы в папке. Если нужно привести папку точно к выбранной версии, добавь `--delete`:

```powershell
filesync version apply <hash> . --apply --delete
```

Внимание: `--delete` удалит из папки файлы, которых нет в выбранной версии. Без флага удаляться файлы не будут. Это решение принято, чтобы пользователь не мог сгоряча удалить файлы. Теоретически это можно заменить на предупреждение вида "вы точно хотите удалить ..." в консоли.

При успешном применении программа сохраняет текущее состояние как rollback-версию и печатает её hash. Чтобы вернуться к состоянию до применения, примени этот hash.

## Как хранятся версии

Внутри папки находится служебный каталог `.filesync`:

```text
project/
├── .filesync/
│   ├── objects/    содержимое файлов по SHA-256
│   └── versions/   JSON snapshot-ы
└── ...             обычные файлы проекта
```

Snapshot содержит список относительных путей, размеры и SHA-256 файлов. Hash версии зависит от содержимого snapshot-а. Одинаковое содержимое даёт одинаковую версию.

Важно:

- `version list` сейчас сортирует версии по hash, а не по времени создания. Первая строка не обязательно новейшая.
- Сохраняй hash, который напечатал `version create`, в заметке рядом с описанием изменения. `version show` показывает содержимое snapshot-а, если hash уже известен.
- `version apply` без `--delete` добавляет и обновляет файлы, но оставляет лишние файлы в папке.
- `version apply ... --apply --delete` дополнительно удаляет файлы, которых нет в выбранном snapshot-е.
- `--preview` только показывает план и ничего не применяет.
- Если удалить `.filesync`, локальные snapshot-ы и объекты пропадут. Сделай резервную копию `.filesync`, если история важна.

## Об архитектуре и решениях

- Модули разделены по задачам: сканирование и сравнение не знают про SSH или команды CLI. Зависимости идут от сценария к нужным модулям, поэтому одну часть можно проверять и менять без запуска остальных.
- Я не делал одну суперфункцию, которая и сканирует, и хранит, и передаёт файлы. Есть функции-оркестраторы: CLI выбирает сценарий, `transfer.Fetch` организует загрузку, `version.Repository.Apply` — применение версии. Саму работу выполняют функции соответствующих модулей.
- В начале `cmd/filesync/main.go` функции `run*` стоят «лесенкой»: обычный запуск получает настоящие сетевые функции, а тесты подставляют свои. Поэтому команды CLI можно проверять без реального SSH.
- У сканера два режима ошибок. `ErrSkip` в `scan` записывает ошибку файла и продолжает обход. `ErrStop` останавливает `sync`, создание или применение версии: изменять состояние по неполным данным нельзя.
- Тесты разбиты по модулям и сценариям, а не собраны в один файл: отдельно проверяются сканер, версии, передача, команды CLI и случаи Windows (`*_windows_test.go`). Когда тест падает, сразу видно, в какой части искать причину.
- Файлы хранятся как объекты по SHA-256, а версии — как неизменяемые snapshot-ы. Одинаковый объект не надо хранить или скачивать повторно; при загрузке проверяются размер и хеш. Компромисс — история лежит отдельно в `.filesync`, а порядок версий по времени сейчас не ведётся.
- Для обмена взят обычный SSH/SCP вместо собственного сервера. Это упрощает учебный проект, но удалённые команды пока привязаны к PowerShell на Windows. У `sync` и `version apply` есть `--preview`, удаление требует отдельного `--delete`, а перед применением версии сохраняется rollback-состояние.

## Кто за что отвечает в коде

- `cmd/filesync` — разбирает команды, связывает модули и печатает результат.
- `internal/scanner` — обходит папку, считает SHA-256 и обрабатывает ошибки сканирования.
- `internal/diff` — сравнивает два списка файлов; `internal/syncplan` — превращает разницу в план добавлений, обновлений и удалений.
- `internal/version` — создаёт snapshot-ы, хранит объекты по хешу, планирует и применяет версии.
- `internal/peer` — проверяет, доступен ли компьютер по SSH.
- `internal/transfer` — выполняет SSH/SCP-передачу и загрузку версии; `internal/publication` — выдаёт snapshot и объекты по policy на стороне источника.

## Команды

Общая справка:

```powershell
filesync help
```

### Сканирование и сравнение

```text
filesync scan <folder> [--json]
filesync diff <old.json> <new.json>
```

`scan` выводит путь, размер и SHA-256 каждого файла. С флагом `--json` результат выводится как JSON-манифест. `diff` сравнивает два таких манифеста и показывает добавленные, изменённые и удалённые пути.

### Синхронизация папок

```text
filesync sync <target> <source> --preview
filesync sync <target> <source> --apply
filesync sync <target> <source> --delete
```

`target` приводится к содержимому `source`. `--preview` показывает план. `--apply` копирует добавленные и изменённые файлы. `--delete` делает то же и удаляет из target файлы, которых нет в source.

Проверка соединения с peer:

```powershell
filesync peer check <host>
```

Peer sync:

```text
filesync sync peer <host> <source> <target> <version> --preview
filesync sync peer <host> <source> <target> <version> --apply
```

`transfer` и `sync peer` сейчас рассчитаны на **Windows как принимающий peer**: удалённые команды запускаются через PowerShell. Пример запуска **на Windows-источнике** после настройки SSH-входа на другом Windows-ПК:

```powershell
filesync transfer user@win-peer C:\project <hash>
filesync sync peer user@win-peer C:\project C:\copy <hash> --preview
filesync sync peer user@win-peer C:\project C:\copy <hash> --apply
```

`transfer` кладёт snapshot и недостающие объекты в `.filesync` удалённой учётки, но не меняет рабочие файлы. У `sync peer` режим `--preview` только проверяет недостающие объекты; `--apply` передаёт их и применяет версию к удалённой папке `<target>` без удаления лишних файлов.

### Версии

```text
filesync version create <folder>
filesync version list <folder>
filesync version show <folder> <hash>
filesync version apply <hash> <folder> --preview
filesync version apply <hash> <folder> --apply
filesync version apply <hash> <folder> --apply --delete
```

`show` печатает JSON выбранного snapshot-а. Rollback -- это применение hash более старой версии; отдельной команды `rollback` нет.

## Обмен версиями по SSH

Tailscale соединяет ПК по сети, SSH выполняет вход на ПК-источник, а `filesync` передаёт версию. На обоих ПК нужны Tailscale и готовый бинарник `filesync`; Go для запуска не требуется. Учётка для SSH создаётся **на том ПК, к которому подключаются**. Адреса ПК смотри в Tailscale.

**Ограничение текущей версии:** `version fetch` запускает на источнике `powershell` и `filesync.exe`, поэтому для пары Windows/Mac сейчас поддерживается **Windows → Mac**. Обратное SSH-подключение настроить можно, но загрузка версии с Mac через `version fetch` пока не реализована.

### Windows отдаёт версию, Mac получает

1. **На Windows, PowerShell от администратора:** запусти OpenSSH Server (`sshd`) и создай обычную учётку для входа с Mac. Если служба уже работает, повторно запускать её не нужно.

   ```powershell
   Set-Service sshd -StartupType Automatic
   Start-Service sshd
   New-LocalUser -Name 'filesync_mac' -Password (Read-Host 'пароль_новой_учётки' -AsSecureString)
   ```

2. **На Mac, Terminal:** создай SSH-ключ и выведи его публичную часть:

   ```sh
   ssh-keygen -t ed25519 -f ~/.ssh/filesync_win
   cat ~/.ssh/filesync_win.pub
   ```

3. **На Windows:** добавь показанный публичный ключ одной строкой в `C:\Users\filesync_mac\.ssh\authorized_keys` новой учётки. Приватный ключ с Mac не копируй. Дай `filesync_mac` право читать репозиторий и добавь папку с `filesync.exe` в её `Path`.

4. **На Mac:** добавь в `~/.ssh/config` запись, чтобы `filesync` тоже находил нужный ключ:

   ```sshconfig
   Host filesync-win
     HostName <WIN-TAILSCALE-IP>
     User filesync_mac
     IdentityFile ~/.ssh/filesync_win
     IdentitiesOnly yes
   ```

   Если задал ключу парольную фразу, перед `fetch` добавь его в агент: `ssh-add ~/.ssh/filesync_win`. Проверь вход: `ssh filesync-win whoami`. Вывод `whoami` — имя `principal` для `.filesync/policy.json` **на Windows**. Например, для `WIN-PC\filesync_mac`:

   ```json
   {"grants": [{"principal": "WIN-PC\\filesync_mac", "allExisting": true}]}
   ```

   Вместо `allExisting` можно перечислить полные хеши в `versions`. Если SSH-вход не работает, к `fetch` пока не переходи.

5. **На Windows:** создай версию и запиши её полный хеш:

   ```powershell
   filesync version create C:\path\to\repository
   ```

6. **На Mac, в папке-получателе:** загрузи эту версию:

   ```sh
   filesync version fetch filesync-win 'C:\path\to\repository' <FULL-VERSION-HASH>
   ```

   `fetch` сохраняет версию в локальный `.filesync`, но не меняет рабочие файлы. Для применения используй `filesync version apply <FULL-VERSION-HASH> . --apply`.

### Mac отдаёт версию, Windows получает

**На Mac:** включи *System Settings → General → Sharing → Remote Login*. В *Allow access for → Only these users* выбери локальную учётку Mac. При необходимости создай её в Terminal:

```sh
sudo sysadminctl -addUser filesync_win -password -
```

Последний `-` запрашивает пароль интерактивно; это не пустой пароль. **На Windows** можно проверить SSH-вход командой `ssh filesync_win@<MAC-TAILSCALE-IP>`. Но `filesync version fetch` из Windows с источником Mac в текущей реализации не работает.

SSH-учётка с прямым доступом к `.filesync` может читать его в обход `policy.json`; policy не является строгой изоляцией файлов.

## Разработка

Из корня репозитория:

```sh
go test ./...
go vet ./...
go build ./cmd/filesync
```
