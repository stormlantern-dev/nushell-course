# Notice

The course's own code and text (`web/`, `scripts/`, `tests/`,
`image/rootfs/`) are MIT-licensed: see [LICENSE](LICENSE).

The built site (`dist/`) also ships other people's software, each under its
own license. Distributing the site distributes these binaries too.

## In the page

| Component | Version | License | Source |
| --- | --- | --- | --- |
| unkernel JavaScript SDK (`vendor/unkernel/*.mjs`) | 0.3.0-261202-b033dc7 | MIT | https://github.com/pithings/unkernel/tree/v0.3.0-261202-b033dc7 |
| unkernel kernel bundle (`vendor/unkernel/unkernel.wasm`): Linux 7.3.4 with unkernel's `arch/wasm` patches, the kwemu aarch64 emulator, and a small base system (Alpine's static busybox, unkernel's tools) | 0.3.0-261202-b033dc7 | GPL-2.0-only (Linux, busybox); GPL-2.0-or-later (unkernel's own code) | same tag; kernel patches in `kernel/patches/linux`, build with `./setup.sh` |
| ghostty-web (`vendor/ghostty-web/`), including Ghostty's VT parser compiled to wasm | 0.4.0 | MIT | https://github.com/coder/ghostty-web, https://github.com/ghostty-org/ghostty |
| JetBrainsMono Nerd Font Mono (`fonts/`, subset to woff2 by `scripts/build-font.nu`): JetBrains Mono with the Nerd Fonts glyph set | Nerd Fonts 3.5.1 | SIL Open Font License 1.1 (`fonts/OFL.txt`) | https://github.com/ryanoasis/nerd-fonts, https://github.com/JetBrains/JetBrainsMono |

unkernel's own notices for third-party code are in
`vendor/unkernel/THIRD-PARTY.md`, and its licenses in
`vendor/unkernel/LICENSE` (GPL-2.0) and `vendor/unkernel/LICENSE-MIT`.

## In the course image (`distros/course.erofs`)

The image is unkernel's Alpine Linux 3.24.4 image
(`alpine-3.24.4-aa1e8647561e5a49`) with Nushell and the course files added.
No other packages are added or removed.

| Component | Version | License |
| --- | --- | --- |
| Nushell (`/usr/bin/nu`, the official static `aarch64-unknown-linux-musl` release build, symbol table stripped) | 0.117.0 | MIT (`/usr/share/licenses/nushell/LICENSE`); its Rust dependencies keep their own licenses |
| alpine-baselayout, alpine-baselayout-data | 3.7.2-r1 | GPL-2.0-only |
| alpine-keys | 2.6-r0 | MIT |
| alpine-release | 3.24.4-r0 | MIT |
| apk-tools, libapk | 3.0.9-r0 | GPL-2.0-only |
| busybox, busybox-binsh, ssl_client | 1.37.0-r31 | GPL-2.0-only |
| ca-certificates-bundle | 20261020-r0 | MPL-2.0 AND MIT |
| doas | 6.8.2-r8 | ISC |
| doas-sudo-shim | 0.2.0-r0 | ISC |
| libcrypto3, libssl3 (OpenSSL) | 3.5.9-r0 | Apache-2.0 |
| musl | 1.2.6-r3 | MIT |
| musl-utils | 1.2.6-r3 | MIT AND BSD-2-Clause AND GPL-2.0-or-later |
| scanelf | 1.3.9-r1 | GPL-2.0-only |
| zlib | 1.3.2-r1 | Zlib |
| unkernel's guest files in the image (`/usr/lib/kw*`, `/etc/profile.d/kw-*`) | 0.3.0-261202-b033dc7 | GPL-2.0-or-later |

Package versions and licenses are read from the image's
`/lib/apk/db/installed`. Alpine's sources for these packages are in
[aports](https://gitlab.alpinelinux.org/alpine/aports) (branch `3.24-stable`)
and on Alpine's distfiles mirrors; Nushell's at
https://github.com/nushell/nushell/tree/0.117.0.

## GPL source code

The kernel, busybox, apk-tools and other GPL-2.0 components above are
distributed in binary form. Their complete corresponding source is
available from the upstream locations listed above (unkernel at tag
`v0.3.0-261202-b033dc7`, Alpine aports `3.24-stable`).
