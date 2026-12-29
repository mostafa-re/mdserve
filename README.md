# <img src="icon.svg" alt="" width="28" align="absmiddle"> mdserve

A tiny, **zero-dependency** Markdown docs server. Point it at a directory of
`.md` files and browse them as HTML with a live left-nav; or render them to a
static site. One static Go binary, pure standard library — no third-party
modules.

## Great for

- **Reading what an LLM wrote.** Ask Claude/ChatGPT for a design doc, spec, or
  research write-up, save the Markdown into a folder, then `mdserve` it — read
  the result as a clean, zoomable page with a live outline and in-page find,
  instead of scrolling raw text in a chat window.
- **Browsing a repo's `docs/` offline** — tables, Mermaid diagrams, KaTeX math
  and syntax-highlighted code all render with no build step and no network.
- **Reviewing generated notes & reports** — plans, postmortems, meeting notes,
  anything you keep as `.md`, in a calm PDF-like reading view.
- **Publishing** a folder of Markdown as a self-contained, offline static site
  with `mdserve build`.

## Screenshots

Three built-in themes — one toolbar button cycles them:

| Dark (default) | Light | Warm |
|:--:|:--:|:--:|
| ![Dark theme](screenshots/dark.png) | ![Light theme](screenshots/light.png) | ![Warm theme](screenshots/warm.png) |

## Features

A single-page Markdown reader: Markdown renders in the browser and the whole
front-end bundle is embedded, so it works **fully offline** — no CDN, no
network.

- **Reads the current directory** — a bare `mdserve` serves the folder you're
  standing in (free-port fallback if `127.0.0.1:8080` is taken, race-free via
  `net.Listen` on `:0`).
- **PDF-like reading view** — a centered page you can zoom (buttons, `Ctrl ±`,
  or `Ctrl`+wheel anchored at the cursor) and pan with the hand tool.
- **Three themes** — dark (default), light, warm; one button cycles them.
- **Folder tree + search** — collapsible directories with Google Material
  Symbols file/folder icons. Press `/` to filter by file name and search the text
  of every doc; click a match to jump to it.
- **Open one file** — `mdserve notes.md` serves its folder and opens that doc.
- **Works on a phone** — the file list and outline slide over the page.
- **Collapsible, resizable rails** — the file sidebar (`Cmd/Ctrl B`) and the
  outline (`` Cmd/Ctrl \ ``); widths and state persist in `localStorage`.
- **Auto outline** — a heading navigator with scroll-spy on the right.
- **In-page find** — `Cmd/Ctrl F`, highlight and step through matches.
- **Rich content** — GFM tables & task lists, syntax highlighting (highlight.js),
  Mermaid diagrams, footnotes, and KaTeX math (currency-safe), all from the
  embedded bundle.
- **Copy and zoom** — a copy button on every code block; click a diagram or image
  to view it full screen, then scroll to zoom and drag to pan.
- **Right-to-left ready** — any RTL script (Arabic, Persian, Hebrew, …) renders
  RTL automatically, per block — including the file tree, outline, and
  breadcrumb. Arabic & Persian ship embedded fonts; other scripts use the system
  font. Mixes with English, fully offline.
- **Remembers where you were** — per-doc scroll position is restored.
- **Live-reload** — the page polls for `.md` changes and re-renders in place.
- **Browser auto-open** (`--open`); a **colorized, columnar request log**
  (time · status · method · duration · path).
- **Static build** — `mdserve build` renders a self-contained, offline HTML
  tree (the vendor bundle is copied alongside). Its pages are the live reader:
  same sidebar, search, outline, themes, and find. `index.html` opens your default
  doc, and links between docs keep working from any folder or URL, or straight
  from disk.
- **Link checker** — `mdserve check` lists broken links, images, and `#anchors`
  between your docs, and exits with status 1 so it can guard CI.
- Path-traversal-safe; renders `.md` and serves local assets under the configured
  root. Symlinks that point outside that root are hidden, and skipped by `build`.
- **Safer with docs you didn't write** — hidden files (`.env`, `.git`) are never
  served or published, and JavaScript inside a Markdown file doesn't run, in the
  live reader or in a static build. An embedded page from the docs folder runs in
  a sandbox, and one from another site loads only when you click it. A build copies
  other files as they are, so an `.html` file in the docs folder still runs its own
  scripts when opened.
