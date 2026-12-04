#!/usr/bin/env nu
# Build build/course.erofs: unkernel's stock Alpine image plus Nushell and
# the course files (image/rootfs/), repacked as a zstd erofs image with
# unkernel's distro header.
#
#   nu scripts/build-image.nu
#
# Needs podman (rootless is fine) and network access for the first run.
# Inputs are pinned in image/pins.nuon and checked by SHA-256; the build is
# reproducible (same inputs → same image bytes). Downloads are cached in
# build/cache/.

const CONTAINER = "nucourse-image-build"

def sha256-of [path: path] { open --raw $path | hash sha256 }

def fetch-pinned [url: string, dest: path, sha: string] {
    if not ($dest | path exists) or (sha256-of $dest) != $sha {
        print $"downloading ($url)"
        http get --raw $url | save --raw --force $dest
    }
    let got = (sha256-of $dest)
    if $got != $sha {
        error make { msg: $"($dest): SHA-256 ($got), pinned ($sha)" }
    }
}

# Run a command in the build container; fail loudly.
def --wrapped in-box [...cmd: string] {
    let r = (podman exec $CONTAINER ...$cmd | complete)
    if $r.exit_code != 0 {
        error make { msg: $"in container: ($cmd | str join ' ')\n($r.stdout)($r.stderr)" }
    }
    $r.stdout
}

# The 136-byte KWDISTRO header unkernel's SDK reads from the first bytes of
# an image (guest/README.md upstream: magic, version 1, header length, u64
# size, u64 prefetch, 32-byte distro name, 64-byte image id, u64
# background). The erofs superblock starts at 1024, so bytes 0..1023 are free.
def distro-header [size: int, prefetch: int, distro: string, image: string] {
    let le = {|n, width|
        let b = ($n | into binary)          # 8 bytes, little-endian
        $b | bytes at 0..<($width)
    }
    let pad = {|s, width|
        let b = ($s | into binary)
        if ($b | bytes length) >= $width { error make { msg: $"($s) longer than ($width) bytes" } }
        $b | bytes add --end (1..($width - ($b | bytes length)) | each { 0x[00] } | bytes collect)
    }
    bytes build ("KWDISTRO" | into binary) (do $le 1 4) (do $le 136 4) (do $le $size 8) (do $le $prefetch 8) (do $pad $distro 32) (do $pad $image 64) (do $le 0 8)
}

def main [] {
    let root = ($env.FILE_PWD | path dirname)
    cd $root
    let pins = (open image/pins.nuon)
    mkdir build/cache

    # 1. Inputs, verified against the pins.
    let alpine = $"build/cache/($pins.alpine.image).erofs"
    fetch-pinned $"https://github.com/pithings/unkernel/releases/download/v($pins.alpine.unkernel_version)/($pins.alpine.file)" $alpine $pins.alpine.sha256
    let nu_tgz = $"build/cache/nu-($pins.nushell.version)-aarch64-unknown-linux-musl.tar.gz"
    fetch-pinned $pins.nushell.url $nu_tgz $pins.nushell.sha256

    # The image id names the inputs: Alpine image, Nushell, the course tree,
    # and how it is packed.
    let tree_hash = (
        glob image/rootfs/**/* --no-dir
        | sort
        | each {|f| $"($f | path relative-to $root)\n(sha256-of $f)\n" }
        | str join
        | hash sha256
    )
    let id_hash = ([$pins.alpine.sha256 $pins.nushell.sha256 $tree_hash ($pins.erofs_opts | to nuon) ($pins.builder | to nuon)] | str join "\n" | hash sha256 | str substring 0..15)
    let image_id = $"($pins.distro)-($pins.nushell.version)-($id_hash)"
    print $"image id: ($image_id)"

    # 2. A throwaway container with erofs-utils (zstd) and an aarch64 strip.
    podman rm --force $CONTAINER | complete | ignore
    podman run --detach --name $CONTAINER --network host $pins.builder.image sleep infinity | ignore
    try {
        in-box sh -c "apt-get update -qq" | ignore
        in-box env DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends ...$pins.builder.packages | ignore
        in-box mkdir -p /in /out | ignore
        podman cp $alpine $"($CONTAINER):/in/alpine.erofs"
        podman cp $nu_tgz $"($CONTAINER):/in/nu.tar.gz"
        podman cp image/rootfs $"($CONTAINER):/in/rootfs"

        # 3. The stock tree, as root inside the container so that owners
        # (root, and uid 1000 for /home/user) survive.
        in-box fsck.erofs --extract=/stage /in/alpine.erofs | ignore

        # 4. Nushell, stripped of its symbol table (82 → 47 MB).
        in-box tar -xzf /in/nu.tar.gz -C /in --strip-components=1 $"nu-($pins.nushell.version)-aarch64-unknown-linux-musl/nu" $"nu-($pins.nushell.version)-aarch64-unknown-linux-musl/LICENSE" | ignore
        in-box aarch64-linux-gnu-strip -o /stage/usr/bin/nu /in/nu | ignore
        in-box chmod 755 /stage/usr/bin/nu | ignore
        in-box mkdir -p /stage/usr/share/licenses/nushell | ignore
        in-box cp /in/LICENSE /stage/usr/share/licenses/nushell/LICENSE | ignore
        in-box sh -c "grep -qx /usr/bin/nu /stage/etc/shells || echo /usr/bin/nu >> /stage/etc/shells" | ignore

        # 5. The course files: root-owned, read-only for the learner, except
        # the user's own config directory.
        in-box chown -R 0:0 /in/rootfs | ignore
        in-box chmod -R u=rwX,go=rX /in/rootfs | ignore
        in-box cp -a /in/rootfs/. /stage/ | ignore
        in-box chown -R 1000:1000 /stage/home/user | ignore

        # 6. Identity: a distro name of its own keeps a data disk's changes
        # apart from stock Alpine's, and the image id names this build.
        in-box sh -c $"printf '%s\\n' ($pins.distro) > /stage/usr/lib/kw-distro" | ignore
        in-box sh -c $"printf '%s\\n' ($image_id) > /stage/usr/lib/kw-image" | ignore

        # 7. Pack. zstd with 1 MiB physical clusters compresses the nu binary
        # close to plain zstd; fixed time and UUID make it reproducible.
        (in-box mkfs.erofs --quiet ...$pins.erofs_opts
            -L kwroot $"-T($pins.source_date_epoch)" --all-time $"-U($pins.uuid)"
            /out/course.erofs /stage) | ignore
        rm -f build/course.erofs
        podman cp $"($CONTAINER):/out/course.erofs" build/course.erofs
    } catch {|e|
        podman rm --force $CONTAINER | complete | ignore
        error make { msg: $e.msg }
    }
    podman rm --force $CONTAINER | complete | ignore

    # 8. The distro header. The whole image is the prefetch: a boot reads
    # most of it anyway (nu is most of the image), and one request beats
    # hundreds of range reads.
    let body = (open --raw build/course.erofs)
    let size = ($body | bytes length)
    let header = (distro-header $size $size $pins.distro $image_id)
    $header | bytes add --end ($body | bytes at 136..) | save --raw --force build/course.erofs.tmp
    mv -f build/course.erofs.tmp build/course.erofs

    let sha = (sha256-of build/course.erofs)
    { file: build/course.erofs, size: $size, sha256: $sha, image: $image_id } | to json | save --force build/course.json
    print $"build/course.erofs ($size | into filesize) sha256 ($sha)"
}
