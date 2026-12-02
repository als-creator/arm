# arm (ALT Rate Mirrors)

TUI-приложение для тестирования зеркал репозиториев ALT Linux, выбора самых быстрых и применения их в `/etc/apt/sources.list.d`.

A TUI app for testing ALT Linux repository mirrors, ranking them by speed, and applying selected mirrors to `/etc/apt/sources.list.d`.

---

## Русский

### Что делает

- При запуске автоматически тестирует зеркала: проверяет полноту секций, свежесть индекса (`Last-Modified`) и скорость скачивания `pkglist.classic.xz`.
- Показывает рейтинг зеркал по скорости.
- Даёт мультивыбор зеркал для применения.
- Применяет выбранные зеркала с бэкапом `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`, запускает `apt-get update`; при ошибке выполняет автооткат.
- Поддерживает ручной откат к последнему бэкапу.
- Имеет горячие клавиши на нижней панели, работает в русской/украинской раскладке.
- Поддерживает темы оформления, настройки сохраняются в `~/.config/arm/config.json`.
- Включает все зеркала по умолчанию, включая `mirror.yandex.ru`.

### Стек

| Технология | Назначение |
|---|---|
| Go 1.25+ | Язык, сборка статически/обычным бинарником |
| `github.com/rivo/tview` | TUI-компоненты: таблица, страницы, модальные окна, flex/layout |
| `github.com/gdamore/tcell/v2` | Терминальный ввод/вывод, цвета, клавиши, стили |
| `golang.org/x/term` | Определение TTY для запуска TUI или plain-режима |
| `net/http` | Проверка зеркал, range-запросы, замер скорости скачивания |
| Стандартная библиотека Go | `flag`, `context`, `os/exec`, `encoding/json`, `bufio`, `sort`, `sync` |

### Где что лежит

```text
.
├── main.go                     # Точка входа: CLI-флаги, запуск TUI или plain-режима
├── go.mod                      # Go-модуль и зависимости
├── go.sum                      # Контрольные суммы зависимостей
├── Makefile                    # Сборка/запуск/проверки: build, run, test, vet, fmt, clean
├── README.md                   # Документация проекта
├── LICENSE                     # GPL-3.0-or-later
├── mirrors.txt                 # Внешний список зеркал (формат host|distdir|comment)
├── roadmap.txt                 # План задач, отслеживается git
├── .gitignore                  # Игнорируемые файлы (arm, артефакты, CONTEXT.md и т.д.)
└── internal/
    ├── aptcfg/
    │   └── aptcfg.go           # Разбор sources.list.d, генерация конфига, apply/backup/rollback
    ├── i18n/
    │   └── i18n.go             # Локализация ru/en, автоопределение языка по locale
    ├── mirrors/
    │   └── mirrors.go          # Встроенный список зеркал по умолчанию, загрузка mirrors.txt
    ├── probe/
    │   └── probe.go            # Тест зеркал: полнота, свежесть, скорость, дедуп, рейтинг
    ├── settings/
    │   └── settings.go         # Чтение/сохранение настроек в ~/.config/arm/config.json
    ├── sysinfo/
    │   └── sysinfo.go          # Определение ALT Linux, ветки, архитектуры, relpath
    ├── theme/
    │   └── theme.go            # Цветовые темы TUI
    └── tui/
        ├── keys.go             # Горячие клавиши, поддержка рус/укр раскладки
        └── tui.go              # Основной TUI: таблица рейтинга, модалки, apply/rollback
```

Локальный файл (не в git): `CONTEXT.md` — рабочий контекст проекта.

### Где прописаны зеркала для перебора

Зеркала задаются в двух местах:

1. **Встроенный список по умолчанию** — `internal/mirrors/mirrors.go`, функция `Default()`. Используется при обычном запуске.
2. **Внешний файл** — `mirrors.txt` в корне проекта. Можно передать свой файл флагом `--mirrors-file`.

Формат строки в `mirrors.txt`:

```text
host|distdir|comment
mirror.yandex.ru|/altlinux|Яндекс
```

- `host` — хост зеркала;
- `distdir` — путь к дистрибутиву ALT Linux на зеркале;
- `comment` — описание.

Текущие зеркала по умолчанию включают `mirror.yandex.ru`.

### Сборка

Требуется Go 1.25+.

```sh
git clone git@github.com:als-creator/alt_rate_mirrors.git
cd alt_rate_mirrors
go build -trimpath -ldflags="-s -w" -o arm .
./arm
```

Через Makefile:

```sh
make build
./arm
```

### Использование

```sh
./arm                         # TUI, тест запускается сразу
./arm --plain                 # Текстовый рейтинг без TUI
./arm --dry-run               # В TUI применение показывает сгенерированный конфиг
./arm --rollback              # Восстановить последний бэкап
./arm --list                  # Показать встроенные зеркала
./arm --mirrors-file mirrors.txt
./arm --branch p11 --arch x86_64
./arm --max-time 15 --parallel 6 --max-age-hours 72
```

### Горячие клавиши

