# Nushell config of the course user: everything below is plain Nushell.
#
# The page's font is JetBrainsMono Nerd Font Mono, so the prompt can use
# Powerline and Nerd Font glyphs. Colours are Catppuccin Mocha
# (https://catppuccin.com/palette), like the page.

const MOCHA = {
    rosewater: "#f5e0dc" mauve: "#cba6f7" red: "#f38ba8" peach: "#fab387"
    yellow: "#f9e2af" green: "#a6e3a1" teal: "#94e2d5" sky: "#89dceb"
    blue: "#89b4fa" lavender: "#b4befe" text: "#cdd6f4" subtext: "#a6adc8"
    overlay: "#6c7086" surface1: "#45475a" surface0: "#313244" base: "#1e1e2e"
}

# Nerd Font glyphs (Powerline and Font Awesome code points)
const GLYPH = {
    sep: "\u{e0b0}"        # powerline arrow
    folder: "\u{f07c}"     # folder-open
    book: "\u{f02d}"       # book
    ok: "\u{f00c}"         # check
    fail: "\u{f00d}"       # times
    clock: "\u{f017}"      # clock
}

$env.config.show_banner = false
$env.config.history.file_format = "plaintext"
$env.config.table.mode = "rounded"
$env.config.table.index_mode = "auto"
$env.config.footer_mode = "never"
$env.config.datetime_format.normal = "%Y-%m-%d %H:%M"

# How values look: on the dark theme, by type (and syntax highlighting of
# what you type: the shape_* keys).
$env.config.color_config = {
    separator: $MOCHA.surface1
    leading_trailing_space_bg: { bg: $MOCHA.surface0 }
    header: { fg: $MOCHA.mauve attr: b }
    row_index: { fg: $MOCHA.overlay }
    empty: $MOCHA.overlay
    hints: $MOCHA.overlay
    string: $MOCHA.text
    int: $MOCHA.peach
    float: $MOCHA.peach
    filesize: $MOCHA.sky
    duration: $MOCHA.teal
    datetime: $MOCHA.lavender
    range: $MOCHA.peach
    bool: {|b| if $b { $MOCHA.green } else { $MOCHA.red } }
    nothing: $MOCHA.overlay
    binary: $MOCHA.overlay
    cell-path: $MOCHA.blue
    record: $MOCHA.text
    list: $MOCHA.text
    closure: $MOCHA.teal
    glob: $MOCHA.yellow
    search_result: { fg: $MOCHA.base bg: $MOCHA.yellow }
    shape_internalcall: { fg: $MOCHA.blue attr: b }
    shape_external: $MOCHA.teal
    shape_externalarg: $MOCHA.text
    shape_external_resolved: { fg: $MOCHA.teal attr: b }
    shape_keyword: { fg: $MOCHA.mauve attr: b }
    shape_string: $MOCHA.green
    shape_string_interpolation: $MOCHA.teal
    shape_raw_string: $MOCHA.green
    shape_int: $MOCHA.peach
    shape_float: $MOCHA.peach
    shape_bool: $MOCHA.peach
    shape_flag: $MOCHA.sky
    shape_variable: $MOCHA.mauve
    shape_vardecl: { fg: $MOCHA.mauve attr: u }
    shape_pipe: { fg: $MOCHA.overlay attr: b }
    shape_redirection: { fg: $MOCHA.overlay attr: b }
    shape_operator: $MOCHA.sky
    shape_filepath: $MOCHA.yellow
    shape_directory: $MOCHA.yellow
    shape_globpattern: $MOCHA.yellow
    shape_block: $MOCHA.blue
    shape_closure: $MOCHA.teal
    shape_record: $MOCHA.text
    shape_list: $MOCHA.text
    shape_table: $MOCHA.blue
    shape_range: $MOCHA.peach
    shape_matching_brackets: { attr: u }
    shape_garbage: { fg: $MOCHA.base bg: $MOCHA.red attr: b }
    shape_nothing: $MOCHA.overlay
    shape_literal: $MOCHA.blue
}

source /opt/training/trainer.nu

# A Powerline segment: text on a coloured background, with an arrow into
# the next segment's background (or the terminal's).
def "prompt segment" [bg: string, fg: string, text: string, next: string] {
    let arrow = if $next == "none" { $"(ansi reset)(ansi { fg: $bg })" } else { ansi { fg: $bg bg: $next } }
    $"(ansi { fg: $fg bg: $bg }) ($text) ($arrow)($GLYPH.sep)(ansi reset)"
}

# Left prompt: the last command's status, where you are, and your progress.
$env.PROMPT_COMMAND = {||
    let code = $env.LAST_EXIT_CODE
    let status = if $code == 0 {
        prompt segment $MOCHA.green $MOCHA.base $GLYPH.ok $MOCHA.blue
    } else {
        prompt segment $MOCHA.red $MOCHA.base $"($GLYPH.fail) ($code)" $MOCHA.blue
    }
    let dir = ($env.PWD | str replace --regex $"^($env.HOME | str replace --all '/' '\/')" "~")
    let done = (course done | length)
    let total = ($env.COURSE_TOTAL? | default 0)
    let where = (prompt segment $MOCHA.blue $MOCHA.base $"($GLYPH.folder) ($dir)" $MOCHA.surface1)
    let progress = (prompt segment $MOCHA.surface1 $MOCHA.mauve $"($GLYPH.book) ($done)/($total)" none)
    $"($status)($where)($progress)"
}
# Right prompt: how long the last command took, when it took a while.
$env.PROMPT_COMMAND_RIGHT = {||
    let ms = ($env.CMD_DURATION_MS? | default "0" | into int)
    if $ms >= 1000 { $"(ansi { fg: $MOCHA.overlay })($GLYPH.clock) ($ms / 1000 | math round --precision 1)s(ansi reset)" } else { "" }
}
$env.PROMPT_INDICATOR = {|| $"\n(ansi { fg: $MOCHA.mauve attr: b })❯(ansi reset) " }
$env.PROMPT_MULTILINE_INDICATOR = {|| $"(ansi { fg: $MOCHA.overlay })┆(ansi reset) " }
$env.COURSE_TOTAL = (course lessons | length)

# File icons for a table from `ls`, as an extra column you can see in the
# pipeline: `ls data | with-icons`. `ls` itself stays a plain table.
def with-icons [] {
    $in | insert icon {|f|
        if $f.type == dir { "\u{f07b}" } else {
            match ($f.name | path parse | get extension) {
                "csv" | "tsv" => "\u{f0ce}"            # table
                "json" | "nuon" | "toml" | "yaml" | "yml" => "\u{f1c9}"  # file-code
                "nu" | "sh" => "\u{f120}"              # terminal
                "md" | "txt" => "\u{f15c}"             # file-text
                _ => "\u{f016}"                        # file
            }
        }
    } | move icon --before name
}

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
