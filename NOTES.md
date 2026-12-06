# Notes: what was measured and verified

(The repository was the Nushell course until 2026-12-05; it is now the
tech course, with Nushell and Go tracks. Sections before "Go in the
guest" were measured on the Nushell course, when its image was
`build/course.erofs`, its lesson test `tests/lessons.nu`, its site
`dist/`; now `build/nushell.erofs`, `tracks/nushell/test-lessons.nu`,
`dist/nushell/`.)

Facts for the README and the blog posts. Every number here was measured on
the date given, on the setup described; nothing is estimated unless it
says so. Where something was *not* verified, it says that too.

Measuring machine: x86-64 Linux (CachyOS, kernel 7.3), local server
(`scripts/serve.mjs`, no compression, no network latency). Browser numbers
are headless, driven by Playwright 1.65.2 (`tests/browser.mjs`), each run
in a fresh browser context (nothing cached).

## Versions

| Part | Version |
| --- | --- |
| unkernel (npm, kernel + SDK) | 0.3.0-261202-b033dc7 (Linux 7.3.4) |
| Guest distro | unkernel's Alpine Linux 3.24.4 image (`alpine-3.24.4-aa1e8647561e5a49`) |
| Nushell in the guest | 0.117.0, official `aarch64-unknown-linux-musl` static build |
| Go in the guest (Go track) | 1.27.4, official `linux/arm64` release |
| Monaco Editor (Go track) | 0.58.0, its AMD build |
| gopls (Go track) | v0.24.0, built from source with Go 1.27.4 for linux/arm64 |
| ghostty-web | 0.4.0 |

The task brief named unkernel v0.2.0; by 2026-12-04 npm's latest was
0.3.0-261202-b033dc7, which this uses.

## Browsers tested (2026-12-04)

| Browser | Engine version | Result |
| --- | --- | --- |
| Chromium (Arch Linux package), headless | 158.0.8127.88 | boots, `lesson 1`, right and wrong `check` work; isolated and not |
| Firefox (Arch Linux package), headless over WebDriver BiDi | 161.0 | same |
| Claude desktop app's built-in browser (Electron) | Chrome/156.0.8078.100 | boots; typed by hand: `lesson 1`, lesson rendering, `sh` spike |

No console errors in any of the 20 measured runs.

Not tested: Safari (no macOS/iOS device here), Edge, any phone, any
browser over a real network.

## Boot time

Time from navigation to nu's welcome text on screen, localhost, 5 runs
each in a fresh browser context, 2026-12-04 (`tests/browser.mjs`, results
in `build/measure-*.json` when the tests have run):

| Browser | Cross-origin isolated | Transport | Median | Runs (ms) |
| --- | --- | --- | --- | --- |
| Chromium 158 | no (GitHub Pages case) | `messages` | 862 ms | 896 871 862 806 840 |
| Chromium 158 | yes (COOP/COEP) | `shared` | 807 ms | 831 816 801 805 807 |
| Firefox 161 | no | `messages` | 897 ms | 1025 897 905 890 891 |
| Firefox 161 | yes | `shared` | 894 ms | 1065 894 889 893 898 |

Where the time goes (median page marks, Chromium 158, not isolated, ms
since the module started): ghostty-web ready 21, kernel compiled 105,
`createKernel()` resolved 138, nu spawned on its pty 412, nu's first
output 747. Firefox 161 not isolated: 12, 95, 114, 348, 731.

After the welcome text, `lesson 1` drew in about 60 ms (Chromium) and 85–105
ms (Firefox, earlier 3-run measurement); a `check` that opens the CSV took
180–186 ms in Chromium and 195–259 ms in Firefox, with one first-run
outlier of 1416 ms in Firefox.

These are localhost numbers: no network latency, no bandwidth limit, so
they measure the boot itself, not the download. Over a real connection
the download (below) dominates; not measured.

## Download size

What the server sent per boot (counted by `scripts/serve.mjs --log`,
worker requests included, identical in all 20 runs, 2026-12-04):

| File | Bytes sent | gzip -9 | brotli -q 11 |
| --- | --- | --- | --- |
| `vendor/unkernel/unkernel.wasm` (kernel) | 12,781,839 | 4,821,344 | 3,879,335 |
| `distros/course.erofs` (2 requests) | 17,924,096 | (zstd inside, does not shrink: 19.83 MB gzip for the earlier 19.9 MB image) | |
| `vendor/unkernel/_chunks/core.mjs` | 1,084,312 | 292,549 | 237,497 |
| `vendor/unkernel/web.mjs` | 688,971 | 222,549 | 178,609 |
| `vendor/ghostty-web/ghostty-web.js` (ghostty's wasm is inlined) | 681,918 | 192,901 | 156,481 |
| page (`index.html`, `main.js`, `style.css`, a 41-byte stub) | 7,216 | not measured | |
| **total** | **33,168,352** | | |

The image's 17,924,096 bytes are the 17,661,952-byte image plus a
262,144-byte head read (see The image). A host that gzips JS and wasm
would send about 23.5 MB (sum of the gzip column, the image as is, and the
page uncompressed); that is arithmetic from the table, not an observed
transfer. Whether GitHub Pages compresses `application/wasm` is not
verified.

## Hosting: cross-origin isolation is not needed

- unkernel runs in a Web Worker without `SharedArrayBuffer`: with
  `worker: true` on a page that is *not* cross-origin isolated, the SDK
  falls back to `postMessage` (`vm.transport` is `"messages"`); on an
  isolated page it uses shared memory (`"shared"`). Both boot and run the
  course (measured above, Chromium and Firefox).
- The kernel also runs on the page's own thread (`?worker=0`, transport
  `"inline"`): Chromium 158, welcome text after a median of 880 ms over 3
  runs (2026-12-04). The worker is the default so that a busy guest does not
  freeze the page.
