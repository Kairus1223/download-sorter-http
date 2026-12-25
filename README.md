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

### HTTP-статус в режиме демона

Демон сортирует файлы при запуске и повторяет проверку через заданный интервал. HTTP-сервер работает параллельно и не блокирует сортировку:

```bash
./download-sorter -daemon -interval 5m
```

По умолчанию сервер доступен только локально. Откройте `http://127.0.0.1:8080/` для графической страницы или `http://127.0.0.1:8080/status` для JSON:

```bash
curl http://127.0.0.1:8080/status
```

Страница обновляется автоматически каждые 5 секунд и показывает счётчики и диаграмму перемещений по категориям.

`GET /status` возвращает накопительную статистику с момента запуска: число запусков, обработанных и перемещённых файлов, ошибки и успешные перемещения по категориям. Поле `processed` и `by_category` учитывают только реально перемещённые файлы; при `-dry-run` планы учитываются отдельно в `planned`. Интервал задаётся Go duration, например `30s`, `5m` или `1h`. Адрес сервера можно изменить флагом `-http-addr`; не открывайте его в недоверенную сеть без дополнительной защиты.

Пример ответа:

```json
{
  "running": false,
  "runs": 1,
  "scanned_entries": 5,
  "recognized_files": 3,
  "processed": 3,
  "planned": 0,
  "skipped": 2,
  "errors": 0,
  "by_category": {
    "Archives": 0,
    "Documents": 1,
    "Images": 1,
    "Videos": 1
  },
  "last_run_started_at": "2026-12-25T12:00:00Z",
  "last_run_finished_at": "2026-12-25T12:00:01Z"
}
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

### systemd user service

Установщик соберёт бинарный файл, создаст долгоживущий user service и отключит старый hourly timer, если он был установлен:

```sh
./scripts/install-linux-user.sh
systemctl --user status download-sorter.service
```

Dashboard: `http://127.0.0.1:8080/`. JSON: `curl http://127.0.0.1:8080/status`.

Сервис запускается при входе пользователя в систему. Посмотреть журнал:

```sh
journalctl --user -u download-sorter.service
```

Для ручной установки создайте `~/.config/systemd/user/download-sorter.service`:

```ini
[Unit]
Description=Download Sorter with HTTP status

[Service]
Type=simple
ExecStart=%h/.local/bin/download-sorter -daemon -interval 5m -http-addr 127.0.0.1:8080
Restart=on-failure
RestartSec=5

[Install]
WantedBy=default.target
```

Включите сервис:

```bash
systemctl --user daemon-reload
systemctl --user enable --now download-sorter.service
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
