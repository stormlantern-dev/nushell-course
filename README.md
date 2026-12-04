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

`dist/` is the whole site: copy it to any static host. It needs HTTP Range
support for the image (every common static host has it) and no special
headers (see Hosting).

Page parameters, for testing: `?shell=sh` (a POSIX shell instead of nu),
`?worker=0` (kernel on the page's thread), `?mem=512` (guest MiB),
`?distro=URL` (another image).

## Tests

```nu
nu tests/lessons.nu                          # every lesson's solution passes, wrong answers don't (host nu)
node tests/guest.mjs                         # boot the image in Node, drive nu on a pty like a learner
node tests/browser.mjs --browser chromium    # the page in a real browser, with timings
node tests/browser.mjs --browser firefox --isolate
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
| `scripts/` | image and site builds, the dev server, a Node smoke test |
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

## Hosting

The page works without cross-origin isolation, so GitHub Pages (which
cannot send COOP/COEP headers) is enough: unkernel then runs in a Web
Worker and talks to the page with `postMessage` instead of shared memory.
Measured boot times with and without isolation are in NOTES.md. With
COOP/COEP the kernel could use several CPUs; the course does not need
them. The course needs no network inside the guest, so no Wisp proxy.

## License

The course's own code and text: MIT ([LICENSE](LICENSE)). The site ships a
GPL-2.0 Linux kernel, Alpine Linux packages, Nushell and ghostty-web under
their own licenses: see [NOTICE.md](NOTICE.md).
