# arm (ALT Rate Mirrors)

TUI app for testing ALT Linux repository mirrors, ranking them by speed, and applying selected mirrors to `/etc/apt/sources.list.d`.

Русская версия: [README.md](README.md)

> Based on the bash script [`alt_rate_mirrors.sh`](https://github.com/als-creator/alt_rate_mirrors), with improvements: TUI, mirror ranking and multi-select, themes, and hotkeys.

### What it does

- On startup, automatically tests mirrors: checks section completeness, index freshness (`Last-Modified`), and download speed of `pkglist.classic.xz`.
- Shows a speed ranking.
- Supports multi-select for mirror application.
- Applies selected mirrors with backup `/etc/apt/sources.list.d.bak-YYYYMMDD-HHMMSS`, runs `apt-get update`; on failure, auto-rolls back.
- Supports manual rollback to the latest backup.
- Has hotkeys on the bottom panel and works with Russian/Ukrainian keyboard layouts.
- Supports color themes; settings are saved to `~/.config/arm/config.json`.
- Includes all default mirrors, including `mirror.yandex.ru`.

### Measurement methodology

- For each mirror and protocol (`https`/`http`), arm checks availability of `base/pkglist.classic.xz` for all relevant `relpath` values (branch/arch, including `noarch` and `x86_64-i586` where applicable).
- Freshness is determined from HTTP `Last-Modified` of all checked `pkglist.classic.xz` files: missing header means `unknown`; if section timestamps differ by more than 24 hours, it is marked as `mismatch`; age is based on the oldest section.
- Speed is measured by downloading `pkglist.classic.xz` (main `relpath`) with an HTTP `Range` request up to 4 MiB (or until `--max-time`). If the server ignores `Range`, reading is limited locally to the same cap. Ranking uses average speed over the actually downloaded bytes.
- By default, stale/`unknown`/`mismatch` mirrors are excluded from the top ranking (`--allow-stale` changes this).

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
├── README.md                   # Documentation (Russian, default)
├── README.en.md                # Documentation (English)
├── LICENSE                     # GPL-3.0-or-later
├── mirrors.txt                 # External mirror list (host|distdir|comment)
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
git clone git@github.com:als-creator/arm.git
cd arm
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
./arm --list --json           # Mirror list as JSON
./arm --doctor                # System/config diagnostics
./arm --print-config-path     # Path to config.json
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
| `s` | Skin/theme selection |
| `l` | Cycle layout (splits/details) |
| `o` | Options (mouse etc.) |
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
archives for Linux (`amd64`, `386`, `arm64`, `armv7`, `riscv64`, `ppc64le`, `loong64`) and `checksums.txt`.

```sh
git tag v1.0.3
git push origin v1.0.3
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