- What isolation would add: several guest CPUs (`cpus` > 1 needs a
  cross-origin isolated page and a worker, per unkernel's README). The
  course runs one CPU.
- So GitHub Pages, which cannot set COOP/COEP headers, is enough. Not
  verified yet: an actual deployment to Pages (whether Pages compresses
  `application/wasm`, and its caching).
- The guest needs no network, so no Wisp proxy. The page passes no `net`
  option, and unkernel's networking is off unless one is passed.

## Hosting under a subpath (the blog: /lessons/nushell/)

- Every URL the page fetches is relative to the page: the import map and
  assets (`./…`), unkernel's kernel (resolved from its own module URL), its
  workers (inlined as blob URLs), and the image (`new URL("./distros/…",
  location.href)`). ghostty-web's wasm is inlined as a data URL; its
  fallback `/ghostty-vt.wasm` is absolute but was never requested.
- Opened without the trailing slash (`/lessons/nushell`), relative URLs
  resolve one level up. The page adds the slash itself (`location.replace`)
  and only then adds its stylesheet and module, so the preload scanner
  cannot fetch them from the wrong place: before that change the server
  logged 404s for `/lessons/style.css` and `/lessons/main.js`.
- Verified 2026-12-04 with `scripts/serve.mjs --prefix /lessons/nushell`
  (which, like a host without directory redirects, also answers the
  no-slash path) and `tests/browser.mjs --base ...`, which fails on any
  404: Chromium 158 at `/lessons/nushell/`, `/lessons/nushell` and `/`,
  Firefox 161 at `/lessons/nushell`; all booted, ran the lesson checks and
  the narrow-viewport check, with no 404s and no console errors.
- Largest file in `dist/`: the course image, 17.6 MB, so far below GitHub's
  100 MB per-file limit. The release archive (`tar | gzip -9` of `dist/`)
  is 23.5 MB and byte-identical between two packings.

## Image cache in CI (2026-12-04)

- Key: `course-image-<IMAGE_CACHE_VERSION>-<nu scripts/image-key.nu>`.
  Checked locally: the key stays the same after editing `web/main.js`,
  `web/style.css`, `web/index.html`, `README.md`, or the font pin; it
  changes after editing `lessons.nuon`, the hidden
  `.config/nushell/config.nu`, `data/services.csv`,
  `scripts/build-image.nu`, the mkfs options in `pins.nuon`, or adding a
  file under `image/rootfs/`.
- Same inputs, same bytes: two local builds were identical (`cmp`), and
  the image the v0.1.1 release workflow built on GitHub's runner was
  byte-identical to the local build of the same commit (SHA-256
  `bfd35d016a4fb499f3dd890e904140233fd4327a309fcdec90241a2a63cebae6`).
  So a cache hit gives the image a build would. (The Go image: apart from
  gopls's cache, see "Go in the guest".)
- Not yet verified: a real cache hit in CI (needs a push).
- The Go leg runs on GitHub's arm64 runner (`ubuntu-24.04-arm`, free
  for public repositories), where the cache warm-up container runs
  natively; the Nushell leg stays on x86-64. The builder container is
  pinned by its multi-arch index digest, so it is the same Debian release
  and packages on both.

## Deploys and cached files (2026-12-04)

- **Seen live** (after v0.1.2 went out, in Claude's in-app Chromium, on a
  browser that had loaded v0.1.1): the first reload failed with "distro:
  …/distros/course.erofs … server does not support Range requests" (under
  `astro preview`: "range 0-262143: longer than asked"); a second reload
  booted but showed 0/11 although localStorage held
  `{"v":1,"passed":[1,2],"current":3}`. The `main.js` that ran came from
  the browser cache (transferSize 0) and was v0.1.1's, without progress
  code; a no-store fetch returned the new one; `unkernel.wasm` revalidated
  (304).
- **Cause:** Pages sends `Cache-Control: max-age=600` and an ETag that
  changes with every deploy. For 10 minutes after a deploy a returning
  browser mixes cached old files with new ones. The image changed size
  (17,661,952 → 17,657,856 bytes), so cached and new range reads of the
  same `distros/course.erofs` disagreed, and an old `main.js` ran against
  the new image. Not specific to v0.1.2: every deploy could do this.
- **Fix:** every file the page loads, apart from `index.html`, has a name
  that changes with its content. `scripts/build-site.nu` puts each
  component in a directory named by a hash of its files, so relative
  imports inside keep working (unkernel loads its wasm and chunks from
  next to its own module): `app-<h>/` (`main.js`, `style.css`),
  `fonts-<h>/`, `vendor/unkernel-<h>/`, `vendor/ghostty-web-<h>/`, and
  the image as `distros/course-<h>.erofs`. `index.html` names exactly one
  such set: the importmap entries, the stylesheet and module its loader
  adds, and `<meta name="course-distro">`, which `main.js` boots from;
  `<meta name="course-build">` and `build.json` carry the build id.
  `og-image.jpg`, `LICENSE` and `NOTICE.md` keep their names. A browser
  can now only run one build's files together: an old cached
  `index.html` names old files, which either all come from its cache or
  are missing.
- **Recovery:** when the page's script fails to load, or the boot fails
  with a missing file or a range or size error, the page reloads once
  from the server with a one-off `?r=<time>` (which also gets past a
  cached `index.html`); with `?r=` present it does not reload again, and
  after a good boot the marker is removed from the address bar. A URL
  marker instead of sessionStorage, so it also works where storage is
  blocked.
- **Tests** (`tests/deploy.mjs`; `scripts/serve.mjs --pages-cache` sends
  `max-age=600`, an mtime-size ETag, `Last-Modified`, and 304), each
  serving A under `/lessons/nushell/`, then swapping to B in the same
  browser context, with progress stored:
  - A = a hashed build with the v0.1.1 image (17,657,856 bytes) and a
    changed `main.js`, B = this build (image 17,661,952 bytes). Reload:
    boots B, 2/11 restored, no console errors. Navigating again (cached A
    `index.html`): A's image is gone (404), exactly one recovery reload,
    boots B, 2/11. Chromium 158 and Firefox 161: passed.
  - A = the real v0.1.1 release (unhashed). Reload: boots B, 2/11, no
    console errors, Chromium 158 and Firefox 161.
  - A deploy whose own `index.html` names a missing file: one reload,
    then "could not load the course's files; reload the page to try
    again", no loop (Chromium 158 and Firefox 161).
- **Not covered:** a browser that cached v0.1.2's or an older
  `index.html` less than 10 minutes before the first deploy with this
  fix can still fail once when it navigates there: that old page has no
  recovery code (in the test, navigating with the v0.1.1 `index.html`
  cached showed the old error). It clears when the cache expires, or with
  a hard reload. Not tested: Safari, a deploy landing while a page is
  loading, and an HTTP cache that keeps parts of an image (range
  responses) longer than the rest.

## Lesson progress across reloads (2026-12-04)

