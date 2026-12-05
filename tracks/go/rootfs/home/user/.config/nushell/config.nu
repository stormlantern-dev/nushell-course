# Nushell config of the Go course user: everything below is plain Nushell.
# The look (colours, prompt, tables) is shared with the other tracks in
# /opt/course/look.nu; the trainer adds `lesson` and `check`.

source /opt/training/trainer.nu
source /opt/course/look.nu

# Go's own settings (CGO_ENABLED=0, GOTOOLCHAIN=local, GOPROXY=off) are in
# /usr/local/go/go.env, so they hold for every program, not only this shell.
$env.PATH = ($env.PATH | prepend [/usr/local/go/bin ($env.HOME | path join go bin)] | uniq)

# The image ships a build cache for the standard library packages the
# lessons use (scripts/build-image.nu). Go trims entries it has not used
# for 5 days, once a day, by the time in trim.txt: tell it it just did.
let trim = ($env.HOME | path join .cache go-build trim.txt)
if ($trim | path dirname | path exists) {
    try { date now | format date "%s" | save --force $trim }
}

# The welcome text, wrapped to the terminal's width.
def "course banner" [] {
    let cols = (course width)
    let width = ([$cols 64] | math min)
    let rule = ("" | fill --character "━" --width ($width - 2) | ansi gradient --fgstart '0x89dceb' --fgend '0xcba6f7')
    let say = {|text| print ($text | course wrap $cols) }
    print ""
    do $say $"(ansi { fg: $MOCHA.sky attr: b })\u{e627}  Welcome to the Go course!(ansi reset)"
    print $"  ($rule)"
    do $say $"(ansi { fg: $MOCHA.subtext })A real Linux with the Go (version-of-go) toolchain runs in your browser tab. Write code in the editor, run it here. This shell is Nushell.(ansi reset)"
    print ""
    let done = (course done | length)
    let next = (course next)
    if $done > 0 and $next != null {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Welcome back: ($done) of ($env.COURSE_TOTAL) done. Continue with (ansi { fg: $MOCHA.peach })lesson ($next)(ansi reset)."
    } else if $done > 0 {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Welcome back: all ($env.COURSE_TOTAL) lessons done. (ansi { fg: $MOCHA.peach })lesson reset(ansi reset) starts over."
    } else {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Pick a lesson on the left, or type (ansi { fg: $MOCHA.peach })lesson 1(ansi reset) to start."
    }
    print ""
}

def version-of-go [] { open --raw /usr/local/go/VERSION | lines | first | str replace "go" "" }

course banner
