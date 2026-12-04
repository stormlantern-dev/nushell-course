#!/usr/bin/env nu
# Assemble the static site in dist/: the page, the vendored unkernel and
# ghostty-web files from node_modules, and the distro image(s).
#
#   nu scripts/build-site.nu                 # needs build/course.erofs (scripts/build-image.nu)
#   nu scripts/build-site.nu --with-alpine   # also ship unkernel's stock Alpine image (spike)
#   nu scripts/build-site.nu --site-url https://blog.stormlantern.nl/lessons/nushell/
#
# --site-url (or $env.SITE_URL) is where the site will be served. Link
# previews need absolute URLs (og:image, og:url), so the Open Graph and
# Twitter tags are only added when it is given; everything else in the site
# stays relative and works under any path.

# The link preview tags, for a site served at `url` (ending in "/").
def social-meta [url: string] {
    let esc = {|s| $s | str replace --all "&" "&amp;" | str replace --all '"' "&quot;" | str replace --all "<" "&lt;" }
    let title = "Learn Nushell in your browser"
    let desc = "An interactive Nushell course: a real Linux and Nushell running in your browser tab. No install, no server."
    let alt = "Link card: \"Learn Nushell in your browser\" and blog.stormlantern.nl/lessons/nushell, beside the course terminal running a Nushell pipeline over services.csv and its result as a rounded table, on the teal storm picture of the Stormlantern blog."
    let image = $"($url)og-image.jpg"
    [
        $'<meta property="og:type" content="website">'
        $'<meta property="og:site_name" content="Stormlantern">'
        $'<meta property="og:title" content="(do $esc $title)">'
        $'<meta property="og:description" content="(do $esc $desc)">'
        $'<meta property="og:url" content="(do $esc $url)">'
        $'<meta property="og:image" content="(do $esc $image)">'
        $'<meta property="og:image:type" content="image/jpeg">'
        $'<meta property="og:image:width" content="1200">'
        $'<meta property="og:image:height" content="630">'
        $'<meta property="og:image:alt" content="(do $esc $alt)">'
        $'<meta name="twitter:card" content="summary_large_image">'
        $'<meta name="twitter:title" content="(do $esc $title)">'
        $'<meta name="twitter:description" content="(do $esc $desc)">'
        $'<meta name="twitter:image" content="(do $esc $image)">'
        $'<meta name="twitter:image:alt" content="(do $esc $alt)">'
    ] | each {|t| $"  ($t)" } | str join "\n"
}

# The first 12 hex digits of a hash over a directory's files (relative path
# and content), so the name changes exactly when a file in it changes.
def dir-hash [dir: path] {
    glob ($dir | path join "**" "*") --no-dir
    | sort
    | each {|f| $"($f | path relative-to $dir)\n(open --raw $f | hash sha256)\n" }
    | str join
    | hash sha256
    | str substring 0..11
}

# Replace `from` by `to` in a text file; fail if `from` is not there.
def replace-in [file: path, from: string, to: string] {
    let text = (open --raw $file)
    if not ($text | str contains $from) { error make { msg: $"($file): no ($from)" } }
    $text | str replace --all $from $to | save --raw --force $file
}

