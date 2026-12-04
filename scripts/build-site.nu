#!/usr/bin/env nu
# Assemble the static site in dist/: the page, the vendored unkernel and
# ghostty-web files from node_modules, and the distro image(s).
#
#   nu scripts/build-site.nu                 # needs build/course.erofs (scripts/build-image.nu)
#   nu scripts/build-site.nu --with-alpine   # also ship unkernel's stock Alpine image (spike)

def main [--with-alpine] {
    let root = ($env.FILE_PWD | path dirname)
    cd $root
    if not ("node_modules/unkernel" | path exists) { npm ci }

    rm -rf dist
    mkdir dist/vendor/unkernel/_chunks dist/vendor/ghostty-web dist/distros

    cp web/index.html web/main.js web/style.css dist/
    cp -r web/fonts dist/fonts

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
