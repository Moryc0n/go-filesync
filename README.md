# go-filesync

`go-filesync` — консольная утилита на Go для сравнения папок, синхронизации файлов и хранения их неизменяемых версий.

Версию можно применить к папке позже, в том числе вернуть старое состояние. Для обмена версиями между компьютерами есть загрузка по SSH.

## Что умеет

- сканировать папку и строить JSON-манифест;
- сравнивать два манифеста;
- показывать план синхронизации и выполнять его;
- создавать, просматривать и применять версии папки;
- скачивать опубликованную версию с другого компьютера по SSH.

## Установка и сборка

Для сборки нужен Go версии, указанной в `go.mod`.

Windows, из корня репозитория:

```powershell
go build -o filesync.exe ./cmd/filesync
```

Запуск из текущей папки:

```powershell
.\filesync.exe help
```

Если каталог с бинарником добавлен в `PATH`, можно писать просто `filesync` — без `.exe` и без `.`:

```powershell
filesync help
```

Linux/macOS:

```sh
go build -o filesync ./cmd/filesync
./filesync help
```

Для `peer check` нужны Tailscale и OpenSSH. Peer sync и загрузка версии используют OpenSSH. Обычные локальные команды работают без сетевых утилит.

## Быстрый старт

Перейди в папку, историю которой хочешь хранить. Создай версию:

```powershell
filesync version create .
```

Команда выведет полный hash версии. Сохрани его — по нему выбирается конкретный snapshot.

Измени файлы и создай ещё одну версию:

```powershell
filesync version create .
filesync version list .
```

Перед применением проверь план:

```powershell
filesync version apply <hash> . --preview
```

Если план подходит, примени версию:

```powershell
filesync version apply <hash> . --apply
```

По умолчанию команда добавляет или обновляет файлы из версии, но не удаляет остальные файлы в папке. Если нужно привести папку точно к выбранной версии, добавь `--delete`:

```powershell
filesync version apply <hash> . --apply --delete
```

Внимание: `--delete` удалит из папки файлы, которых нет в выбранной версии. Сначала проверь план через `--preview --delete`.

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

### Версии

```text
filesync version create <folder>
filesync version list <folder>
filesync version show <folder> <hash>
filesync version apply <hash> <folder> --preview
filesync version apply <hash> <folder> --apply
filesync version apply <hash> <folder> --apply --delete
```

`show` печатает JSON выбранного snapshot-а. Rollback — это применение hash более старой версии; отдельной команды `rollback` нет.

## Обмен версиями по SSH

### На компьютере-источнике

1. Создай версию в папке-репозитории:

   ```powershell
   filesync version create C:\path\to\repository
   ```

2. Разреши публикацию в `C:\path\to\repository\.filesync\policy.json`. Например, для разрешения всех уже существующих версий:

   ```json
   {
     "grants": [
       {
         "principal": "user@example.com",
         "allExisting": true
       }
     ]
   }
   ```

   Значение `principal` должно совпасть со строкой host, которую получатель передаст команде `version fetch`. Вместо общего `allExisting` можно перечислить конкретные полные hash-ы в `versions`.

3. На компьютере-источнике добавь папку с `filesync.exe` в пользовательскую переменную `Path` Windows. После этого переподключись по SSH.

### На компьютере-получателе

Перейди в папку, куда нужно загрузить историю, и выполни:

```powershell
$peer = "user@example.com"
$version = "сюда-полный-hash-версии"
filesync version fetch $peer C:\path\to\repository $version
```

Подставь свой SSH-адрес в `$peer`, hash из `version create` — в `$version`, а путь источника — в `C:\path\to\repository`. Значение `$peer` должно совпасть с `principal` в policy на источнике.

Это PowerShell-синтаксис. В Linux/macOS с Bash переменные задаются без `$` слева, а в команду подставляются с `$`:

```sh
peer='user@example.com'
version='сюда-полный-hash-версии'
filesync version fetch "$peer" /path/to/repository "$version"
```

Команда скачивает snapshot и нужные объекты в `.filesync` текущей папки. Она не применяет версию к рабочим файлам. Чтобы применить её, выполни `version apply` с тем же hash.

### Про principal и доступ

SSH отвечает за соединение и вход на компьютер-источник. `policy.json` дополнительно проверяет, разрешена ли запрошенная версия указанному principal.

В текущей реализации principal — строковое значение запроса, которое передаётся команде публикации; приложение само не выводит его из SSH-ключа или аккаунта. Поэтому grants не следует считать отдельной надёжной аутентификацией между пользователями, имеющими одинаковый SSH-доступ. Ограничивай SSH-доступ на стороне источника.

## Разработка

Из корня репозитория:

```sh
go test ./...
go vet ./...
go build ./cmd/filesync
```
