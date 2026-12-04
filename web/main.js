// Boots the course: ghostty-web draws the terminal, unkernel runs Linux in
// WebAssembly, and Nushell runs on a pty in that Linux.
//
// keypress → ghostty-web → pty.write() → unkernel (kernel worker) → nu
// nu → pty.output → term.write() → ghostty-web renders
//
// URL parameters (for testing and measuring):
//   ?distro=URL   image to boot (default: the course image)
//   ?shell=sh     run a POSIX shell instead of nu (spike / debugging)
//   ?worker=0     run the kernel on the page's thread instead of a worker
//   ?mem=MiB      guest memory (default 256)
import { init, Terminal, FitAddon } from "ghostty-web";
import { checkSupport, createKernel } from "unkernel";

const params = new URLSearchParams(location.search);
// The image this build ships, named by its content (index.html, filled in
// by scripts/build-site.nu).
const DISTRO = params.get("distro") ?? document.querySelector('meta[name="course-distro"]')?.content ?? "./distros/course.erofs";
const BUILD = document.querySelector('meta[name="course-build"]')?.content ?? "dev";
const SHELL = params.get("shell") ?? "nu";
const WORKER = params.get("worker") !== "0";
const MEM = Number(params.get("mem") ?? 256);

// index.html inserts this module from a script, so it may run before the
// body is parsed.
if (document.readyState === "loading") {
  await new Promise((r) => document.addEventListener("DOMContentLoaded", r, { once: true }));
}

const statusEl = document.getElementById("status");
const status = (text, cls = "") => {
  statusEl.textContent = text;
  statusEl.className = `status ${cls}`;
};

// Measured facts for the README/NOTES, readable from devtools or a test
// driver as window.__course.
const metrics = { t0: performance.now(), marks: {}, userAgent: navigator.userAgent, build: BUILD };
window.__course = metrics;
const mark = (name) => {
  metrics.marks[name] = Math.round(performance.now() - metrics.t0);
};

// Lesson progress, kept in this browser only (README, "Progress").
// localStorage is shared with the whole blog origin, so this one key is all
// the course uses. Stored: { v: 1, passed: [lesson ids], current: id|null }.
const PROGRESS_KEY = "lessons/nushell/progress";
const PROGRESS_VERSION = 1;

// Accept only the expected shape; anything else counts as no progress.
// (Whether the ids still exist is checked in the guest, which knows the
// lessons; its next update overwrites what is stored here.)
function cleanProgress(p) {
  if (!p || typeof p !== "object" || p.v !== PROGRESS_VERSION || !Array.isArray(p.passed)) return null;
  const isId = (x) => Number.isInteger(x) && x > 0 && x < 10000;
  return {
    v: PROGRESS_VERSION,
    passed: [...new Set(p.passed.filter(isId))].sort((a, b) => a - b).slice(0, 1000),
    current: isId(p.current) ? p.current : null,
  };
}
function loadProgress() {
  try {
    return cleanProgress(JSON.parse(localStorage.getItem(PROGRESS_KEY) ?? "null"));
  } catch {
    return null; // blocked storage or corrupt JSON: start clean
  }
}
function saveProgress(p) {
  const clean = cleanProgress(p);
  if (!clean) return;
  try {
    localStorage.setItem(PROGRESS_KEY, JSON.stringify(clean));
  } catch {
    // blocked or full: the course works without it
  }
  metrics.progressSaved = clean;
}

// The trainer reports progress with a private OSC sequence in its output:
//   ESC ] 7737 ; nushell-course ; <json> BEL   (or ESC \ instead of BEL)
// This takes those sequences out of the pty's bytes, also when one is split
// across chunks, and hands their JSON to onMessage. Everything else passes
// through unchanged.
function oscFilter(onMessage) {
  const PREFIX = new TextEncoder().encode("\x1b]7737;");
  const APP = "nushell-course;";
  const MAX = 64 * 1024;
  let carry = new Uint8Array(0);
  const prefixAt = (d, i) => {
    let k = 0;
    while (k < PREFIX.length && i + k < d.length) {
      if (d[i + k] !== PREFIX[k]) return "no";
      k++;
    }
    return k === PREFIX.length ? "full" : "partial";
  };
  return (chunk) => {
    let d = chunk;
    if (carry.length) {
      d = new Uint8Array(carry.length + chunk.length);
      d.set(carry);
      d.set(chunk, carry.length);
      carry = new Uint8Array(0);
    }
    const out = [];
    let i = 0, start = 0;
    while (i < d.length) {
      i = d.indexOf(0x1b, i);
      if (i < 0) break;
      const m = prefixAt(d, i);
      if (m === "no") { i++; continue; }
      let end = -1, stop = -1;
      if (m === "full") {
        for (let j = i + PREFIX.length; j < d.length; j++) {
          if (d[j] === 0x07) { end = j; stop = j + 1; break; }
          if (d[j] === 0x1b && j + 1 < d.length && d[j + 1] === 0x5c) { end = j; stop = j + 2; break; }
        }
      }
      if (end < 0) {
        // Incomplete: keep it for the next chunk (unless it never ends).
        if (d.length - i > MAX) { i++; continue; }
        out.push(d.subarray(start, i));
        carry = d.slice(i);
        start = d.length;
        break;
      }
      out.push(d.subarray(start, i));
      const body = new TextDecoder().decode(d.subarray(i + PREFIX.length, end));
      if (body.startsWith(APP)) {
        try { onMessage(JSON.parse(body.slice(APP.length))); } catch { /* not JSON: ignore */ }
      }
      i = start = stop;
    }
    if (start < d.length) out.push(d.subarray(start));
    if (out.length === 1) return out[0];
    const n = out.reduce((a, b) => a + b.length, 0), r = new Uint8Array(n);
    let o = 0;
    for (const b of out) { r.set(b, o); o += b.length; }
    return r;
  };
}

