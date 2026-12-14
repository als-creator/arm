# arm (ALT Rate Mirrors)

TUI-приложение для тестирования зеркал репозиториев ALT Linux, выбора самых быстрых и применения их в `/etc/apt/sources.list.d`.

English version: [README.en.md](README.en.md)

> Сделано на базе bash-скрипта [`alt_rate_mirrors.sh`](https://github.com/als-creator/alt_rate_mirrors) с доработками: TUI-интерфейс, рейтинг и мультивыбор зеркал, темы оформления, горячие клавиши.

### Что делает

- При запуске автоматически тестирует зеркала: проверяет полноту секций, свежесть индекса (`Last-Modified`) и скорость скачивания `pkglist.classic.xz`.
- Показывает рейтинг зеркал по скорости.
- Даёт мультивыбор зеркал для применения.
- Применяет выбранные зеркала с бэкапом `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`, запускает `apt-get update`; при ошибке выполняет автооткат.
- Поддерживает ручной откат к последнему бэкапу.
- Имеет горячие клавиши на нижней панели, работает в русской/украинской раскладке.
- Поддерживает темы оформления, настройки сохраняются в `~/.config/arm/config.json`.
- Включает все зеркала по умолчанию, включая `mirror.yandex.ru`.

### Методика замера

- Для каждого зеркала и протокола (`https`/`http`) проверяется доступность `base/pkglist.classic.xz` для всех релевантных `relpath` (ветка/архитектура, включая `noarch` и `x86_64-i586` где применимо).
- Свежесть определяется по HTTP `Last-Modified` всех проверенных `pkglist.classic.xz`: если заголовка нет — `unknown`; если даты секций расходятся больше чем на 24 часа — `mismatch`; возраст считается по самой старой секции.
- Скорость измеряется скачиванием `pkglist.classic.xz` (основной `relpath`) с HTTP `Range` до 4 MiB (или до таймаута `--max-time`). Если сервер игнорирует `Range`, чтение ограничивается локально тем же лимитом. В рейтинге используется средняя скорость за фактически скачанный объём.
- По умолчанию устаревшие/`unknown`/`mismatch` зеркала не попадают в топ (`--allow-stale` меняет это поведение).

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
├── README.md                   # Документация (русский, основной)
├── README.en.md                # Documentation (English)
├── LICENSE                     # GPL-3.0-or-later
├── mirrors.txt                 # Внешний список зеркал (формат host|distdir|comment)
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


### Где прописаны зеркала для перебора

Зеркала задаются в нескольких местах (по приоритету):

1. **Флаг `--mirrors-file`** — явный путь к файлу зеркал.
2. **Пользовательский файл** — `~/.config/arm/mirrors.txt` (используется автоматически, если существует и `--mirrors-file` не задан).
3. **Встроенный список по умолчанию** — `internal/mirrors/mirrors.go`, функция `Default()`. Используется, если внешние файлы не найдены.
4. **Файл в репозитории** — `mirrors.txt` в корне проекта (пример/база для форка и собственной сборки).

Формат строки в `mirrors.txt`:

```text
host|distdir|comment
mirror.yandex.ru|/altlinux|Яндекс
```

- `host` — хост зеркала;
- `distdir` — путь к дистрибутиву ALT Linux на зеркале;
- `comment` — описание.

Текущие зеркала по умолчанию включают `mirror.yandex.ru`.

Для собственного форка/пакета можно отредактировать `internal/mirrors/mirrors.go` (встроенный список) или поставлять свой `mirrors.txt` в `~/.config/arm/mirrors.txt`.

### Сборка

Требуется Go 1.25+.

```sh
git clone git@github.com:als-creator/arm.git
cd arm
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
./arm --plain --json          # Рейтинг в JSON (для скриптов)
./arm --dry-run               # В TUI применение показывает сгенерированный конфиг
./arm --rollback              # Восстановить последний бэкап
./arm --list                  # Показать встроенные зеркала
./arm --list --json           # Список зеркал в JSON
./arm --doctor                # Диагностика системы/конфига
./arm --print-config-path     # Путь к config.json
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
| `s` | Выбор скина/темы |
| `l` | Переключить макет (сплиты/детали) |
| `o` | Опции (мышь и др.) |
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
для Linux (`amd64`, `386`, `arm64`, `armv7`, `riscv64`, `ppc64le`, `loong64`), а также `checksums.txt`.

```sh
git tag v1.0.3
git push origin v1.0.3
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

#### 7. Публикация в git.alt / Sisyphus

Общий процесс ALT (упрощённо):

1. Создать/получить задачу в bugzilla.altlinux.org (если требуется по процессу).
2. Подготовить gear-репозиторий: `.gear/rules`, `.gear/arm.spec`, changelog.
3. Создать подписанный тег версии: `git tag -s v1.0.0-alt1`.
4. Отправить в git.altlinux.org/gears/a/arm.git (или ваш namespace по правилам ALT).
5. Собрать/отправить задачу в Sisyphus через `gear-buildreq`/task workflow, принятый в ALT.

Актуальные правила именования, групп, changelog, сборки и отправки всегда
проверяйте по документации ALT и политике репозитория Sisyphus.

## Лицензия

GPL-3.0-or-later. См. [LICENSE](LICENSE).
