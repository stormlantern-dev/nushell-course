#!/usr/bin/env nu
# Print a hash of everything build/course.erofs is built from, for the
# release workflow's image cache (and to check locally what busts it).
#
#   nu scripts/image-key.nu            # the hash
#   nu scripts/image-key.nu --list     # the inputs it covers
#
# Inputs: scripts/build-image.nu itself; the pins build-image.nu reads
# (alpine, nushell, builder: the container image digest and its package
# versions, erofs_opts, source_date_epoch, uuid, distro; not the font,
# which the image does not use); and every file under image/rootfs/,
# hidden ones included, by path, mode and content. The build is
# reproducible, so the same key means the same image bytes.

def inputs [root: path] {
    let pins = (open ($root | path join image pins.nuon) | select alpine nushell builder erofs_opts source_date_epoch uuid distro)
    let script = ($root | path join scripts build-image.nu)
    let tree = (
        ls --all --long ...(glob ($root | path join image rootfs "**" "*") --no-dir)
        | where type == file
        | each {|f| { path: ($f.name | path relative-to $root), mode: $f.mode, sha256: (open --raw $f.name | hash sha256) } }
        | sort-by path
    )
    [
        { path: "image/pins.nuon (image keys)", mode: "", sha256: ($pins | to nuon | hash sha256) }
        { path: "scripts/build-image.nu", mode: "", sha256: (open --raw $script | hash sha256) }
        ...$tree
    ]
}

def main [--list] {
    let root = ($env.FILE_PWD | path dirname)
    let all = (inputs $root)
    if $list { return ($all | select path sha256 | update sha256 { str substring 0..11 }) }
    $all | each {|i| $"($i.path)\t($i.mode)\t($i.sha256)" } | str join "\n" | hash sha256
}