- **Clear about what it can't show** — a missing image, a broken diagram or
  formula, or a blocked script gets a small labeled notice in its place.

## Rich content, rendered offline

Docs render from the embedded vendor bundle — no CDN, no network, no build step:

- **Syntax highlighting** — fenced code blocks via highlight.js, with a real
  dark theme in dark mode.
- **Mermaid diagrams** — fence a block as ` ```mermaid `.
- **KaTeX math** — inline `$…$` or `\(…\)`, and display `$$…$$` or, on lines of
  its own, `\[…\]`. Prices like `$100` stay as text, so finance/crypto docs aren't
  mangled into math.
- **GFM** — tables, task lists, strikethrough, and autolinks.
- **GitHub alerts** — `> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` and
  `[!CAUTION]` render as colored callouts, in the live reader and static build.
- **Footnotes** — `[^1]` in the text and `[^1]: The note.` anywhere in the doc.
- **Right-to-left** — any RTL script (Arabic, Persian, Hebrew, …) flips to RTL
  automatically; each block picks its own direction, so LTR and RTL can mix in
  one doc, and the file tree, outline, and breadcrumb follow suit. Arabic &
  Persian use the embedded **Vazirmatn** (serif, and the sidebar and search) /
  **Noto Sans Arabic** (sans) faces; other RTL scripts use the system font. Fenced code stays left-to-right.
- **Local images & assets** referenced by a doc are served too, and copied into
  the static build.

````markdown
```mermaid
flowchart LR
  A[Markdown folder] --> B(mdserve) --> C[diagrams · math · highlighting]