// Catppuccin Mocha (https://catppuccin.com/palette), MIT.
const theme = {
  background: "#1e1e2e",
  foreground: "#cdd6f4",
  cursor: "#f5e0dc",
  cursorAccent: "#1e1e2e",
  selectionBackground: "#585b70",
  selectionForeground: "#cdd6f4",
  black: "#45475a",
  red: "#f38ba8",
  green: "#a6e3a1",
  yellow: "#f9e2af",
  blue: "#89b4fa",
  magenta: "#f5c2e7",
  cyan: "#94e2d5",
  white: "#bac2de",
  brightBlack: "#585b70",
  brightRed: "#f38ba8",
  brightGreen: "#a6e3a1",
  brightYellow: "#f9e2af",
  brightBlue: "#89b4fa",
  brightMagenta: "#f5c2e7",
  brightCyan: "#94e2d5",
  brightWhite: "#a6adc8",
};

// Soft keyboards (Gboard and others on Android, in Chrome, Brave, ...) send
// keydown with keyCode 229 ("Unidentified") and deliver the text only
// through a `beforeinput` event. ghostty-web 0.4.0 ignores keyCode 229 and
// cancels every beforeinput, so on Android nothing typed reached the shell.
// This hands that text to the terminal as user input. Desktop keys never get
// here: ghostty-web cancels their keydown, and a cancelled keydown fires no
// beforeinput. Composition (an IME, or a keyboard composing a word) still
// goes through ghostty-web's own compositionend handler, which sends the
// finished word; here we only empty the hidden textarea afterwards, so the
// next word does not start from the previous one.
function installSoftKeyboardInput(term) {
  const el = term.element;
  const send = (data) => term.input(data, true);
  const empty = (target) => {
    if (target && "value" in target) setTimeout(() => (target.value = ""), 0);
  };
  el.addEventListener(
    "beforeinput",
    (e) => {
      if (e.isComposing || e.inputType.startsWith("insertComposition")) return;
      let data;
      switch (e.inputType) {
        case "insertText":
          data = e.data;
          break;
        case "insertLineBreak":
        case "insertParagraph":
          data = "\r";
          break;
        case "deleteContentBackward":
          data = "\x7f";
          break;
        case "deleteWordBackward":
          data = "\x17";
          break;
        case "deleteContentForward":
          data = "\x1b[3~";
          break;
        default:
          // insertFromPaste goes through ghostty-web's paste handler;
          // insertReplacementText (autocorrect) would replace text the
          // empty textarea never held, so it is dropped.
          return;
      }
      e.preventDefault();
      if (data) send(data);
      empty(e.target);
    },
    { capture: true },
  );
  el.addEventListener("compositionend", (e) => empty(e.target), { capture: true });
  // Fallback for text that lands in the textarea without a beforeinput we
  // could cancel (seen with Playwright's insertText in Firefox, which only
  // fires `input`): send what arrived, then empty the textarea. Composition
  // input is skipped: ghostty-web's compositionend handler sends that.
  el.addEventListener(
    "input",
    (e) => {
      if (e.isComposing || (e.inputType && e.inputType !== "insertText")) return;
      const t = e.target;
      if (t && "value" in t && t.value) {
        send(t.value);
        t.value = "";
      }
    },
    { capture: true },
  );
}

function showProblem(title, lines) {
  document.getElementById("terminal").hidden = true;
  const el = document.getElementById("problem");
  el.hidden = false;
  el.innerHTML = `<h2></h2><ul></ul><p>This course runs Linux in your browser and needs
    <a href="https://github.com/WebAssembly/js-promise-integration">JSPI</a>:
    Chrome or Edge 137+, Firefox 153+ or Safari 27+.</p>`;
  el.querySelector("h2").textContent = title;
  const ul = el.querySelector("ul");
  for (const line of lines) {
    const li = document.createElement("li");
    li.textContent = line;
    ul.append(li);
  }
  status("not supported", "error");
}

