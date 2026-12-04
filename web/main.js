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
const DISTRO = params.get("distro") ?? "./distros/course.erofs";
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
const metrics = { t0: performance.now(), marks: {}, userAgent: navigator.userAgent };
window.__course = metrics;
const mark = (name) => {
  metrics.marks[name] = Math.round(performance.now() - metrics.t0);
};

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

  status(`starting ${SHELL}…`);
  const pty = await vm.spawn(SHELL, [], {
    cols: term.cols,
    rows: term.rows,
    env: { TERM: "xterm-256color", COLORTERM: "truecolor", LANG: "C.UTF-8" },
  });
  mark("shellSpawned");

  let first = true;
  pty.output
    .pipeTo(
      new WritableStream({
        write(chunk) {
          if (first) {
            first = false;
            mark("firstOutput");
            status(`${SHELL} is running`, "ok");
          }
          term.write(chunk);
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

main().catch((e) => {
  console.error(e);
  status(`error: ${e.message}`, "error");
  metrics.error = String(e?.stack ?? e);
});