```

Euler's identity, inline: $e^{i\pi} + 1 = 0$
````

## Install

No toolchain needed — grab a prebuilt binary:

```sh
curl -fsSL https://raw.githubusercontent.com/mostafa-re/mdserve/main/scripts/install.sh | sh
```

Detects your OS/arch and installs to `~/.local/bin`, and adds that dir to your
`PATH` (in your shell rc) when it isn't already there — no root needed. Override
the version or dir with `MDSERVE_VERSION` / `MDSERVE_BINDIR`; skip the PATH edit
with `MDSERVE_NO_MODIFY_PATH`. The installer and `mdserve update` check every
download against its published SHA-256.

### Homebrew

```sh
brew tap mostafa-re/mdserve https://github.com/mostafa-re/mdserve
brew install mostafa-re/mdserve/mdserve
```

Update it with `brew upgrade mdserve`; `mdserve update` leaves a Homebrew install
alone and tells you so.

### Releases

Every `vX.Y.Z` tag ships prebuilt archives — **macOS, Linux, Windows ×
amd64/arm64**, each with a SHA-256 sum — on the
[releases page](https://github.com/mostafa-re/mdserve/releases). Download the one
for your platform, unpack it, and put `mdserve` (or `mdserve.exe`) on your
`PATH`; on Windows use the `.zip`.

| OS | Arch | Asset |
|---|---|---|
| macOS | Apple Silicon | `mdserve_<tag>_darwin_arm64.tar.gz` |
| macOS | Intel | `mdserve_<tag>_darwin_amd64.tar.gz` |
| Linux | x86-64 | `mdserve_<tag>_linux_amd64.tar.gz` |
| Linux | ARM64 | `mdserve_<tag>_linux_arm64.tar.gz` |
| Windows | x86-64 | `mdserve_<tag>_windows_amd64.zip` |
| Windows | ARM64 | `mdserve_<tag>_windows_arm64.zip` |

### Update

```sh
mdserve update          # replace the running binary with the latest release
mdserve update --check  # only report whether a newer release exists
mdserve version         # release tag, or dev+<commit> for a source build
```

`mdserve version` and the serve startup banner print a release indicator next to
the version — a green `● latest` when you're up to date, or a yellow `● update
available: vX.Y.Z` (with the update command) when a newer release exists. The
check runs only for release builds, caches its result for ~24h, and fails
silently — so it never gets in the way of the offline-first workflow. Turn it off
with `--no-update-check` (serve) or `MDSERVE_NO_UPDATE_CHECK`.

<details><summary>Build from source (needs Go)</summary>

```sh
go install github.com/mostafa-re/mdserve@latest
```

</details>

## Usage

```sh
mdserve                                         # serve the current dir at 127.0.0.1:8080
mdserve notes.md --open                         # open one doc (serves its folder)
mdserve docs                                    # serve a folder
mdserve serve --dir docs --open                 # serve, free-port, open browser
mdserve serve --dir docs --addr :9000           # fixed port
mdserve build --dir docs --out site             # static HTML tree
mdserve check --dir docs                        # report broken links
mdserve serve --dir docs --default-doc plan/README.md   # custom landing doc
mdserve serve --exclude node_modules --exclude "*.private.md"  # hide paths
```

| flag | default | notes |
|---|---|---|
| `--dir` | `.` | directory of `.md` files (defaults to the current dir) |
| `--addr` | `127.0.0.1:8080` | loopback only; falls back to a free port if taken |
| `--default-doc` | `README.md` | doc opened at `/` (serve) and by `index.html` (build) |
| `--exclude` | — | glob(s) to hide dirs/files; repeatable & comma-separated |
| `--allow-host` | — | extra host name(s) to answer to; repeatable & comma-separated (serve) |
| `--open` | off | open the browser |
| `--no-reload` | off | disable live-reload polling (serve) |
| `--no-update-check` | off | skip the launch-time release check (serve) |
| `--no-cdn` | off | deprecated — assets are always embedded (no-op) |
| `--out` | — | output dir (build, required) |

`mdserve check` takes `--dir` (or a path) and `--exclude`. It prints one problem
per line as `file:line: link: reason`. It never contacts other sites, so external
links are not checked.

`--exclude` hides matching paths from the nav, direct URLs, and the static
build. It matches by path name (case-insensitively), not by symlink target, so
it's a convenience filter — not a security boundary. Hidden files and folders
(names starting with `.`) are always left out.

On a loopback address, mdserve answers only to `localhost` and IP addresses, so a
website you visit can't read your docs through your browser. If you reach it by
another name, such as through a local proxy, add `--allow-host docs.example`.

In the live reader, links and images resolve relative to the current document;
paths starting with `/` resolve from the served root. Absolute disk paths inside
`--dir` are mapped back to that root. Direct document URLs and directory links
work too; a directory opens its README, index/home, or first available document.

## Design

One static Go binary, **zero third-party dependencies** — pure standard library.
Markdown is rendered client-side by marked.js; the file tree (`/api/tree`), file
contents (`/raw`), search (`/api/search`), and change polling (`/api/poll`) are
tiny JSON/text endpoints. The front-end vendor bundle — marked, marked-footnote,
highlight.js, Mermaid, KaTeX (+ its fonts) — is embedded with `go:embed` and served from `/vendor/`, so both the live
reader and the static build work with no network. Live-reload is an mtime poll,
so behavior is identical across OSes. The static build puts each doc in that same
reader page, pre-rendered with a small, self-contained renderer (a GFM subset) in
`internal/markdown`.

The code is a thin `main` (CLI, version, self-update) over `internal/` packages:
`server` (HTTP endpoints + static build), `web` (the embedded reader UI and
vendor bundle), `markdown` (the static-build renderer), and `ansi` (terminal
coloring).

The library versions are pinned in `internal/web/package.json`; `make vendor`
copies the files from npm, and CI checks that they match.

## Use in a project

A Makefile target that shells out to the installed binary:

```make
doc:        ## Serve docs/ as HTML (free port, opens browser)
	@mdserve serve --dir docs --default-doc README.md --open
doc-build:  ## Render docs/ to docs/_site/
	@mdserve build --dir docs --out docs/_site
doc-check:  ## Fail on broken links between docs
	@mdserve check --dir docs
```

> [!WARNING]
> **Local docs only.** mdserve has no auth and renders raw repo Markdown; it
> binds for local browsing. Never run it as a public/deployed service.

## Development

```sh
make build              # build ./bin/mdserve (version stamped from git)
make install            # go install, version-stamped
make run                # build + serve the current dir, open the browser
make test               # run the suite
make vendor             # refresh the embedded JS/CSS from npm (needs node)
make                    # list all targets
```

## License

[MIT](LICENSE).