async function main() {
  const support = await checkSupport();
  metrics.support = support;
  if (!support.ok) {
    showProblem("Your browser cannot run this course", support.problems ?? ["unknown reason"]);
    return;
  }

  await init();
  mark("ghosttyReady");
  // The terminal measures its cell size from the font once, when it opens:
  // load every face first, or cells are measured with a fallback font. A
  // font that fails to load leaves the fallbacks in the font stack.
  const FONT = '"JetBrainsMono NFM", "JetBrainsMono NFM Icons", ui-monospace, Menlo, monospace';
  await Promise.all(
    ['15px "JetBrainsMono NFM"', 'bold 15px "JetBrainsMono NFM"', 'italic 15px "JetBrainsMono NFM"',
     'italic bold 15px "JetBrainsMono NFM"', '15px "JetBrainsMono NFM Icons"']
      .map((f) => document.fonts.load(f, f.includes("Icons") ? "\ue0b0" : "a").catch(() => [])),
  );
  mark("fontsLoaded");
  metrics.fonts = [...document.fonts].map((f) => `${f.family} ${f.weight} ${f.style}: ${f.status}`);
  const term = new Terminal({
    theme,
    fontSize: 15,
    fontFamily: FONT,
    cursorBlink: true,
    scrollback: 5000,
  });
  const fit = new FitAddon();
  term.loadAddon(fit);
  term.open(document.getElementById("terminal"));
  // ghostty-web 0.4.0 draws its scrollbar *inside* the text area: it first
  // fills a 14 px strip at the canvas's right edge with the background,
  // which erases the last column of text, and when the bar fades those rows
  // are not redrawn. The scrollbar shows whenever the view scrolls (output,
  // a resize's reflow), so characters at the right edge vanished, e.g.
  // "running in y|ur browser" after narrowing the window. Without the
  // overlay, scrolling with the wheel or touch still works.
  term.renderer.renderScrollbar = () => {};
  installSoftKeyboardInput(term);
  fit.fit();
  term.focus();
  term.write("\x1b[38;2;203;166;247mBooting Linux in your browser…\x1b[0m\r\n");

  status("loading the kernel…");
  const vm = await createKernel({
    distro: new URL(DISTRO, location.href).href,
    worker: WORKER,
    memoryMiB: MEM,
    onProgress: (p) => {
      if (p.stage === "compiled") mark("kernelCompiled");
    },
  });
  mark("kernelCreated");
  metrics.worker = WORKER;
  metrics.transport = vm.transport;
  metrics.crossOriginIsolated = globalThis.crossOriginIsolated ?? false;
  window.__vm = vm;
  window.__term = term;

  // Put saved progress back before nu starts, so its prompt and banner
  // show it at once. A file, not a read-only mount: the trainer updates it.
  const saved = SHELL === "nu" ? loadProgress() : null;
  if (saved && (saved.passed.length || saved.current)) {
    try {
      await vm.exec("sh", ["-c", 'mkdir -p "$HOME/.local/share/nushell-course" && cat > "$HOME/.local/share/nushell-course/progress.json"'], {
        input: JSON.stringify(saved),
      });
      metrics.progressRestored = saved;
    } catch (e) {
      console.warn("progress not restored", e);
    }
    mark("progressRestored");
  }

  status(`starting ${SHELL}…`);
  const pty = await vm.spawn(SHELL, [], {
    cols: term.cols,
    rows: term.rows,
    env: { TERM: "xterm-256color", COLORTERM: "truecolor", LANG: "C.UTF-8" },
  });
  mark("shellSpawned");

  let first = true;
  const filter = oscFilter(saveProgress);
  pty.output
    .pipeTo(
      new WritableStream({
        write(chunk) {
          if (first) {
            first = false;
            mark("firstOutput");
            status(`${SHELL} is running`, "ok");
          }
          const shown = filter(chunk);
          if (shown.length) term.write(shown);
        },
      }),
    )
    .catch((e) => console.error("pty output", e));

  term.onData((data) => pty.write(data));
  term.onResize(({ cols, rows }) => pty.resize(cols, rows));
  new ResizeObserver(() => fit.fit()).observe(document.getElementById("terminal"));

  pty.ended.then(
    (end) => {
      status(`${SHELL} ended (${JSON.stringify(end)}); reload the page`, "error");
      term.write("\r\n\x1b[31m[session ended — reload the page]\x1b[0m\r\n");
    },
    (e) => status(`error: ${e.message}`, "error"),
  );
}

// Errors that mean this page's files and the server's no longer match:
// a missing file, or an image whose size or range answers differ from what
// was read before (a cached part of an older image). index.html then
// reloads once from the server.
const STALE = /\b404\b|Range|range \d+-\d+|longer than asked|size|Failed to fetch|Importing a module script failed|error loading dynamically imported module/i;

main().then(() => {
  // A successful boot after a recovery reload: drop the ?r= marker.
  const url = new URL(location.href);
  if (url.searchParams.has("r")) {
    url.searchParams.delete("r");
    history.replaceState(null, "", url.href);
  }
}).catch((e) => {
  if (STALE.test(String(e?.message ?? e)) && window.__courseRecover?.(String(e?.message ?? e))) return;
  console.error(e);
  status(`error: ${e.message}`, "error");
  metrics.error = String(e?.stack ?? e);
});
