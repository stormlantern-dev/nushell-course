#!/usr/bin/env nu
# Compare two course images (build/<track>.erofs) by content: every path's
# type, mode, owner, size, symlink target, a regular file's mtime and
# SHA-256, and the distro header. The Go image is reproducible except
# gopls's cache (~/.cache/gopls; NOTES.md, "Go in the guest"), so that
# directory is left out unless --with-gopls.
#
#   nu scripts/compare-images.nu build/go.erofs other/go.erofs
#
# Prints "same bytes", "same content" (apart from ~/.cache/gopls) or the
# differences, and fails in the last case. Needs podman; uses the pinned
# builder container (image/pins.nuon) for fsck.erofs.

def main [a: path, b: path, --with-gopls] {
    let root = ($env.FILE_PWD | path dirname)
    let pins = (open ($root | path join image pins.nuon))
    let a = ($a | path expand)
    let b = ($b | path expand)
    if (open --raw $a | hash sha256) == (open --raw $b | hash sha256) {
        print "same bytes"
        return
    }
    let prune = if $with_gopls { "" } else { "-path ./home/user/.cache/gopls -prune -o" }
    # One listing per image: path, type, mode, uid, gid, size, link target,
    # and for regular files their mtime and SHA-256.
    let script = $"
set -e
apt-get update -qq >/dev/null
DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends ($pins.builder.packages | where ($it | str starts-with erofs-utils) | first) >/dev/null
for n in a b; do
  mkdir -p /x/$n
  fsck.erofs --extract=/x/$n --preserve /in/$n.erofs >/dev/null
  cd /x/$n
  find . ($prune) -printf '%p %y %m %U %G %s %l\\n' | sort > /x/$n.meta
  find . ($prune) -type f -printf '%p %T@ ' -exec sha256sum {} \\; | awk '{print $1, $2, $3}' | sort > /x/$n.files
  head -c 136 /in/$n.erofs | od -An -v -tx1 | tr -d ' \\n' | cut -c1-32 > /x/$n.head
  head -c 136 /in/$n.erofs | od -An -v -tx1 | tr -d ' \\n' | cut -c65- >> /x/$n.head
done
cd /x
status=0
diff a.meta b.meta || status=1
diff a.files b.files || status=1
diff a.head b.head || status=1
exit $status
"
    let platform = if $nu.os-info.arch == "aarch64" { "linux/arm64" } else { "linux/amd64" }
    let r = (podman run --rm --platform $platform --network host -v $"($a):/in/a.erofs:ro" -v $"($b):/in/b.erofs:ro" $pins.builder.image sh -c $script | complete)
    if $r.exit_code == 0 {
        print (if $with_gopls { "same content" } else { "same content apart from ~/.cache/gopls" })
    } else {
        print $r.stdout
        print -e $r.stderr
        error make { msg: "the images differ" }
    }
}
