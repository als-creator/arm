# arm (ALT Rate Mirrors)

TUI-приложение для тестирования зеркал репозиториев ALT Linux, выбора самых быстрых и применения их в `/etc/apt/sources.list.d`.

A TUI app for testing ALT Linux repository mirrors, ranking them by speed, and applying selected mirrors to `/etc/apt/sources.list.d`.

---

## Русский

`arm` — Go-пакет/TUI-приложение на базе исходного скрипта `alt_rate_mirrors.sh`, переписанный на Go с мелкими доработками: TUI-интерфейс, рейтинг, мультивыбор зеркал, темы, хоткеи и тот же базовый функционал проверки/применения зеркал ALT Linux.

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
├── .goreleaser.yaml            # Конфигурация GoReleaser для релизных сборок
├── .gitignore                  # Игнорируемые файлы (arm, артефакты, CONTEXT.md и т.д.)
├── .github/
│   └── workflows/
│       └── release.yml         # GitHub Actions: сборка релизных бинарников по тегу v*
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

### Релизы

В репозитории настроен GitHub Actions workflow `.github/workflows/release.yml`.
Пуш тега `v*` запускает GoReleaser и публикует релиз с бинарниками и архивами
для `linux/darwin/windows` (`amd64`, `arm64`), а также `checksums.txt`.

```sh
git tag v1.0.0
git push origin v1.0.0
```

Локальная проверка сборки релиза (без публикации):

```sh
goreleaser release --snapshot --clean
```

### Сборка пакета для репозитория ALT Linux

Ниже — практический мануал по упаковке `arm` для ALT Linux. Перед работой
сверяйтесь с официальной документацией ALT:

