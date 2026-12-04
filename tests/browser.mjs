// End-to-end test and measurements in a real browser: serve dist/, open the
// page, wait for nu's welcome text, type `les 1` and a `check`, and report
// boot timings and bytes downloaded.
//
//   node tests/browser.mjs [--browser chromium|firefox] [--exe PATH]
//                          [--isolate] [--runs 3] [--query 'worker=0']
//
// Defaults: the system Chromium (/usr/bin/chromium) or Firefox
// (/usr/bin/firefox, driven over WebDriver BiDi). Each run uses a fresh
// browser context, so nothing is cached between runs.
import { spawn } from "node:child_process";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const opt = (name, def) => {
  const i = args.indexOf(name);
  return i >= 0 ? args[i + 1] : def;
};
const which = opt("--browser", "chromium");
const exe = opt("--exe", which === "firefox" ? "/usr/bin/firefox" : "/usr/bin/chromium");
const isolate = args.includes("--isolate");
const runs = Number(opt("--runs", "3"));
const query = opt("--query", "");
const port = 18000 + Math.floor(Math.random() * 1000);

const server = spawn(process.execPath, ["scripts/serve.mjs", "dist", "--port", String(port), "--log", ...(isolate ? ["--isolate"] : [])], {
  stdio: ["ignore", "pipe", "inherit"],
});
// The first line says the server is up; then one JSON line per response.
let served = [];
let ready;
const up = new Promise((r) => (ready = r));
let buf = "";
server.stdout.on("data", (d) => {
  buf += d;
  let i;
  while ((i = buf.indexOf("\n")) >= 0) {
    const line = buf.slice(0, i);
    buf = buf.slice(i + 1);
    if (line.startsWith("{")) served.push(JSON.parse(line));
    else ready();
  }
});
await up;

const launch = which === "firefox"
  ? () => firefox.launch({ executablePath: exe, headless: true, channel: "moz-firefox" })
  : () => chromium.launch({ executablePath: exe, headless: true });

const screenText = () => {
  const b = window.__term?.buffer?.active;
  if (!b) return "";
  const out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i)?.translateToString(true) ?? "");
  return out.join("\n");
};

async function waitForText(page, text, timeout = 60000) {
  await page.waitForFunction(
    ([fn, t]) => new Function(`return (${fn})()`)().includes(t),
    [screenText.toString(), text],
    { timeout, polling: 50 },
  );
}

// nu is back at its prompt: the last non-empty line starts with "~>" (or
// "/…>") and nothing follows it. Typing before that is typeahead, which the
// tty echoes in cooked mode before nu's line editor takes over.
async function waitForPrompt(page, timeout = 60000) {
  await page.waitForFunction(
    (fn) => {
      const lines = new Function(`return (${fn})()`)().split("\n").filter((l) => l.trim());
      return /^(~|\/)\S*> ?/.test(lines.at(-1) ?? "") && !/> \S/.test(lines.at(-1).replace(/\s+\d\d\/\d\d\/\d{4}.*$/, ""));
    },
    screenText.toString(),
    { timeout, polling: 50 },
  );
}

const results = [];
const browser = await launch();
const version = browser.version();
try {
  for (let i = 0; i < runs; i++) {
    const context = await browser.newContext({ viewport: { width: 1100, height: 750 } });
    const page = await context.newPage();
    const consoleErrors = [];
    page.on("console", (m) => m.type() === "error" && consoleErrors.push(m.text()));
    served = [];
    const t0 = Date.now();
    await page.goto(`http://localhost:${port}/${query ? "?" + query : ""}`);
    await waitForText(page, "Welcome to the Nushell course!");
    const welcomeMs = Date.now() - t0;

    await page.click("#terminal");
    await waitForPrompt(page);
    let t = Date.now();
    await page.keyboard.type("les 1\n");
    await waitForText(page, "Lesson 1 Everything is data");
    const lesMs = Date.now() - t;

    await waitForPrompt(page);
    t = Date.now();
    await page.keyboard.type("check 1 { open data/services.csv | length }\n");
    await waitForText(page, "Correct!");
    const checkMs = Date.now() - t;

    await waitForPrompt(page);
    await page.keyboard.type("check 2 { open data/services.csv | select name }\n");
    await waitForText(page, "Not yet.");

    const info = await page.evaluate(() => {
      const res = performance.getEntriesByType("resource");
      const nav = performance.getEntriesByType("navigation")[0];
      const sum = (f) => res.reduce((a, r) => a + (f(r) || 0), 0);
      return {
        userAgent: navigator.userAgent,
        crossOriginIsolated: globalThis.crossOriginIsolated,
        marks: window.__course.marks,
        worker: window.__course.worker,
        transport: window.__course.transport,
        transferBytes: sum((r) => r.transferSize) + (nav?.transferSize ?? 0),
        bodyBytes: sum((r) => r.decodedBodySize) + (nav?.decodedBodySize ?? 0),
        resources: res.map((r) => ({ name: r.name.replace(location.origin, ""), bytes: r.decodedBodySize })),
      };
    });
    if (i === 0) await page.screenshot({ path: `build/screenshot-${which}${isolate ? "-isolated" : ""}.png` });
    const byPath = {};
    for (const r of served) {
      byPath[r.path] ??= { requests: 0, bytes: 0 };
      byPath[r.path].requests++;
      byPath[r.path].bytes += r.bytes;
    }
    results.push({ welcomeMs, lesMs, checkMs, consoleErrors, servedBytes: served.reduce((a, r) => a + r.bytes, 0), served: byPath, ...info });
    await context.close();
  }
} finally {
  await browser.close();
  server.kill();
}

const median = (xs) => [...xs].sort((a, b) => a - b)[Math.floor(xs.length / 2)];
const r0 = results[0];
console.log(JSON.stringify({
  browser: which,
  version,
  userAgent: r0.userAgent,
  isolate,
  query,
  crossOriginIsolated: r0.crossOriginIsolated,
  worker: r0.worker,
  transport: r0.transport,
  runs,
  welcomeMs: results.map((r) => r.welcomeMs),
  medianWelcomeMs: median(results.map((r) => r.welcomeMs)),
  medianMarks: Object.fromEntries(Object.keys(r0.marks).map((k) => [k, median(results.map((r) => r.marks[k]))])),
  lesMs: results.map((r) => r.lesMs),
  checkMs: results.map((r) => r.checkMs),
  servedBytes: r0.servedBytes,
  served: r0.served,
  consoleErrors: results.flatMap((r) => r.consoleErrors),
}, null, 2));