- Stored: `{"v": 1, "passed": [ids], "current": id or null}` in
  `localStorage` under `lessons/nushell/progress` (the course shares the
  blog's origin, so it uses only this key). Nothing else, and it never
  leaves the browser.
- Guest to page: the trainer prints `ESC ] 7737 ; nushell-course ; <json>
  BEL` when a check passes, when a lesson is opened (so `current` follows
  the learner, not only passes: a small change to the brief, so that
  coming back resumes where they were reading) and on `lesson reset`. The
  page strips these sequences from the pty bytes (tested at every split
  point and byte by byte) before ghostty-web sees them. ghostty-web 0.4.0
  would ignore them anyway: written to the terminal directly, `A` +
  OSC 7737 + `B` showed `AB`, with BEL and with ST.
- Page to guest: at boot, before nu starts, the page writes the stored
  record to `~/.local/share/nushell-course/progress.json` with `vm.exec`.
  A file, not the read-only 9p mount from the split research, because the
  trainer updates it.
- Validation: the page accepts only the shape above (positive integer
  ids); the trainer drops ids of lessons that no longer exist. Bad data
  means a clean start without a message.
- Tests (`tests/browser.mjs`, Chromium 158 and Firefox 161, all passed):
  passing lessons 1 and 2 stores `{"v":1,"passed":[1,2],"current":3}`;
  after a reload the prompt shows `2/11` and `lesson` says "Continue with
  lesson 3"; `lesson reset` (confirmed) gives `0/11`, also after a
  reload; seeded corrupt JSON, version 2 and wrong types boot to `0/11`,
  and `passed: [1, 99], current: 42` to `1/11`; with `localStorage`
  throwing, the course boots and a check passes (`1/11`), with no page
  errors; the OSC never appears as text; no console errors. Also passed
  under `/lessons/nushell/` in Chromium.
- Boot time after the change, 3 runs each: Chromium 158 921–1,004 ms,
  Firefox 161 1,062–1,247 ms to the welcome text (single runs while the
  machine was busy measured up to 4.1 s; not representative).
- Not verified: Safari, private-browsing modes with real quota limits,
  and two tabs open at once (the last tab to save wins).

## Research: course content apart from the image (2026-12-04, not built)

Goal: a base image (Alpine + Nushell, changes only with its pins) and a
small course bundle (trainer, lessons, config, data) that changes often,
so a returning visitor does not download the image again after a lesson
update. Sources: unkernel 0.3.0's README and type declarations
(`node_modules/unkernel/dist/*.d.mts`), and tests in a scratch page.

| Option in unkernel 0.3.0 | Works? | Evidence |
| --- | --- | --- |
| `mounts` (host file system over 9p on vsock; plain object tree or `MemoryFs`) | **yes** | Scratch page, Chromium 158, worker mode, not cross-origin isolated: a 27.6 kB JSON bundle turned into an object tree and mounted read-only at `/opt/course`; `mount` shows `kw9p:fs1 on /opt/course type 9p (ro,…)`; the course user reads it; `check 1` passes when run from the mounted trainer and data; writes fail; `createKernel` resolved in 178 ms with the mount in place |
| Writing files after boot (`vm.exec("sh", ["-c", "cat > f"], { input })`) | yes | used for the Kitty graphics test; files land in the in-memory overlay; needs one exec per file (or a tar), before nu is spawned |
| A second block device (`disks`, e.g. `{ kind: "http", url }`) | possible, not tried | `CreateKernelOptions.disks` takes HTTP disks; the guest must mount it as root (`vm.exec(..., { user: "root" })`), and the bundle would need its own file system image build: more moving parts than `mounts` |
| Another initramfs (`initrd`) | no | the bundled initramfs is unkernel's base system that boots the distro (`initrd` doc: "Default: the one bundled into the kernel"); replacing it replaces the base |
| Kernel command line / environment | no (for files) | `cmdline` and spawn `env` carry short strings, not tens of kB of files |
| Distro as bytes or a `BlockDevice` | possible, not tried | `DistroSource = string \| URL \| DiskSpec \| BlockDevice`; would let the page feed the image from its own cache, but in worker mode disks are passed as specs the worker builds |

**How GitHub Pages caches** (blog.stormlantern.nl, measured 2026-12-04
with curl): every file gets `Cache-Control: max-age=600`; the ETag is
`"<mtime hex>-<size hex>"` (e.g. `6b129628-10d8000`: mtime 2026-12-04
10:30:00, the deploy time, not the archive's fixed mtime); a request with
`If-None-Match` gets `304`; Range requests get `206`; `unkernel.wasm` is
sent gzipped (4,888,508 bytes). Inferred, to be confirmed after the next
blog deploy: since the ETag is the deploy time, every redeploy changes
every ETag, unchanged files included. A lesson update needs a blog deploy
(a new pin), so after it a returning visitor re-downloads every file whose
10-minute cache expired, whatever its name. A content-hashed name alone
buys nothing on Pages: the HTTP cache still expires after 600 s and
revalidates by ETag.

**Bytes for a returning visitor after a lesson-only update** (gzip where
Pages compresses; image and kernel are what the release ships):

| Setup | Downloaded | Notes |
| --- | --- | --- |
| Today (one image) | about 24 MB | image 17.9 MB (incl. a 256 KiB head read), kernel 4.9 MB, JS 0.7 MB, fonts 0.44 MB |
| Split, Pages HTTP cache only | about 24 MB | the redeploy changes all ETags (inferred), so nothing revalidates to 304 |
| Split, plus an app-level cache of hashed files (a Service Worker serving image, kernel, vendored JS and fonts cache-first from Cache Storage, with Range support) | about 15 kB | page, `main.js`, CSS and the 8.8 kB gzipped bundle |

**Recommendation:** base image plus a course bundle mounted with
`mounts` (it works today, read-only, no guest changes beyond a stub
`config.nu` that sources `/opt/course/config.nu` and a `~/data` symlink),
and a Service Worker that caches content-hashed files forever. The split
alone gains nothing on Pages; the Service Worker is what turns the hashed
names into a saving.

**Risks:** whether unkernel's workers (created from blob URLs) have their
fetches intercepted by the page's Service Worker is not verified, and the
image is read with Range requests, which the Service Worker must answer
from the cached file. A broken or stale Service Worker can pin visitors to
an old version (needs a versioned cache and a clear update path). The
bundle must match the base (Nushell version): carry the base image's hash
in the bundle's manifest and refuse a mismatch. The 9p mount reuses
metadata for up to 1 s (read-only here, so harmless). Mounts add a vsock
round trip per file open (not measured for the course's few files).

## Go in the guest (2026-12-05)

The Go track runs the official Go 1.27.4 `linux/arm64` release in the
same emulated aarch64 user space as Nushell (unkernel's kwemu, with its
JIT tier). Measured in Node (unkernel's SDK, one CPU), x86-64 host.

**Timings in this section are single runs on a machine that was busy at
the time (it is also a CI build agent, and image builds ran alongside):
they show the order of magnitude, not a benchmark.** What is verified is
function: what works, and that it does with no errors.

**First spike** (toolchain mounted from the host over 9p into the stock
course image, 1024 MiB, empty build cache; `build/spike/`):

| Step | Time |
| --- | --- |
| `go version` | 94 ms |
| `go run .` (hello world, cold cache: compiles `fmt` and its dependencies, runtime included) | 215.7 s |
| `go run .` again, unchanged | 1.1 s |
| `go test ./...` (cold for `testing`) | 225.9 s |
| `go test -count=1` again | 3.6 s |
| `go vet ./...` (cold) | 30.1 s |
| `gofmt -l .` | 38 ms |

So the compiler works, and the cost is building the standard library:
about 70x slower than native here. With a warm cache, an edit costs only
the learner's own package. Second spike, a fresh VM with the saved cache
restored (512 MiB is enough): `go run .` after an edit 2.0–2.3 s,
`go build` 2.5–2.7 s, `go test -count=1` after an edit 3.9–5.2 s, the
binary itself 5 ms. The cache is portable between VMs: same toolchain,
same paths, same settings.

**So the image carries a build cache.** `scripts/warm-go-cache.sh`
builds the allowed standard library packages (tracks/go/LESSONS.md) and
builds, vets and tests every lesson's solution with its hidden checks,
then runs `gopls check` on every solution. Until 2026-12-06 this ran
inside the guest (a first pack of the image booted in Node); it now runs
in an arm64 container (native on CI's `ubuntu-24.04-arm` runner,
qemu-user on a PC) with the image's own `/usr/local/go` (pruned,
stripped, its go.env), its gopls and its lessons, at the image's paths
and file times, as uid 1000 with `HOME=/home/user`: what the cache keys
depend on. Checked in the guest on the result: `go build -x` in a fresh
`~/course/<lesson>` compiles only the lesson's own package (lessons 1, 6
and 27), `go vet -x` compiles nothing, and `tests/guest.mjs --track go`
passes. Warming took about 12 min under qemu on a busy machine (about
20 min in the guest). Cache keys depend on the exact settings, so they
are fixed for every go command in `/usr/local/go/go.env`
(`CGO_ENABLED=0`, `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off`), not
only in the shell. (The spike showed
the cost of a mismatch: switching on `-trimpath` rebuilt everything,
230 s.) Measured with lessons 1–2 only: warming 864 s (std packages
including `net/http`, then 53 s and 66 s for the two lessons), cache
107 MB.

**Keeping the cache valid.** Go touches a cache entry's mtime when it is
more than an hour old, and trims entries unused for 5 days, once a day,
going by `trim.txt` (`cmd/go/internal/cache/cache.go`). In an image whose
files all date from the build, the first would copy every entry a build
reads from the read-only erofs layer into the in-memory overlay, and the
second would delete most of the cache on first use. The image therefore
keeps per-file times (`mkfs.erofs --mkfs-time --preserve-mtime`): every
file at the build epoch, the cache's at 2100-01-01, which is never "older
than an hour" and never "unused for 5 days"; and `config.nu` writes the
current time into `trim.txt` at startup. For reproducible bytes the time
field at the end of each index entry (`v1 <id> <out> <size> <time>`) is
set to the build epoch, and `trim.txt` is left out.

**Reproducible entries (2026-12-06).** That was not enough: the same
inputs gave different Go images on GitHub's runner and locally (image
`gocourse-0.117.0-be14a178d3614a51`, SHA-256 `4dd1f006…` vs
`ebb464a2…`), and two local builds differed too, while the Nushell image
matched. Diffing the caches of two builds: every shared entry was
identical apart from that time field, but about 17 small entries had
different keys or existed in only one build. They were the go command's
module index (`go index v2`) for the lessons' work directories
(`/tmp/warm/<lesson>`), whose key hashes the name, size and mtime of
every file in the directory (`GODEBUG=gocachehash=1` shows it), and
which skips a directory with a file changed in the last ~2 s. Two things
varied: the copied lesson files carried the copy time, and in a lesson
with one main package `go build ./...` writes the executable (`hello`)
into the directory, so the `go vet` and `go test` runs after it indexed
a fresh mtime, or skipped the directory. Now `warm-go-cache.sh` sets
every work file to the build epoch and builds with `go build -o
/dev/null ./...`, so nothing is written there. gopls's work directories
(`~/course/<lesson>`) get the same epoch times.

With that, two builds gave identical Go build caches, but gopls's file
cache still differed. Its `analysis` (facts) and `typerefs` values
encoded Go maps in random iteration order (same size, same names,
different order): `typerefs`' `encode()` ranges over a map (upstream's
comment there: "move sort to encoder. Determinism is good"), and the
analysis summary's `actionMap` is written by gopls's frob codec in map
order. goimports's index has a random number in its name and a time
inside. The other kinds (export data, xrefs, method sets, tests,
diagnostics; 231 entries each) were identical. Dropping `analysis` and
`typerefs` made the image reproducible but cost the editor 2.5–3.5 s on
the first completion (`tests/ide.mjs`, Chromium, back to back: 2.8 s
with them, 5.3 s without; issue #3).

So the image's gopls is built from the pinned module source with
`image/gopls-deterministic.patch`: frob writes map entries sorted by
their encoded key, and typerefs encodes its classes sorted by name (the
decoder sorts anyway, so the order carries no meaning). Two warm runs of
the patched gopls then gave identical `typerefs`; `analysis` still
differed, and not only in order: the set of facts depends on the order
gopls analyses packages in (one run had a `ptrtoerror` fact for
`crypto/internal/fips140/aes.KeySizeError`, the other not), and an
analysis key covers its dependencies' results. The warm step therefore
leaves out the `analysis` entries (and the values only they used) and
`~/.cache/goimports`; gopls computes them in the guest when needed.
Everything else in gopls's cache, `typerefs` included, was identical
across the two runs (11 MB).

The last difference was mkfs.erofs's own: with `--mkfs-time
--preserve-mtime` every file keeps its time, but the packed file
(`-Efragments`' shared tail fragments, an internal inode) gets the
wall-clock time of the build; two builds with identical caches (c1, c2)
differed in exactly those 12 bytes (`dump.erofs --nid=<packed nid>`).
The Nushell image never had this, since `--all-time` gives every inode the
fixed time. `pack` in `build-image.nu` now sets that inode's mtime to the
build epoch after mkfs (`--packed-time`; the superblock checksum covers
only the superblock). With that, c1 and c2 were byte-identical.

That still left gopls's cache: two full builds of the final branch (d1,
d2) differed only inside `~/.cache/gopls`, where d2 had cached one more
package (`internal/syscall/execenv`). Six more gopls-only warm-ups (three
with `GOMAXPROCS=1`) showed that both the set of packages gopls
type-checks (`internal/syscall/unix`, `internal/syscall/execenv` some of
the time) and the keys of some packages (`crypto/internal/fips140/aes`,
`crypto/elliptic`: the same content under different keys) vary between
runs, single-threaded or not. That is deeper than map order. Without the
cache the first completion is ~11 s; with it (d1) 2.3–2.5 s in Chromium,
3.3 s in Firefox, the same as before (issue #3). Decided 2026-12-06: keep
the cache. **So the Go image is reproducible except `~/.cache/gopls`**:
`nu scripts/compare-images.nu a.erofs b.erofs` compares two images by
every path's type, mode, owner, size, link target, a file's mtime and
SHA-256, and the distro header (apart from its size fields), with that
directory left out; d1 and d2 were the same that way, and differed only in
gopls files with `--with-gopls`. A cached image in CI is as good as a
fresh build: same inputs, and only the selection of gopls's cached
results differs.

Across architectures: the same tree packed by the pinned builder on amd64
and on arm64 (qemu) gave images of the same size that differed only in
one directory's mtime, the extraction time of that test's own tree;
mkfs.erofs itself gives the same bytes on both.

**Toolchain size.** The release unpacks to 271 MB: `src/` 157 MB,
`pkg/tool/` 66 MB, `bin/` 19 MB. The image drops `src/cmd/` (the
toolchain's own sources), test files and `testdata/` (the go command
reads only the non-test sources of a package to compute its cache key),
`api/`, `doc/`, `misc/`, `test/`, and the `cgo`, `fix` and `preprofile`
tools, and strips the binaries (the release's tool ids come from its
version, not the binary, so stripping does not change cache keys).

**The image:** 80.5 MB with all 28 lessons and gopls (2026-12-06, d1;
before gopls 70.6 MB; Nushell's is 17.6 MB): the toolchain, gopls (28 MB)
plus a 119 MB Go build cache and a 10.3 MB gopls cache, zstd level 22.
Until 2026-12-05 (in-guest warming): 70.6 MB; warming took 1,411 s
(69.1 MB and 107 MB with lessons 1–2 only). Every lesson's solution also
passed `check` inside the guest for lessons 17 (four mutants, 19.6 s),
19, 21, 23, 26, 27 (`net/http`) and 28 (5–7 s each). Booted in Node from that
image (`tests/guest.mjs --track go`): `createKernel` 53 ms, welcome text
0.6 s after spawn, `lesson 1` 183 ms, a failing `check` 2.9 s, `go run .`
1.8 s, a passing `check` 2.3 s, `go test` 1.2 s, `check` of lesson 2
4.2 s.

**In the browser** (`tests/ide.mjs`, headless, localhost): passed in
Chromium 158 and Firefox 161 (over WebDriver BiDi), on the trial image
and in Chromium again on the full one. Chromium on the trial image: welcome text 1.8 s after navigation, lesson 1 in the editor
at 2.0 s; a failing Check 4.1 s, Run 3.1 s, a passing Check 4.1 s (the
times include saving through the guest and typing the command); after a
reload, progress and the edited `main.go` back in 2.8 s; no console
errors.

## Files: the Go editor and ~/course (2026-12-05)

- `~/course` is a `MemoryFs` on the page, mounted with `vm.mount()` before
  nu starts; it works with the kernel in a worker (the 9p server runs on
  the page). Files the guest writes appear in the MemoryFs at once
  (`onChange` fires; checked in Node and Chromium).
- **The other way is late:** a file the page writes into the MemoryFs is
  not seen by the guest at first. In Node: after a host write, `cat` in
  the guest still printed the old content (also after a shrink), and
  after 2.5 s the new one. The mount has `metatimeout=1000`, `cache=0x3`
  (`/proc/mounts`): the guest keeps attributes and pages for up to a
  second. A Run right after a save would build the old code.
- So the editor saves *through the guest*: `vm.exec("sh", ["-c",
  'cat > "$1"', ...], { input })`, which the guest's own page cache sees
  at once, and which lands in the MemoryFs over 9p like any guest write.
  Run and Check save every open file first, then type the command.
- The page keeps the MemoryFs's text files in `localStorage`
  (`lessons/go/files`, debounced 0.5 s; files over 64 kB, binary files
  such as `go build` output, and anything past 1 MB in all are left out)
  and fills a new MemoryFs from it before mounting at the next boot.
- Guest changes to an open file (`lesson 3 --restart`, `gofmt -w`) reach
  the editor through `onChange` (debounced 250 ms); a change that is the
  page's own save is recognised by its content and ignored, so typing is
  never overwritten by an echo of an older save.

## gopls in the editor (2026-12-06)

- gopls v0.24.0 cross-compiles for linux/arm64 with the host Go
  (`CGO_ENABLED=0`, 28 MB stripped) and runs in the guest as is. The page
  starts it with `vm.spawn(..., { pty: false })` and speaks LSP over the
  pipes (web/lsp.js); no pty, so no line discipline in the way.
- Probe in Node, cold cache, lesson-1-size module importing fmt:
  initialize 0.5 s; the first completion after `fmt.` 10.7 s (gopls
  type-checks fmt and its dependencies from source under the JIT); the
  next 25 ms; hover 0.6 s; diagnostics arrive. Peak RSS 149 MB of the
  768 MiB guest. Indicative only (busy machine).
- So the image build warms gopls's cache too: scripts/warm-go-cache.sh
  runs `gopls check` on every lesson's solution under ~/course/<slug>
  (where the page has the files) and ships ~/.cache/gopls with the Go
  build cache, mtimes in 2100 for the same reason: gopls's file cache
  also touches entries older than an hour and deletes those unused for 5
  days (internal/filecache).
- Each lesson directory is a module; gopls (rooted at ~/course) makes a
  view per go.mod of the open files. The editor sends the full text on
  every change (files are small), so completion sees unsaved text.
- Completion items carry `additionalTextEdits`: completing `strings.Fields`
  without the import adds `import "strings"`.
- Started 1.5 s after the shell's first prompt, not on touch devices
  (memory; `?lsp=1` forces it), `?lsp=0` turns it off; without gopls in
  the image or when it exits, the editor just has no completion.

## Focus and the clipboard (2026-12-06)

- With a mouse (`(hover: hover) and (pointer: fine)`), entering the editor
  or terminal pane moves the keyboard there (`pointerenter`), except
  while a button is held (a selection dragged across) or the lesson menu
  has the focus. Touch keeps tap-to-focus.
- ghostty-web 0.4.0 already copies a selection on mouse-up and on a
  double click (navigator.clipboard, so a secure context: localhost or
  https), lets Ctrl/Cmd+V (and Ctrl+Shift+V) through to the browser's
  paste, and its right-click menu has Copy and Paste. Added in main.js:
  Ctrl+Shift+C and Ctrl+Insert copy, Shift+Insert pastes
  (`clipboard.readText()`; Firefox asks with a small Paste button).

## Service Worker cache (2026-12-05)

`web/sw.js` keeps a build's files in Cache Storage, as recommended in
"Research: course content apart from the image" above (without the
split: each track still has one image).

- **What it serves:** the content-hashed files (`app-<h>/`, `fonts-<h>/`,
  `vendor/<name>-<h>/`, `distros/course-<h>.erofs`) cache-first; a name
  never means other bytes. `index.html` network-first, asked of the
  server (`cache: "no-cache"`, a 304 when unchanged; a reload stays
  unconditional), with the cached copy when there is no network.
- **Ranges:** the image is read with Range requests. The cache holds the
  whole file and a range is cut from it (206). On a miss the whole file is
  fetched once, without a Range, and every range waits for that download.
- **The kernel worker's fetches go through it:** unkernel's workers are
  blob-URL workers, and the open question in the research was whether the
  page's Service Worker sees their requests. It does (Chromium 158 and
  Firefox 161): with the worker in control, the server saw the kernel and
  the image fetched once on a first visit and not at all on the next.
- **Registration:** `index.html` registers it and waits (at most 3 s) until
  it controls the page before loading `main.js`, so the first visit's
  downloads already fill the cache. A hard reload is never controlled, and
  then the page does not wait. Without Service Workers (`?sw=0`, private
  windows where they are off) the page works as before.
- **Old builds:** after a good boot the page sends the worker its build's
  directories (`<meta name="course-files">`), and the worker drops other
  files in its scope.

Measured with `tests/sw.mjs` (served under `/lessons/<track>/` from a
local server, logged per response, single runs on a busy machine;
2026-12-05):

| Track, browser | First visit | Second visit | Offline | New build (another image) |
| --- | --- | --- | --- | --- |
| Nushell, Chromium 158 | 15 requests, 33.4 MB | 1 request (`index.html`), 7 kB | boots, 0 requests | `index.html` + the new image (17.7 MB); old image dropped |
| Go, Chromium 158 | 23 requests, 89.8 MB | 2 requests (`index.html`, `sw.js`), 12 kB | boots | `index.html` + the new image (70.6 MB); old image dropped |
| Go, Firefox 161 | the same | the same | boots | the same |

`tests/deploy.mjs` (a deploy while the old build is cached, Pages-like
cache headers) passes in both browsers with the worker. Case 2 (navigating
with the old `index.html` in the HTTP cache) now boots the new build
directly, with no recovery reload: the worker asks the server for
`index.html`. Without the `no-cache` the old build kept booting after a
deploy (its files were all in the worker's cache).

Not verified: GitHub Pages itself (the worker needs HTTPS there, which
Pages has), Safari, storage pressure (the browser may evict the cache; the
next visit then downloads again), two tabs of different builds at once.

## Failure modes (what the user sees)

- **No JSPI** (older browsers): the page calls unkernel's
  `checkSupport()` before loading anything large and shows "Your browser
  cannot run this course" with unkernel's reason, e.g.
  "WebAssembly.Suspending and WebAssembly.promising not defined (no JSPI)",
  and which browser versions work. How verified: *simulated*, by deleting
  `WebAssembly.Suspending` and `WebAssembly.promising` before the page's
  scripts ran in Chromium 158 (2026-12-04; screenshot in
  `build/screenshot-no-jspi.png` after running the test). Chromium 158
  ignores `--js-flags=--no-experimental-wasm-jspi` and
  `--disable-features=WebAssemblyJSPromiseIntegration` (JSPI has shipped),
  so a real JSPI-less engine was not tried.
- **The shell exits** (`exit`, or nu crashes): the status line says the
  session ended, and the terminal says to reload the page.
- **Typing before the prompt is back** (typeahead): the tty echoes the
  keys in cooked mode before nu's line editor takes over, so they appear
  twice (once plain, once in the prompt). It is how terminals behave; a
  human rarely hits it, a test driver that types instantly does.

## Terminal (ghostty-web 0.4.0): verified in the browser

- Kitty **keyboard** protocol: *not* active. ghostty-web's VT parser
  accepts the Kitty keyboard sequences, but its input handler never passes
  the flags to its key encoder (it only syncs DECCKM), and it encodes key
  presses only, no releases. Verified 2026-12-04 in the browser: after
  the app pushes Kitty flags (`CSI > 1 u`), Escape still sends `ESC` and
  Ctrl-A `0x01` (Kitty would send `CSI 27 u` and `CSI 97;5 u`), and the
  query `CSI ? u` gets no reply, so programs see no Kitty support and fall
  back. Nushell's `use_kitty_protocol` is off by default, so the course is
  unaffected.
- Kitty **graphics** protocol: *not supported*. The wasm parser has APC
  hooks but no image code (no graphics strings in `ghostty-vt.wasm`), and
  a Kitty graphics query (`ESC _ G a=q ...`) gets no reply.
- Cursor position report (`CSI 6 n`): answered (e.g. `ESC [2;5R`). This
  matters: Nushell's line editor asks for the cursor position before every
  prompt and reads key presses as the answer until one comes. A terminal
  that does not answer loses the first keys typed (seen in the Node test
  harness before it answered the query itself).
- Primary device attributes (`CSI c`): no reply.
- Input: ghostty-web reads `keydown` (plus composition and paste) and
  cancels `beforeinput`. Text that arrives only as an input event, without
  a keydown, is dropped: Claude's in-app browser "type text" action (CDP
  insertText) typed nothing, while key presses worked. **Android keyboards
  do exactly this** (reported 2026-12-04: no typing in Brave on Android,
  while an iPhone worked): Gboard sends keydown with keyCode 229
  ("Unidentified"), which ghostty-web ignores, and the text only in a
  `beforeinput`, which it cancels. First fix (v0.1.4): a capturing
  `beforeinput` listener sent the text and emptied the hidden textarea
  after each letter. Typing then worked on a real Android phone, but the
  keyboard's own edits did not (reported 2026-12-04): Gboard keeps its own
  copy of the word and, when a suggestion is picked, sends only the
  difference, so "lengg" + suggestion "length" became "lenggth".
  Now (`installSoftKeyboardInput`) the textarea is left to the keyboard as
  a normal text field: it holds what was typed on the shell's line since
  the last reset, and after each `input` the difference goes to the shell
  as DELs plus the new text (by code point, from the common prefix).
  ghostty-web's own beforeinput and composition handlers are kept out
  (stopPropagation in the capture phase, which does not cancel the edit).
  The textarea is emptied whenever the line changes outside it: Enter, any
  key ghostty-web handles itself (desktop keys, real Enter/Backspace keys),
  key-bar keys, paste. Backspace on an empty field is sent as a key. A word
  being composed now shows as it is typed. `tests/soft-keyboard.mjs` drives
  the keyboard's edits with trusted CDP IME events (`imeSetComposition`
  with a replacement range, then `insertText`), including the reported
  case: v0.1.5 fails it ("lengglength"), the new code passes, in Chromium
  158; Firefox 161 passes the cases it can drive (no CDP).
  Verified on a real Android phone (v0.1.6, 2026-12-04): typing, and
  picking a suggestion ("lengg" → "length") gives the suggested word.
- Scrollbar bug (found 2026-12-04, worked around in `web/main.js`):
  ghostty-web 0.4.0 draws its scrollbar inside the text area. It first
  fills a 14 px strip at the canvas's right edge with the background, which
  erases the last column of text (cells are 10 px wide), and the rows under
  it are not redrawn when the bar fades. The bar shows whenever the view
  scrolls, including the reflow after a resize, so text at the right edge
  vanished: loaded wide and narrowed to 390 px, the welcome read
  "running in y|ur browser" and "as its she|l.". The terminal's buffer and
  the guest pty (36 columns, checked with `stty size`) were right all along;
  only the drawing was wrong. The page now replaces `renderScrollbar` with
  a no-op (wheel and touch scrolling still work, there is just no bar).
  `tests/browser.mjs` narrows the viewport to 390x844 after boot and checks
  the pixels of every non-blank last-column cell: without the workaround it
  failed (blank "m" and "y"), with it it passes, in Chromium 158.
- Resize (reported 2026-12-04: "the tab can crash when you resize the
  window"). *The crash was not reproduced*: headless Chromium 158 and
  Firefox 161, 150 resizes (down to 60x60 px) with 1500 lines streaming,
  and 1200 drag-like resizes at DPR 2 with 3000 lines of scrollback: no
  crash, no page error, and no growth (ghostty wasm memory 7.4 → 7.6 MiB,
  JS heap flat). What was found: the FitAddon's `fit()` ignores every call
  for 50 ms after a resize, so the last size of a drag could be dropped
  (terminal left at 41 columns in a box with room for 97), and each frame
  of a drag reflowed the scrollback and sent nu a SIGWINCH. `installFit`
  now waits until the size has held for 80 ms and applies it directly.
  `tests/resize.mjs` checks both browsers. If the crash comes back, the
  reporter's browser, OS and device are what is missing.
- Touch (reported 2026-12-04: no scrolling with a finger). ghostty-web
  0.4.0 scrolls on wheel events only. `installTouchScroll` turns a vertical
  swipe into scrollback movement (momentum after release; arrow keys in the
  alternate screen, like the wheel); a touch under 8 px stays a tap, which
  focuses the terminal. `#terminal` has `touch-action: none`. Only a tap
  opens the keyboard (reported 2026-12-05: a swipe opened it too): the
  handler cancels `touchstart` and `touchend`, so neither the browser nor
  ghostty-web's own touchend focuses anything, and focuses the textarea
  itself on a tap (blur first if it has the focus, so a keyboard closed
  with the back gesture comes back). Taps no longer reach ghostty-web as
  clicks; nothing is lost, its links open on Ctrl/Cmd+click only.
  v0.1.7 still opened the keyboard when the finger lifted after a swipe
  (reported 2026-12-05): the textarea had the focus from page load, just
  without a keyboard, and Android shows it on the next touch. Now touch
  screens get no focus at load, and a swipe drops a focus that has no
  keyboard (`keyboardShown()`: the viewport well below the tallest seen
  at this width); with the keyboard up, a swipe keeps it.
- Key bar: on `(pointer: coarse)` screens (or `?keys=1`) two rows that
  share the screen's width: Esc, Tab, sticky Ctrl, ^C, arrows; and
  `| $ { } ( ) [ ] ' "`, which phone keyboards hide past their first
  symbol page. (v0.1.5 had one scrolling row; on a phone the keys on the
  right were cut off, reported 2026-12-04. `tests/touch.mjs` now checks
  every key is in view at 393 and 320 px.) Buttons cancel `pointerdown`, so the textarea
  keeps the focus and the soft keyboard stays open; the viewport's
  `interactive-widget=resizes-content` puts the bar right above the
  keyboard (Chrome on Android; Safari ignores it). Ctrl applies to the next
  input on its way to the pty, so it works for soft-keyboard text too.
  `tests/touch.mjs` (Chromium mobile emulation, CDP touch events) checks
  swipe, momentum, a swipe leaving the focus alone, tap, every kind of
  key, and Ctrl+c stopping `sleep`.
  *Not yet verified on a real phone.*
- Box-drawing characters are drawn from the font, so Nushell's table
  borders show small gaps between lines at the default line height.

## What ghostty-web 0.4.0 draws (verified 2026-12-04)

Each item was written into the page's terminal (`tests/render-check.mjs`,
headless Chromium 158, 2x pixel ratio, screenshots in
`build/render-*.png`) and checked against the renderer's source
(`node_modules/ghostty-web/dist/ghostty-web.js`). A cell carries only a
code point, foreground and background RGB, flags (bold, italic, underline,
strikethrough, inverse, invisible, blink, faint), width, hyperlink id and
grapheme length; each cell is painted on its own with `fillText`.

| Feature | Draws? | Evidence |
| --- | --- | --- |
| True colour (24-bit) and 256 colours | yes | seen |
| Bold, italic, bold italic | yes | seen (the font's faces) |
| Dim (faint) | yes | seen (drawn at 50 % alpha) |
| Strikethrough, inverse | yes | seen |
| Blink | no | seen static; the flag is only exposed through the buffer API |
| Underline styles (double, curly `4:3`, dotted, dashed) | no | all drawn as one plain line; the cell has a single underline flag |
| Underline colour (SGR 58) | no | drawn in the text colour; the cell has no underline colour |
| OSC 8 hyperlinks | partly | hover draws a blue underline (seen); Ctrl/Cmd-click calls `window.open` in the source, but three ways of clicking in headless Chromium did not reach it, so opening is *not* verified |
| Ligatures | no | `->`, `=>`, `!=` stay separate with JetBrains Mono, which has them: cells are drawn one by one |
| Box drawing and block elements as shapes | no | drawn from the font; with JetBrains Mono the joins between rows show small gaps |
| Powerline and Nerd Font glyphs | yes, from the font | seen with the bundled Nerd Font; tofu without it |
| Wide characters, emoji | yes | `日本語` and an emoji take two cells |
| Kitty graphics | no | see Terminal above: no image code, no reply to a query |
| Kitty keyboard protocol | no | see Terminal above |

So the course uses colour, bold/italic/dim, Powerline segments and Nerd
Font icons, and no images, styled underlines or ligatures.

## The look: font and Nushell config (2026-12-04)

- Font: JetBrainsMono Nerd Font **Mono** from Nerd Fonts v3.5.1 (OFL-1.1),
  the "Mono" build so icons fit one cell. `scripts/build-font.nu` subsets
  it with fonttools into woff2 (committed in `web/fonts/`): four text faces
  (Latin, punctuation, arrows, box drawing, blocks, symbols) of 37.7, 38.8,
  40.0 and 41.3 kB, and one icon face (Powerline, Seti, Devicons, Font
  Awesome, Octicons; regular only) of 285.4 kB, which the page lists second
  so the browser falls back to it per character. Together 443 kB, about
  1.3 % of a boot's 33 MB. Before splitting text from icons the four faces
  were 460 kB each (1.85 MB).
- The page waits for all five faces (`document.fonts.load`) before it opens
  the terminal, which measures its cell size once: 38 ms after ghostty-web
  was ready in Chromium 158 on localhost (one run).
- Nushell's config (`image/rootfs/home/user/.config/nushell/config.nu`,
  plain Nushell, no starship): a Powerline prompt (last exit status, cwd,
  lesson progress) with `❯` on its own line, a duration on the right when a
  command took 1 s or more, `rounded` tables, a Catppuccin Mocha
  `color_config` (values and syntax highlighting), a banner with an
  `ansi gradient` rule, and `with-icons`, a pipeline command that adds an
  icon column to `ls` output (`ls data | with-icons`), so `ls` stays a plain
  table.
- Lesson text and the banner are word-wrapped by the trainer to the
  terminal's width (visible width, ANSI codes not counted), so a 390 px
  phone screen (36 columns) breaks between words instead of inside them.
  Nushell truncates wide tables itself (`...`).

## The image

- Built by `scripts/build-image.nu`: unkernel's Alpine erofs image is
  extracted, Nushell and the course files are added, and the tree is
  repacked as erofs (zstd level 22, 1 MiB clusters, fragments, dedupe) with
  unkernel's 136-byte `KWDISTRO` header, prefetch = the whole image (one
  request instead of hundreds of range reads). The server saw two requests
  for the image per boot, totalling the image size plus 262,144 bytes: a
  256 KiB read of the head (header and superblock), then the whole image,
  so the first 256 KiB come down twice.
