# Nushell config of the course user: everything below is plain Nushell.
# The look (colours, prompt, tables) is shared with the other tracks in
# /opt/course/look.nu; the trainer adds `lesson` and `check`.

source /opt/training/trainer.nu
source /opt/course/look.nu

# The welcome text, wrapped to the terminal's width.
def "course banner" [] {
    let cols = (course width)
    let width = ([$cols 64] | math min)
    let rule = ("" | fill --character "━" --width ($width - 2) | ansi gradient --fgstart '0xcba6f7' --fgend '0x89b4fa')
    let say = {|text| print ($text | course wrap $cols) }
    print ""
    do $say $"(ansi { fg: $MOCHA.mauve attr: b })\u{f120}  Welcome to the Nushell course!(ansi reset)"
    print $"  ($rule)"
    do $say $"(ansi { fg: $MOCHA.subtext })This is a real Linux running in your browser, with Nushell as its shell. Nothing runs on a server, and nothing you do here leaves this tab.(ansi reset)"
    print ""
    let done = (course done | length)
    let next = (course next)
    if $done > 0 and $next != null {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Welcome back: ($done) of ($env.COURSE_TOTAL) done. Continue with (ansi { fg: $MOCHA.peach })lesson ($next)(ansi reset), or type (ansi { fg: $MOCHA.peach })lesson(ansi reset) for the list."
    } else if $done > 0 {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Welcome back: all ($env.COURSE_TOTAL) lessons done. (ansi { fg: $MOCHA.peach })lesson reset(ansi reset) starts over."
    } else {
        do $say $"(ansi { fg: $MOCHA.green })\u{f02d}(ansi reset)  Type (ansi { fg: $MOCHA.peach })lesson(ansi reset) for the lessons, or (ansi { fg: $MOCHA.peach })lesson 1(ansi reset) to start."
    }
    do $say $"(ansi { fg: $MOCHA.blue })\u{f07c}(ansi reset)  Try (ansi { fg: $MOCHA.peach })ls data | with-icons(ansi reset): your own command, in a pipeline."
    print ""
}

course banner