- [Сборка пакета](https://www.altlinux.org/Сборка_пакета)
- [Gear](https://www.altlinux.org/Gear)
- [Hasher](https://www.altlinux.org/Hasher)
- [Spec-файл](https://www.altlinux.org/Spec)

#### 1. Подготовка окружения

На ALT Linux установите инструменты сборки:

```sh
su -
apt-get update
apt-get install rpm-build gear hasher git-core golang
# для работы hasher пользователь должен быть в группе hasher
usermod -aG hasher <user>
# затем перелогиниться
```

#### 2. Исходники и формат gear-репозитория

ALT-пакеты обычно собираются из git-репозитория с gear. Минимальная структура:

```text
arm/
├── .gear/
│   ├── rules              # правила gear: как собирать tarball/патчи
│   └── arm.spec           # spec-файл (может лежать и в корне, по rules)
├── arm.spec               # альтернатива: spec в корне
└── ... исходники ...
```

Пример `.gear/rules`:

```text
tar: .
spec: .gear/arm.spec
```

Если spec лежит в корне репозитория, укажите `spec: arm.spec`.

#### 3. Пример spec-файла

Создайте `.gear/arm.spec` (адаптируйте Version/Release/changelog):

```spec
%define _unpackaged_files_terminate_build 1

Name: arm
Version: 1.0.0
Release: alt1

Summary: ALT Rate Mirrors - TUI for testing and applying ALT Linux mirrors
Summary(ru_RU.UTF-8): ALT Rate Mirrors - TUI для тестирования и применения зеркал ALT Linux
License: GPL-3.0-or-later
Group: System/Configuration/Packaging
Url: https://github.com/als-creator/arm
Vcs: https://github.com/als-creator/arm.git

Source: %name-%version.tar

BuildRequires(pre): rpm-macros-golang
BuildRequires: rpm-build-golang golang >= 1.25

%description
arm (ALT Rate Mirrors) is a Go TUI application for testing ALT Linux
repository mirrors, ranking them by speed, and applying selected mirrors
to /etc/apt/sources.list.d.

%description -l ru_RU.UTF-8
arm (ALT Rate Mirrors) - Go TUI-приложение для тестирования зеркал
репозиториев ALT Linux, ранжирования по скорости и применения выбранных
зеркал в /etc/apt/sources.list.d.

%prep
%setup

%build
export BUILDDIR="$PWD/.build"
export IMPORT_PATH="%import_path"
export GOPATH="$BUILDDIR:%go_path"
%golang_prepare
%golang_build .

%install
export BUILDDIR="$PWD/.build"
export GOPATH="$BUILDDIR:%go_path"
%golang_install
# если нужно явное имя бинарника:
# install -Dm755 .build/bin/arm %buildroot%_bindir/arm

%files
%doc README.md LICENSE
%_bindir/arm

%changelog
* Wed Dec 02 2026 Your Name <you@altlinux.org> 1.0.0-alt1
- Initial build for ALT Linux.
```

> Примечание: макросы `%golang_*` и `%import_path` зависят от
> `rpm-macros-golang`/`rpm-build-golang` в ALT. Проверьте актуальные макросы
> в `/usr/lib/rpm/macros.d/` или документации ALT Packaging.

#### 4. Зависимости Go в сборке

В hasher нет доступа к сети по умолчанию, поэтому `go mod download` во время
сборки может не сработать. Типовые варианты:

- **Вендоринг зависимостей**: выполнить `go mod vendor`, закоммитить/упаковать
  `vendor/` и собирать с `GOFLAGS="-mod=vendor"` или через ALT golang macros.
- **GEAR tarball с vendor**: сформировать исходный tarball, включающий `vendor/`.
- **Использовать локальный/зеркальный прокси** в подготовленном окружении
  (если политика сборки это допускает).

Перед сборкой проверьте, какой вариант принят для Go-пакетов в целевом
репозитории/ветке ALT.

#### 5. Локальная сборка через gear + hasher

Инициализируйте hasher (один раз):

```sh
hsh --initroot-only ~/.hasher
```

Соберите пакет из gear-репозитория:

```sh
# из корня git-репозитория с .gear/
gear --hasher -- hsh --no-sisyphus-check ~/.hasher
```

Или классический вариант:

```sh
gear-hsh --no-sisyphus-check
```

Результат (RPM/SRPM) появится в каталоге hasher (`~/.hasher/repo/<arch>/RPMS.hasher/`).

#### 6. Быстрая проверка spec/srpm

Проверить сборку src.rpm:

```sh
gear --hasher -- hsh --no-sisyphus-check --buildsrc ~/.hasher
```

Проверить spec и зависимости перед отправкой в git.alt:

```sh
rpmlint .gear/arm.spec
```

#### 7. Публикация в git.alt / Sisphus

Общий процесс ALT (упрощённо):

1. Создать/получить задачу в bugzilla.altlinux.org (если требуется по процессу).
2. Подготовить gear-репозиторий: `.gear/rules`, `.gear/arm.spec`, changelog.
3. Создать подписанный тег версии: `git tag -s v1.0.0-alt1`.
4. Отправить в git.altlinux.org/gears/a/arm.git (или ваш namespace по правилам ALT).
5. Собрать/отправить задачу в Сизиф через `gear-buildreq`/task workflow, принятый в ALT.

Актуальные правила именования, групп, changelog, сборки и отправки всегда
проверяйте по документации ALT и политике репозитория Sisyphus.

---

## English

`arm` is a Go TUI application based on the original `alt_rate_mirrors.sh` script, rewritten in Go with small improvements: TUI interface, ranking, multi-select mirror application, themes, hotkeys, and the same core ALT Linux mirror testing/apply functionality.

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
├── .goreleaser.yaml            # GoReleaser config for release builds
├── .gitignore                  # Ignored files (arm binary, artifacts, CONTEXT.md, etc.)
├── .github/
│   └── workflows/
│       └── release.yml         # GitHub Actions: release binaries on v* tags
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

### Releases

GitHub Actions workflow `.github/workflows/release.yml` is configured.
Pushing a `v*` tag runs GoReleaser and publishes a release with binaries and
archives for `linux/darwin/windows` (`amd64`, `arm64`) and `checksums.txt`.

```sh
git tag v1.0.0
git push origin v1.0.0
```

Local release build check (no publish):

```sh
goreleaser release --snapshot --clean
```

### Building a package for ALT Linux repository

Below is a practical manual for packaging `arm` for ALT Linux. Before building,
check the official ALT documentation:

- [Building a package](https://www.altlinux.org/Сборка_пакета)
- [Gear](https://www.altlinux.org/Gear)
- [Hasher](https://www.altlinux.org/Hasher)
- [Spec file](https://www.altlinux.org/Spec)

#### 1. Environment setup

On ALT Linux, install build tools:

```sh
su -
apt-get update
apt-get install rpm-build gear hasher git-core golang
# hasher requires user membership in hasher group
usermod -aG hasher <user>
# re-login after that
```

#### 2. Sources and gear repository layout

ALT packages are usually built from a git repository with gear. Minimal layout:

```text
arm/
├── .gear/
│   ├── rules              # gear rules: how to build tarball/patches
│   └── arm.spec           # spec file (can also be in repo root per rules)
├── arm.spec               # alternative: spec in root
└── ... sources ...
```

Example `.gear/rules`:

```text
tar: .
spec: .gear/arm.spec
```

If spec is in repository root, use `spec: arm.spec`.

#### 3. Spec file example

Create `.gear/arm.spec` (adapt Version/Release/changelog):

```spec
%define _unpackaged_files_terminate_build 1

Name: arm
Version: 1.0.0
Release: alt1

Summary: ALT Rate Mirrors - TUI for testing and applying ALT Linux mirrors
Summary(ru_RU.UTF-8): ALT Rate Mirrors - TUI для тестирования и применения зеркал ALT Linux
License: GPL-3.0-or-later
Group: System/Configuration/Packaging
Url: https://github.com/als-creator/arm
Vcs: https://github.com/als-creator/arm.git

Source: %name-%version.tar

BuildRequires(pre): rpm-macros-golang
BuildRequires: rpm-build-golang golang >= 1.25

%description
arm (ALT Rate Mirrors) is a Go TUI application for testing ALT Linux
repository mirrors, ranking them by speed, and applying selected mirrors
to /etc/apt/sources.list.d.

%description -l ru_RU.UTF-8
arm (ALT Rate Mirrors) - Go TUI-приложение для тестирования зеркал
репозиториев ALT Linux, ранжирования по скорости и применения выбранных
зеркал в /etc/apt/sources.list.d.

%prep
%setup

%build
export BUILDDIR="$PWD/.build"
export IMPORT_PATH="%import_path"
export GOPATH="$BUILDDIR:%go_path"
%golang_prepare
%golang_build .

%install
export BUILDDIR="$PWD/.build"
export GOPATH="$BUILDDIR:%go_path"
%golang_install

%files
%doc README.md LICENSE
%_bindir/arm

%changelog
* Wed Dec 02 2026 Your Name <you@altlinux.org> 1.0.0-alt1
- Initial build for ALT Linux.
```

> Note: `%golang_*` and `%import_path` macros depend on ALT's
> `rpm-macros-golang` / `rpm-build-golang`. Check actual macros in
> `/usr/lib/rpm/macros.d/` or ALT packaging docs.

#### 4. Go dependencies during build

Hasher has no network access by default, so `go mod download` during build may
fail. Common options:

- **Vendor dependencies**: run `go mod vendor`, include `vendor/` in sources,
  build with `GOFLAGS="-mod=vendor"` or ALT golang macros.
- **GEAR tarball with vendor**: create source tarball containing `vendor/`.
- **Local/mirror proxy** in a prepared environment (if policy allows).

Before building, check the accepted Go packaging approach for the target ALT
repository/branch.

#### 5. Local build with gear + hasher

Initialize hasher (once):

```sh
hsh --initroot-only ~/.hasher
```

Build from gear repository:

```sh
# from git repo root containing .gear/
gear --hasher -- hsh --no-sisyphus-check ~/.hasher
```

Or classic form:

```sh
gear-hsh --no-sisyphus-check
```

Resulting RPM/SRPM packages appear in hasher repo dir
(`~/.hasher/repo/<arch>/RPMS.hasher/`).

#### 6. Quick spec/srpm checks

Build src.rpm:

```sh
gear --hasher -- hsh --no-sisyphus-check --buildsrc ~/.hasher
```

Check spec before sending to git.alt:

```sh
rpmlint .gear/arm.spec
```

#### 7. Publishing to git.alt / Sisyphus

General ALT process (simplified):

1. Create/get a task in bugzilla.altlinux.org (if required by process).
2. Prepare gear repo: `.gear/rules`, `.gear/arm.spec`, changelog.
3. Create a signed version tag: `git tag -s v1.0.0-alt1`.
4. Push to git.altlinux.org/gears/a/arm.git (or your namespace per ALT rules).
5. Build/submit task to Sisyphus via the accepted ALT workflow.

Always verify current naming, group, changelog, build, and submission rules in
official ALT documentation and Sisyphus policy.

## License

GPL-3.0-or-later. See [LICENSE](LICENSE).