# Every file the page loads, apart from index.html itself, gets a name that
# changes with its content: one directory per component, named
# <name>-<hash>, so the files inside keep their relative imports (unkernel
# finds its wasm and chunks next to its own module). index.html names
# exactly one such set, so a browser that mixes a cached index.html, cached
# files and new files after a deploy cannot load parts of two builds
# (NOTES.md, "Deploys and cached files").
def main [--with-alpine, --site-url: string, --out: path = "dist", --image: path = "build/course.erofs"] {
    let root = ($env.FILE_PWD | path dirname)
    cd $root
    if not ("node_modules/unkernel" | path exists) { npm ci }
    let out = ($out | path expand)
    let stage = $"($out).stage"
    rm -rf $out $stage
    mkdir $out $stage

    # Stage each component under its plain name.
    mkdir $"($stage)/unkernel/_chunks" $"($stage)/ghostty-web" $"($stage)/app" $"($out)/vendor" $"($out)/distros"
    # unkernel: the browser entry, its chunks and the kernel. The GL and
    # Vulkan renderers (virgl.*, kwvk-naga.wasm) are left out: they load only
    # when a guest program uses GL or Vulkan, which the course never does.
    let uk = "node_modules/unkernel"
    cp $"($uk)/dist/web.mjs" $"($uk)/dist/unkernel.wasm" $"($stage)/unkernel/"
    cp ...(glob $"($uk)/dist/_chunks/*.mjs") $"($stage)/unkernel/_chunks/"
    cp $"($uk)/LICENSE" $"($uk)/LICENSE-MIT" $"($uk)/THIRD-PARTY.md" $"($stage)/unkernel/"
    let gw = "node_modules/ghostty-web"
    cp $"($gw)/dist/ghostty-web.js" $"($gw)/dist/ghostty-vt.wasm" $"($gw)/LICENSE" $"($stage)/ghostty-web/"
    # ghostty-web.js imports this Node fallback; it must exist to resolve.
    cp $"($gw)/dist/__vite-browser-external-2447137e.js" $"($stage)/ghostty-web/"
    cp -r web/fonts $"($stage)/fonts"

    # Name them by content. The fonts first: style.css refers to them.
    let fonts = $"fonts-(dir-hash $"($stage)/fonts")"
    mv $"($stage)/fonts" $"($out)/($fonts)"
    cp web/main.js web/style.css $"($stage)/app/"
    replace-in $"($stage)/app/style.css" 'url("./fonts/' $"url\(\"../($fonts)/"
    let app = $"app-(dir-hash $"($stage)/app")"
    mv $"($stage)/app" $"($out)/($app)"
    let unkernel = $"vendor/unkernel-(dir-hash $"($stage)/unkernel")"
    mv $"($stage)/unkernel" $"($out)/($unkernel)"
    let ghostty = $"vendor/ghostty-web-(dir-hash $"($stage)/ghostty-web")"
    mv $"($stage)/ghostty-web" $"($out)/($ghostty)"
    if not ($image | path exists) { error make { msg: $"($image) missing; run nu scripts/build-image.nu" } }
    let distro = $"distros/course-(open --raw $image | hash sha256 | str substring 0..11).erofs"
    cp $image $"($out)/($distro)"
    rm -rf $stage

    # index.html names exactly this set.
    let names = { app: $app, fonts: $fonts, unkernel: $unkernel, ghostty: $ghostty, distro: $distro }
    let build = ($names | to json --raw | hash sha256 | str substring 0..11)
    cp web/index.html web/og-image.jpg LICENSE NOTICE.md $out
    let html = $"($out)/index.html"
    replace-in $html '"./vendor/unkernel/web.mjs"' $'"./($unkernel)/web.mjs"'
    replace-in $html '"./vendor/ghostty-web/ghostty-web.js"' $'"./($ghostty)/ghostty-web.js"'
    replace-in $html '"./style.css"' $'"./($app)/style.css"'
    replace-in $html '"./main.js"' $'"./($app)/main.js"'
    replace-in $html '<meta name="course-build" content="dev">' $'<meta name="course-build" content="($build)">'
    replace-in $html '<meta name="course-distro" content="./distros/course.erofs">' $'<meta name="course-distro" content="./($distro)">'
    { build: $build, ...$names } | to json | save --force $"($out)/build.json"

    let url = ($site_url | default ($env.SITE_URL? | default ""))
    if ($url | is-not-empty) {
        if not ($url =~ '^https?://') { error make { msg: $"--site-url must be an absolute http(s) URL, got ($url)" } }
        let url = if ($url | str ends-with "/") { $url } else { $"($url)/" }
        let marker = "  <!-- social-meta:"
        let text = (open --raw $html)
        if not ($text | str contains $marker) { error make { msg: "web/index.html has no social-meta marker" } }
        let start = ($text | str index-of $marker)
        let end = ($text | str substring $start.. | str index-of "-->") + $start + 3
        $"($text | str substring ..<$start)(social-meta $url)($text | str substring $end..)" | save --raw --force $html
        print $"social meta tags for ($url)"
    }

    if $with_alpine {
        let alpine = (node -e 'import("unkernel").then(m => m.fetchDistro("alpine")).then(p => console.log(p))' | str trim)
        cp $alpine $"($out)/distros/alpine.erofs"
    }
    print $"build ($build): ($names | values | str join ', ')"
}
