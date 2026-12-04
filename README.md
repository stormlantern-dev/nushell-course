# Nushell course

An interactive [Nushell](https://www.nushell.sh/) course that runs entirely
in your browser. The page boots a real Linux kernel compiled to
WebAssembly ([unkernel](https://github.com/pithings/unkernel)), starts
Nushell in it, and draws the terminal with
[ghostty-web](https://github.com/coder/ghostty-web). There is no server
behind it: the host only serves static files, and nothing you type leaves
the tab.

```
keypress → ghostty-web → pty.write() ─┐
                                      ▼
            Web Worker: unkernel (Linux 7.3 in wasm, aarch64 user space)
                                      │  /usr/bin/nu + /opt/training/trainer.nu
                                      ▼
ghostty-web renders ← term.write() ← pty.output
```

Inside, the course is plain Nushell: `lesson 1` shows lesson 1, and
`check 1 { your pipeline }` runs your pipeline and compares its
*structured* result with the expected one.

[NOTES.md](NOTES.md) has what was measured and verified, the failure
modes, and why things are built the way they are.

## Requirements

To run it: a browser with JSPI (WebAssembly JavaScript Promise
Integration): Chrome/Edge 137+, Firefox 153+, Safari 27+. Other browsers
get a page that says what is missing.

To build it: Node 24+, [Nushell](https://www.nushell.sh/) (the build
scripts are Nushell; the tests expect the same version as the image,
0.117.0), and podman (rootless is fine) for the image build.

## Build and run

```nu
npm ci                          # unkernel, ghostty-web, playwright-core (tests)
nu scripts/build-image.nu       # build/course.erofs: Alpine + Nushell + course (~4 min; zstd level 22)
nu scripts/build-site.nu        # dist/: the static site
node scripts/serve.mjs dist     # http://localhost:8080/
```

`scripts/build-image.nu` downloads unkernel's Alpine image and Nushell's
static aarch64 build (pinned by SHA-256 in
[image/pins.nuon](image/pins.nuon), cached in `build/cache/`), extracts the
image in a throwaway Debian container, adds Nushell and
[image/rootfs/](image/rootfs/), and repacks it. The build is reproducible:
the same inputs give the same image bytes.

The terminal's font (JetBrainsMono Nerd Font Mono, subset to woff2) is
committed in `web/fonts/`; `nu scripts/build-font.nu` rebuilds it from the
pinned Nerd Fonts release.

`dist/` is the whole site. Apart from `index.html`, `og-image.jpg`,
`LICENSE` and `NOTICE.md`, every file sits in a directory named by a
hash of its contents (`app-<h>/`, `fonts-<h>/`, `vendor/unkernel-<h>/`,
`vendor/ghostty-web-<h>/`, `distros/course-<h>.erofs`), and `index.html`
names exactly that set, so a browser never runs files of two deploys
together; `build.json` lists the names. `--out` and `--image` build
elsewhere or from another image. Copy `dist/` to any static host. It needs HTTP Range
support for the image (every common static host has it) and no special
headers (see Hosting).

Page parameters, for testing: `?shell=sh` (a POSIX shell instead of nu),
`?worker=0` (kernel on the page's thread), `?mem=512` (guest MiB),
`?distro=URL` (another image), `?keys=1` (the touch key bar on any screen).

## Tests

```nu
nu tests/lessons.nu                          # every lesson's solution passes, wrong answers don't (host nu)
node tests/guest.mjs                         # boot the image in Node, drive nu on a pty like a learner
node tests/browser.mjs --browser chromium    # the page in a real browser, with timings
node tests/browser.mjs --browser firefox --isolate
node tests/deploy.mjs --a <old site> --b <new site>   # a deploy while the old one is cached
node tests/screenshots.mjs --label now      # build/look-now-*.png, desktop and 390 px
node tests/render-check.mjs                  # what the terminal draws: build/render-now.png
node tests/resize.mjs [--browser firefox]    # resizing (also during output) keeps the terminal alive and fitted
node tests/touch.mjs                         # swipe scrolling and the key bar, mobile emulation
```

`tests/browser.mjs` uses the system's `/usr/bin/chromium` or
`/usr/bin/firefox` (Firefox over WebDriver BiDi); `--exe` picks another.

## Layout

| Path | What |
| --- | --- |
| `web/` | the page: `index.html`, `main.js` (boot + terminal), `style.css` |
| `image/pins.nuon` | pinned inputs of the image |
| `image/rootfs/opt/training/trainer.nu` | `lesson` and `check` |
| `image/rootfs/opt/training/lessons.nuon` | the lessons |
| `image/rootfs/home/user/data/` | the course's data files (`~/data` in the guest) |
| `image/rootfs/home/user/.config/nushell/config.nu` | loads the trainer, prints the welcome |
| `web/fonts/` | the terminal's Nerd Font (woff2 subsets, OFL) |
| `scripts/` | image, font and site builds, the dev server, a Node smoke test |
| `tests/` | lesson, guest and browser tests |

## Writing lessons

Each lesson in `lessons.nuon` is a record:

```nu
{
  id: 3
  title: "Filtering rows with where"
  explanation: r#'Text. `code` is coloured, *word* is bold, and a line
starting with "> " is an example command, syntax-highlighted.'#
  assignment: "What to return."
  hint: "Shown by `lesson 3 --hint`."
  setup: "def ..."                 # optional: run before `check` in tests
  solution: "open data/services.csv | where language == \"Rust\" | get name"
  check: {
    expected: [auth, gateway, search]
    compare: exact                # exact | unordered | json | csv
    requires: some-command        # optional: a custom command that must exist
  }
}
```

`json` and `csv` lessons expect text and parse it before comparing, so
formatting does not matter. Run `nu tests/lessons.nu` after any change, and
rebuild the image.

## Progress

Which lessons a learner passed is kept across reloads, in their own
browser and nowhere else:

- **What:** `{"v": 1, "passed": [1, 2], "current": 3}`: a schema version,
  the ids of passed lessons and the lesson to continue with. Nothing else:
  no commands, no files, no history.
- **Where:** the browser's `localStorage`, under the single key
  `lessons/nushell/progress` (the course shares its origin with the blog).
  It never leaves the browser: the course sends nothing to any server.
- **How:** inside the guest, the trainer keeps the same record in
  `~/.local/share/nushell-course/progress.json`. When a `check` passes,
  when a lesson is opened and on `lesson reset`, it prints the record as a
  private escape sequence, `ESC ] 7737 ; nushell-course ; <json> BEL`. The
  page (`web/main.js`) takes that sequence out of the terminal output
  before the terminal sees it and stores the JSON. At the next visit the
  page writes the stored record into the guest before Nushell starts, so
  the prompt and `lesson` continue where the learner left off.
- **Bad data:** the page accepts only that shape; the trainer drops lesson
  ids that no longer exist. Corrupt or unknown data means a clean start,
  without an error. If `localStorage` is blocked, the course works as
  before, without saving.
- **Forgetting:** `lesson reset` asks for confirmation, then clears it in
  the guest and in the browser. Clearing the site's data in the browser
  removes it too.

## Hosting

The page works without cross-origin isolation, so GitHub Pages (which
cannot send COOP/COEP headers) is enough: unkernel then runs in a Web
Worker and talks to the page with `postMessage` instead of shared memory.
Measured boot times with and without isolation are in NOTES.md. With
COOP/COEP the kernel could use several CPUs; the course does not need
them. The course needs no network inside the guest, so no Wisp proxy.

The site works under any path: every URL the page, the worker and the SDK
fetch is relative to the page, and the page adds the trailing slash when it
is opened as `.../nushell` without one. Test it locally the way the blog
serves it:

```nu
node scripts/serve.mjs dist --prefix /lessons/nushell    # http://localhost:8080/lessons/nushell/
node tests/browser.mjs --base /lessons/nushell/
node tests/browser.mjs --base /lessons/nushell
```

### Link previews

`web/og-image.jpg` (1200×630) is the card shown when the course is shared.
`node scripts/og-image.mjs` makes it from the real terminal: it boots the
built site, runs a Nushell pipeline, screenshots it and renders
`scripts/og/card.html` around it, with the blog's storm picture
(`scripts/og/og-storm.jpg`) as background. Run it again when the terminal's
look changes; it also writes `build/og-card-1200.jpg` and
`build/og-card-500.png` (feed size) for review.

Link previews need absolute URLs, but the site is path-independent, so the
Open Graph and Twitter tags (`og:image`, `og:url`, `twitter:card`, …) are
added at build time from where the site will be served:

```nu
nu scripts/build-site.nu --site-url https://blog.stormlantern.nl/lessons/nushell/
```

`$env.SITE_URL` works too. Without it (local builds) the tags are left out;
the release workflow passes the blog's URL.

The largest file is the course image (about 18 MB), far below GitHub's
100 MB per-file limit.

### Releases, and how the blog uses them

Pushing a tag `v*` runs [.github/workflows/release.yml](.github/workflows/release.yml):
it tests the lessons, builds the image, boots it, builds the site, and
attaches two files to the GitHub release of that tag:

- `nushell-course-site.tar.gz`: the contents of `dist/` at the archive
  root (`index.html`, `main.js`, `vendor/`, `distros/`, …)
- `SHA256SUMS`: its SHA-256

The blog ([stormlantern-dev/blog](https://github.com/stormlantern-dev/blog))
serves the course at https://blog.stormlantern.nl/lessons/nushell/. Its
deploy workflow pins a release tag and the archive's SHA-256, downloads the
asset, checks it, and unpacks it into its own output:

```sh
curl -fsSLO https://github.com/stormlantern-dev/nushell-course/releases/download/v0.1.0/nushell-course-site.tar.gz
echo "<sha256 from SHA256SUMS>  nushell-course-site.tar.gz" | sha256sum -c -
mkdir -p dist/lessons/nushell
tar -xzf nushell-course-site.tar.gz -C dist/lessons/nushell
```

(`sh`, because it runs in the blog's CI.)

### Image cache

Building the image takes about 4 minutes in CI (zstd level 22), but it
only changes with its inputs, so the workflow caches `build/course.erofs`
under a key made by `nu scripts/image-key.nu`: a hash of
`scripts/build-image.nu`, the image's pins in `image/pins.nuon` (not the
font) and every file under `image/rootfs/` (path, mode, content).
`nu scripts/image-key.nu --list` shows what it covers. A release that
changes only the page, the font or the link card restores the image
instead of building it. The build is reproducible, so a restored image
is the same bytes a build would give.

The workflow also runs on pushes to `main` that touch the image's inputs,
which builds the image and saves the cache there: GitHub only lets a run
restore caches from its own ref or the default branch, so a cache saved
by one tag's run would not reach the next tag.

To force a fresh build, bump `IMAGE_CACHE_VERSION` (`v1` → `v2`) in the
workflow; it prefixes the key. Updating the course on the blog
means tagging a new release here and bumping the tag and hash there.

## License

The course's own code and text: MIT ([LICENSE](LICENSE)). The site ships a
GPL-2.0 Linux kernel, Alpine Linux packages, Nushell and ghostty-web under
their own licenses: see [NOTICE.md](NOTICE.md).
