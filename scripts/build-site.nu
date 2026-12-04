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

def main [--with-alpine, --site-url: string] {
    let root = ($env.FILE_PWD | path dirname)
    cd $root
    if not ("node_modules/unkernel" | path exists) { npm ci }

    rm -rf dist
    mkdir dist/vendor/unkernel/_chunks dist/vendor/ghostty-web dist/distros

    cp web/index.html web/main.js web/style.css web/og-image.jpg dist/
    cp -r web/fonts dist/fonts

    let url = ($site_url | default ($env.SITE_URL? | default ""))
    if ($url | is-not-empty) {
        if not ($url =~ '^https?://') { error make { msg: $"--site-url must be an absolute http(s) URL, got ($url)" } }
        let url = if ($url | str ends-with "/") { $url } else { $"($url)/" }
        let marker = "  <!-- social-meta:"
        let html = (open --raw dist/index.html)
        if not ($html | str contains $marker) { error make { msg: "web/index.html has no social-meta marker" } }
        let start = ($html | str index-of $marker)
        let end = ($html | str substring $start.. | str index-of "-->") + $start + 3
        let before = ($html | str substring ..<$start)
        let after = ($html | str substring $end..)
        $"($before)(social-meta $url)($after)" | save --raw --force dist/index.html
        print $"social meta tags for ($url)"
    }

    # unkernel: the browser entry, its chunks and the kernel. The GL and
    # Vulkan renderers (virgl.*, kwvk-naga.wasm) are left out: they load only
    # when a guest program uses GL or Vulkan, which the course never does.
    let uk = "node_modules/unkernel"
    cp $"($uk)/dist/web.mjs" $"($uk)/dist/unkernel.wasm" dist/vendor/unkernel/
    cp ...(glob $"($uk)/dist/_chunks/*.mjs") dist/vendor/unkernel/_chunks/
    cp $"($uk)/LICENSE" $"($uk)/LICENSE-MIT" $"($uk)/THIRD-PARTY.md" dist/vendor/unkernel/

    let gw = "node_modules/ghostty-web"
    cp $"($gw)/dist/ghostty-web.js" $"($gw)/dist/ghostty-vt.wasm" $"($gw)/LICENSE" dist/vendor/ghostty-web/
    # ghostty-web.js imports this Node fallback; it must exist to resolve.
    cp $"($gw)/dist/__vite-browser-external-2447137e.js" dist/vendor/ghostty-web/

    if ("build/course.erofs" | path exists) {
        cp build/course.erofs dist/distros/
    } else {
        print -e "warning: build/course.erofs missing; run nu scripts/build-image.nu"
    }
    if $with_alpine {
        let alpine = (node -e 'import("unkernel").then(m => m.fetchDistro("alpine")).then(p => console.log(p))' | str trim)
        cp $alpine dist/distros/alpine.erofs
    }

    cp LICENSE NOTICE.md dist/
    print (ls -s dist/distros dist/vendor/unkernel/unkernel.wasm | select name size)
}
