#!/usr/bin/env nu
# Build the terminal's web font: JetBrainsMono Nerd Font Mono (regular,
# bold, italic, bold italic), subset to the characters a terminal and the
# course's prompt use, as woff2, into web/fonts/.
#
#   nu scripts/build-font.nu
#
# The output is committed (web/fonts/), so a site build does not need this.
# Needs podman; the archive is pinned in image/pins.nuon (font).

const CONTAINER = "nucourse-font-build"

# Text, in four faces: ASCII, Latin-1 and Latin Extended-A, general
# punctuation, currency, letterlike symbols, arrows, math operators, misc
# technical, box drawing, block elements, geometric shapes, misc symbols and
# dingbats (✓ ✗).
const TEXT_RANGES = [
    "U+0020-007E" "U+00A0-017F" "U+2000-206F" "U+20A0-20CF" "U+2100-214F"
    "U+2190-21FF" "U+2200-22FF" "U+2300-23FF" "U+2500-257F" "U+2580-259F"
    "U+25A0-25FF" "U+2600-26FF" "U+2700-27BF"
]
const FACES = [Regular Bold Italic BoldItalic]

# Nerd Font glyphs, in one regular face that the page lists after the text
# font (the browser falls back to it per character): Powerline and
# Powerline Extra, Seti-UI and Devicons (file types, languages), Font
# Awesome, Octicons. Codicons and Material Design are left out (size).
const ICON_RANGES = ["U+E0A0-E0D7" "U+E5FA-E6B7" "U+E700-E8EF" "U+F000-F2FF" "U+F400-F533"]

def --wrapped in-box [...cmd: string] {
    let r = (podman exec $CONTAINER ...$cmd | complete)
    if $r.exit_code != 0 { error make { msg: $"in container: ($cmd | str join ' ')\n($r.stdout)($r.stderr)" } }
    $r.stdout
}

def main [] {
    let root = ($env.FILE_PWD | path dirname)
    cd $root
    let pins = (open image/pins.nuon)
    let font = $pins.font
    mkdir build/cache
    let archive = $"build/cache/nerd-fonts-($font.version)-JetBrainsMono.tar.xz"
    if not ($archive | path exists) or ((open --raw $archive | hash sha256) != $font.sha256) {
        print $"downloading ($font.url)"
        http get --raw $font.url | save --raw --force $archive
    }
    let got = (open --raw $archive | hash sha256)
    if $got != $font.sha256 { error make { msg: $"($archive): SHA-256 ($got), pinned ($font.sha256)" } }

    podman rm --force $CONTAINER | complete | ignore
    podman run --detach --name $CONTAINER --network host $pins.builder.image sleep infinity | ignore
    try {
        in-box sh -c "apt-get update -qq" | ignore
        in-box env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends ...$font.packages | ignore
        in-box mkdir -p /in /out | ignore
        podman cp $archive $"($CONTAINER):/in/font.tar.xz"
        in-box tar -xJf /in/font.tar.xz -C /in | ignore
        let jobs = ($FACES | each {|f| {src: $f, out: $f, ranges: $TEXT_RANGES} } | append {src: Regular, out: Icons, ranges: $ICON_RANGES})
        for j in $jobs {
            (in-box pyftsubset $"/in/JetBrainsMonoNerdFontMono-($j.src).ttf"
                $"--unicodes=($j.ranges | str join ',')"
                "--layout-features=*" "--flavor=woff2" "--no-hinting" "--desubroutinize"
                $"--output-file=/out/JetBrainsMonoNerdFontMono-($j.out).woff2") | ignore
        }
        rm -rf web/fonts
        mkdir web/fonts
        for j in $jobs {
            podman cp $"($CONTAINER):/out/JetBrainsMonoNerdFontMono-($j.out).woff2" web/fonts/
        }
        podman cp $"($CONTAINER):/in/OFL.txt" web/fonts/OFL.txt
    } catch {|e|
        podman rm --force $CONTAINER | complete | ignore
        error make { msg: $e.msg }
    }
    podman rm --force $CONTAINER | complete | ignore
    print (ls web/fonts | select name size)
}