- Reproducible: two builds from the same inputs gave byte-identical images
  (2026-12-04, `cmp`), image `nucourse-0.117.0-2df54634fa3e669c`, 17,661,952 bytes, SHA-256
  `9a38c601e5059ec8eca82760d0d78a55f05285ab673da93ed28dc00cde6c1158`.
- Why Debian's erofs-utils: unkernel's image is zstd-compressed, and
  Alpine 3.24's erofs-utils 1.9 has no zstd (lz4, lz4hc, deflate only);
  Debian trixie's 1.8.6 has it.
- Why Nushell's own build and not `apk add nushell`: Alpine 3.24 community
  has 0.104.1, which also pulls in OpenSSL and SQLite; the release build is
  static and current.
- Nushell's aarch64 binary is 82 MB as released (not stripped); stripping
  the symbol table makes it 47 MB, about 13 MB with plain `zstd -19`.
- Compression vs size (same tree): zstd level 15 → 19.9 MB image, built in
  1:20; level 22 → 17.6 MB, built in 3:36; `nu -c` startup in the guest
  unchanged (484 ms vs 521 ms, one run each, Node). mkfs.erofs refuses
  clusters above 1 MiB.
- In Node (unkernel's SDK, 2026-12-04): `createKernel()` with the image
  ~40–130 ms, `nu -c 'version'` ~0.5 s, interactive nu's welcome text
  0.35 s after `spawn()`, `lesson 1` ~60 ms, a `check` ~110–170 ms.

## Decisions and reasons

- **No bundler.** The page is three files plus an import map that points at
  the npm packages' ESM files, copied as they are. unkernel finds its
  `unkernel.wasm` next to its entry (`import.meta.url`) and inlines its
  workers as blob URLs, so it needs no bundler support; fewer moving parts
  to explain in a blog post.
- **nu on a pty via `vm.spawn("nu")`**, not on the console: each pty has
  its own size (`resize()` sends SIGWINCH), and kernel log lines never mix
  into the terminal.
- **Lessons compare structured data**, not text: `check` runs the
  learner's closure and compares the value with `==`. JSON/CSV lessons ask
  for text and parse it first, so layout and whitespace do not matter.
  Ranges are normalised to lists. Answers run from `$HOME`, so `data/...`
  works after a `cd`.
- **Course text in English** (Dirk, 2026-12-04). The design's Dutch names
  were renamed too (Dirk, 2026-12-04): the command `les` is now `lesson`
  and `lessen.nuon` is `lessons.nuon`; `check` stays. Measurements above
  that mention `lesson 1` were taken when the command was still called
  `les`; only the name changed.
- **A fictional dataset** (services and HTTP requests), so no lesson can go
  stale or be factually wrong.
- **CSV booleans are strings** in Nushell 0.117 (`healthy: "true"`), and
  `where healthy` then silently returns nothing. Lesson 5 teaches this
  instead of hiding it, and its fix is `into bool healthy`, which makes the
  column real booleans (Dirk, 2026-12-04: comparing with the string
  `"true"` undersells structured data). Lesson 8's solution and the link
  card's pipeline use the same conversion.
