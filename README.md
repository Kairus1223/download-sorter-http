# Download Sorter

Небольшая кроссплатформенная утилита на Go, которая сортирует файлы из `~/Downloads` по категориям:

- `Images` — изображения;
- `Documents` — документы и таблицы;
- `Videos` — видео;
- `Archives` — архивы.

Неизвестные расширения остаются в исходной папке. Обрабатываются только обычные файлы верхнего уровня: вложенные папки и символические ссылки не затрагиваются.

## Требования

Go 1.22 или новее. Внешние зависимости отсутствуют — используется только стандартная библиотека.

## Сборка

Из корня проекта:

```bash
go build -o download-sorter ./cmd/download-sorter
```

Windows:

```powershell
go build -o download-sorter.exe ./cmd/download-sorter
```

Кросс-компиляция из Linux/macOS:

```bash
GOOS=windows GOARCH=amd64 go build -o download-sorter.exe ./cmd/download-sorter
GOOS=linux GOARCH=amd64 go build -o download-sorter ./cmd/download-sorter
```

## Запуск

По умолчанию используется каталог `Downloads` текущего пользователя:

```bash
./download-sorter
```

Указать другой каталог:

```bash
./download-sorter -dir "/path/to/Downloads"
```

Сначала рекомендуется посмотреть план без перемещения файлов:

```bash
./download-sorter -dry-run
```

В Windows PowerShell:

```powershell
.\download-sorter.exe -dry-run
.\download-sorter.exe -dir "$HOME\Downloads"
```

## Автоматический запуск в Linux

### cron

Откройте редактор cron:

```bash
crontab -e
```

Например, запуск каждый час:

```cron
0 * * * * /home/USER/bin/download-sorter >> /home/USER/download-sorter.log 2>&1
```

Замените `USER` и путь к бинарному файлу на свои значения.

### systemd user service + timer

Скопируйте бинарный файл в `~/.local/bin/download-sorter`, затем создайте каталог:

```bash
mkdir -p ~/.config/systemd/user
```

Создайте `~/.config/systemd/user/download-sorter.service`:

```ini
[Unit]
Description=Sort files in Downloads

[Service]
Type=oneshot
ExecStart=%h/.local/bin/download-sorter
```

Создайте `~/.config/systemd/user/download-sorter.timer`:

```ini
[Unit]
Description=Run Download Sorter hourly

[Timer]
OnCalendar=hourly
Persistent=true

[Install]
WantedBy=timers.target
```

Включите таймер:

```bash
systemctl --user daemon-reload
systemctl --user enable --now download-sorter.timer
systemctl --user list-timers
```

Посмотреть журнал:

```bash
journalctl --user -u download-sorter.service
```

## Автоматический запуск в Windows

Откройте PowerShell от имени пользователя и зарегистрируйте задачу (путь поправьте под своё расположение):

```powershell
$action = New-ScheduledTaskAction -Execute "$HOME\bin\download-sorter.exe"
$trigger = New-ScheduledTaskTrigger -Daily -At 9:00AM
Register-ScheduledTask -TaskName "DownloadSorter" -Action $action -Trigger $trigger -Description "Sort files in Downloads"
```

## Поведение и ограничения

- Расширения сравниваются без учёта регистра (`.JPG` и `.jpg` распознаются одинаково).
- При совпадении имени существующий файл не перезаписывается: добавляется суффикс `(1)`, `(2)` и т. д.
- Пустые файлы сортируются как обычные файлы.
- Файлы без известного расширения остаются на месте.
- Каталоги и символические ссылки пропускаются.
- При ошибке перемещения конкретного файла программа пишет сообщение в stderr и продолжает обработку остальных файлов.
- Сортировка не является рекурсивной.

## Проверка

```bash
gofmt -w ./cmd/download-sorter/main.go
go vet ./...
go test ./...
```

Проект намеренно не использует сторонние библиотеки и платформенно-зависимые пути: `os.UserHomeDir` и `filepath.Join` выбирают домашний каталог и разделители путей для текущей ОС.
