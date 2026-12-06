#!/usr/bin/env nu
# Test the Go trainer and every Go lesson on the host:
#   - each lesson's solution passes `check`
#   - its starter files do not (a lesson that passes untouched teaches nothing),
#     and they compile (a learner starts from code that builds)
#   - for a "tests" lesson: the solution's tests fail on every mutant by a
#     failing test, not by a mutant that does not compile
#   - `lesson <nr>`, --hint and --solution render without errors
#   - every lesson has the files it names, and gofmt-clean Go
#
#   nu tracks/go/test-lessons.nu            # all lessons
#   nu tracks/go/test-lessons.nu 3 7        # only these
#
# Uses the host Go of the same version as the image (image/pins.nuon:
# go.host_url on x86-64, the image's own go.url on an arm64 host such as
# CI's arm64 runner), downloaded once into build/host-go/.

def host-go [root: path] {
    let pins = (open ($root | path join image pins.nuon) | get go)
    let rel = if $nu.os-info.arch == "aarch64" { { url: $pins.url, sha256: $pins.sha256 } } else { { url: $pins.host_url, sha256: $pins.host_sha256 } }
    let dir = ($root | path join build host-go)
    let bin = ($dir | path join bin go)
    if ($bin | path exists) and ((^$bin version) | str contains $"go($pins.version) ") { return ($dir | path join bin) }
    let tgz = ($root | path join build cache ($rel.url | url parse | get path | path basename))
    mkdir ($tgz | path dirname)
    if not ($tgz | path exists) or ((open --raw $tgz | hash sha256) != $rel.sha256) {
        print $"downloading ($rel.url)"
        http get --raw $rel.url | save --raw --force $tgz
    }
    if (open --raw $tgz | hash sha256) != $rel.sha256 { error make { msg: $"($tgz): SHA-256 mismatch" } }
    rm -rf $dir
    mkdir $dir
    ^tar -xzf $tgz -C $dir --strip-components=1
    $dir | path join bin
}

def main [...only: int] {
    let root = ($env.FILE_PWD | path dirname | path dirname)
    let track = ($root | path join tracks go)
    let training = ($track | path join rootfs opt training)
    let trainer = ($training | path join trainer.nu)
    let gobin = (host-go $root)
    # The trainer reads lessons from TRAINING_DIR/lessons; in the image they
    # are copied there, here they are linked.
    let tdir = (mktemp --directory)
    cp $trainer $tdir
    ^ln -s ($track | path join lessons) ($tdir | path join lessons)
    let gocache = ($root | path join build host-gocache)

    let run = {|work: path, code: string|
        let state = (mktemp --directory)
        let r = (with-env {
            TRAINING_DIR: $tdir, COURSE_WORK: $work, COURSE_STATE: $state, HOME: $work, NO_COLOR: "1",
            PATH: ($env.PATH | prepend $gobin), GOCACHE: $gocache, CGO_ENABLED: "0", GOTOOLCHAIN: "local",
            GOPROXY: "off", GOFLAGS: "", GOTELEMETRY: "off"
        } {
            ^$nu.current-exe --no-config-file --commands $"source '($tdir)/trainer.nu'; ($code)" | complete
        })
        rm -rf $state
        $r
    }

    mut failures = []
    let lessons = (ls ($track | path join lessons) | where type == dir | get name | sort)
    let goenv = { PATH: ($env.PATH | prepend $gobin), GOCACHE: $gocache, CGO_ENABLED: "0", GOTOOLCHAIN: "local", GOPROXY: "off", GOFLAGS: "" }
    for d in $lessons {
        let slug = ($d | path basename)
        let id = ($slug | split row "-" | first | into int)
        if not ($only | is-empty) and not ($id in $only) { continue }
        let meta = (open ($d | path join lesson.nuon))
        for f in $meta.files {
            for side in [starter solution] {
                if not ($d | path join $side $f | path exists) { $failures = ($failures | append $"($slug): ($side)/($f) missing") }
            }
        }
        if not (open --raw ($d | path join lesson.md) | str contains "## Assignment") {
            $failures = ($failures | append $"($slug): lesson.md has no '## Assignment'")
        }
        let unformatted = (^($gobin | path join gofmt) -l $d | lines)
        if not ($unformatted | is-empty) { $failures = ($failures | append $"($slug): not gofmt-clean: ($unformatted | str join ', ')") }

        # The solution passes.
        let work = (mktemp --directory)
        mkdir ($work | path join $slug)
        cp -r ...(glob ($d | path join solution "*")) ($work | path join $slug)
        let t0 = (date now)
        let good = (do $run $work $"check ($id)")
        let secs = ((date now) - $t0 | into int) / 1e9 | math round --precision 1
        if not ($good.stdout | str contains "Correct") {
            $failures = ($failures | append $"($slug) solution: ($good.stdout)($good.stderr)")
        }
        rm -rf $work

        # The starter compiles, and (tests lessons) every mutant compiles
        # against the solution's tests and fails one.
        let tmp = (mktemp --directory)
        cp -r ...(glob ($d | path join starter "*")) $tmp
        let b = (with-env $goenv { cd $tmp; ^go vet ./... | complete })
        if $b.exit_code != 0 { $failures = ($failures | append $"($slug) starter does not build: ($b.stderr)") }
        rm -rf $tmp
        if $meta.check.kind == "tests" {
            for m in (ls ($d | path join check mutants) | where type == dir | get name) {
                let tmp = (mktemp --directory)
                cp -r ...(glob ($d | path join solution "*")) $tmp
                cp -r ...(glob ($m | path join "*")) $tmp
                rm -f ($tmp | path join ABOUT)
                let r = (with-env $goenv { cd $tmp; ^go test -count=1 ./... | complete })
                if $r.exit_code == 0 or ($r.stdout | str contains "build failed") or ($r.stdout | str contains "setup failed") {
                    $failures = ($failures | append $"($slug) mutant ($m | path basename): not caught by a failing test: ($r.stdout | str substring 0..300)")
                }
                rm -rf $tmp
            }
        }

        # The starter does not pass.
        let work = (mktemp --directory)
        let bad = (do $run $work $"lesson ($id) | ignore; check ($id)")
        if ($bad.stdout | str contains "Correct") or $bad.exit_code != 0 {
            $failures = ($failures | append $"($slug) starter: should fail cleanly: ($bad.stdout)($bad.stderr)")
        }
        let shown = (do $run $work $"lesson ($id) --hint; lesson ($id) --solution; lesson")
        if $shown.exit_code != 0 { $failures = ($failures | append $"($slug) lesson: ($shown.stderr)") }
        rm -rf $work
        print $"($slug): (if ($failures | where ($it | str starts-with $slug) | is-empty) { 'ok' } else { 'FAIL' }) \(solution ($secs)s\)"
    }
    # --restart from inside the lesson's own directory (where `lesson N`
    # leaves the shell), with an edited file and an extra one.
    let work = (mktemp --directory)
    let r = (do $run $work "lesson 1 | ignore; 'gopackage main' | save --force main.go; 'x' | save extra.txt; lesson 1 --restart --yes | ignore; print (open --raw main.go); print (ls | get name | str join ',')")
    if not ($r.stdout | str contains 'fmt.Println("Hello, world!")') or ($r.stdout | str contains "extra.txt") or $r.exit_code != 0 {
        $failures = ($failures | append $"lesson --restart from the lesson directory: ($r.stdout)($r.stderr)")
    }
    rm -rf $work

    rm -rf $tdir
    if ($failures | is-empty) {
        print "ok"
    } else {
        $failures | each {|f| print -e $"FAIL ($f)" }
        exit 1
    }
}