| Клавиша | Действие |
|---|---|
| `r` / `t` | Перезапустить тест зеркал |
| `a` | Применить выбранные зеркала (нужен root) |
| `b` | Откатить последний бэкап |
| `Space` / `Enter` | Отметить/снять зеркало |
| `*` | Выбрать все рабочие зеркала |
| `-` | Снять выбор |
| `c` | Выбор темы |
| `h` / `?` | Справка |
| `q` / `Esc` | Выход |

### Применение и откат

При применении:

1. Создаётся бэкап `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`.
2. Записываются новые `*.list` с выбранными зеркалами.
3. Запускается `apt-get update`.
4. При ошибке `apt-get update` конфигурация автоматически откатывается.

Ручной откат: `./arm --rollback` или клавиша `b` в TUI.

---

## English

### What it does

- On startup, automatically tests mirrors: checks section completeness, index freshness (`Last-Modified`), and download speed of `pkglist.classic.xz`.
- Shows a speed ranking.
- Supports multi-select for mirror application.
- Applies selected mirrors with backup `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`, runs `apt-get update`; on failure, auto-rolls back.
- Supports manual rollback to the latest backup.
- Has hotkeys on the bottom panel and works with Russian/Ukrainian keyboard layouts.
- Supports color themes; settings are saved to `~/.config/arm/config.json`.
- Includes all default mirrors, including `mirror.yandex.ru`.

### Stack

| Technology | Purpose |
|---|---|
| Go 1.25+ | Language and build toolchain |
| `github.com/rivo/tview` | TUI components: table, pages, modals, flex/layout |
| `github.com/gdamore/tcell/v2` | Terminal I/O, colors, keys, styles |
| `golang.org/x/term` | TTY detection for TUI or plain mode |
| `net/http` | Mirror checks, range requests, download speed measurement |
| Go standard library | `flag`, `context`, `os/exec`, `encoding/json`, `bufio`, `sort`, `sync` |

### Project layout

```text
.
├── main.go                     # Entry point: CLI flags, TUI or plain mode
├── go.mod                      # Go module and dependencies
├── go.sum                      # Dependency checksums
├── Makefile                    # build, run, test, vet, fmt, clean
├── README.md                   # Project documentation
├── LICENSE                     # GPL-3.0-or-later
├── mirrors.txt                 # External mirror list (host|distdir|comment)
├── roadmap.txt                 # Task roadmap, tracked in git
├── .gitignore                  # Ignored files (arm binary, artifacts, CONTEXT.md, etc.)
└── internal/
    ├── aptcfg/
    │   └── aptcfg.go           # Parse sources.list.d, generate config, apply/backup/rollback
    ├── i18n/
    │   └── i18n.go             # ru/en localization, locale detection
    ├── mirrors/
    │   └── mirrors.go          # Built-in default mirror list, mirrors.txt loader
    ├── probe/
    │   └── probe.go            # Mirror testing: completeness, freshness, speed, dedup, ranking
    ├── settings/
    │   └── settings.go         # Settings load/save in ~/.config/arm/config.json
    ├── sysinfo/
    │   └── sysinfo.go          # ALT Linux/branch/arch detection, relpaths
    ├── theme/
    │   └── theme.go            # TUI color themes
    └── tui/
        ├── keys.go             # Hotkeys, Russian/Ukrainian layout support
        └── tui.go              # Main TUI: ranking table, modals, apply/rollback
```

Local file (not in git): `CONTEXT.md` — working project context.

### Where mirrors are defined

Mirrors are defined in two places:

1. **Built-in default list** — `internal/mirrors/mirrors.go`, `Default()` function. Used by default.
2. **External file** — `mirrors.txt` in project root. Pass a custom file with `--mirrors-file`.

`mirrors.txt` format:

```text
host|distdir|comment
mirror.yandex.ru|/altlinux|Yandex
```

- `host` — mirror host;
- `distdir` — ALT Linux distribution path on the mirror;
- `comment` — description.

The default list includes `mirror.yandex.ru`.

### Build

Requires Go 1.25+.

```sh
git clone git@github.com:als-creator/alt_rate_mirrors.git
cd alt_rate_mirrors
go build -trimpath -ldflags="-s -w" -o arm .
./arm
```

Or via Makefile:

```sh
make build
./arm
```

### Usage

```sh
./arm                         # TUI, test starts immediately
./arm --plain                 # Plain-text ranking
./arm --dry-run               # In TUI, apply shows generated config
./arm --rollback              # Restore latest backup
./arm --list                  # Show built-in mirrors
./arm --mirrors-file mirrors.txt
./arm --branch p11 --arch x86_64
./arm --max-time 15 --parallel 6 --max-age-hours 72
```

### Hotkeys

| Key | Action |
|---|---|
| `r` / `t` | Retest mirrors |
| `a` | Apply selected mirrors (root required) |
| `b` | Rollback to latest backup |
| `Space` / `Enter` | Toggle mirror selection |
| `*` | Select all working mirrors |
| `-` | Clear selection |
| `c` | Theme selection |
| `h` / `?` | Help |
| `q` / `Esc` | Quit |

### Apply and rollback

On apply:

1. Backup is created: `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`.
2. New `*.list` files are written with selected mirrors.
3. `apt-get update` is run.
4. If `apt-get update` fails, configuration is auto-rolled back.

Manual rollback: `./arm --rollback` or `b` in TUI.

## License

GPL-3.0-or-later. See [LICENSE](LICENSE).
