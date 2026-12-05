// Resizing the window while the terminal holds scrollback must not crash
// the tab or the terminal (reported 2026-12-04: "the tab can crash when you
// resize the window").
//
//   node tests/resize.mjs [--browser chromium|firefox] [--rounds N]
import { spawn } from "node:child_process";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const opt = (k, d) => (args.includes(k) ? args[args.indexOf(k) + 1] : d);
const which = opt("--browser", "chromium");
const rounds = Number(opt("--rounds", "60"));
const port = 19000 + Math.floor(Math.random() * 1000);
const server = spawn(process.execPath, ["scripts/serve.mjs", "dist/nushell", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));

const browser = which === "firefox"
  ? await firefox.launch({ executablePath: "/usr/bin/firefox", headless: true, channel: "moz-firefox" })
  : await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });
const page = await browser.newPage({ viewport: { width: 1200, height: 800 } });
const errors = [];
let crashed = false;
page.on("crash", () => { crashed = true; });
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && errors.push(m.text()));

const screen = () => page.evaluate(() => {
  const b = window.__term.buffer.active;
  const out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i)?.translateToString(true) ?? "");
  return out.join("\n");
});
const waitFor = async (text, ms = 60000) => {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if ((await screen()).includes(text)) return;
    await page.waitForTimeout(100);
  }
  throw new Error(`timed out waiting for ${JSON.stringify(text)}\n${(await screen()).split("\n").filter(Boolean).slice(-15).join("\n")}`);
};

let fail = null;
try {
  await page.goto(`http://localhost:${port}/`);
  await page.waitForFunction(() => window.__term, null, { timeout: 30000 });
  await waitFor("0/11");
  // Fill the scrollback with long, wrapping lines, so a resize reflows.
  await page.keyboard.type("1..400 | each {|i| $'line ($i) ' + ('x' | fill -c x -w ($i mod 170)) } | str join (char nl)\r", { delay: 5 });
  await waitFor("line 399");
  // Keep output flowing while resizing, and include sizes smaller than a
  // phone's (a window dragged nearly shut).
  await page.keyboard.type("1..1500 | each {|i| print ($'tick ($i) ' + ('y' | fill -c y -w ($i mod 150))); sleep 2ms } | ignore\r", { delay: 2 });
  const sizes = [[1200, 800], [420, 700], [900, 300], [120, 90], [1400, 900], [60, 60], [600, 240], [1000, 650], [200, 50]];
  for (let r = 0; r < rounds && !crashed; r++) {
    const [w, h] = sizes[r % sizes.length];
    await page.setViewportSize({ width: w + (r % 5) * 13, height: h - (r % 3) * 17 });
    await page.waitForTimeout(r % 4 === 0 ? 120 : 15);
  }
  await page.setViewportSize({ width: 1000, height: 700 });
  await page.waitForTimeout(500);
  if (crashed) throw new Error("the tab crashed");
  await waitFor("tick 1500", 120000);
  // The terminal still answers, and its size matches the container.
  await page.keyboard.type("'still' + ' alive'\r");
  await waitFor("still alive", 15000);
  const dims = await page.evaluate(() => {
    const t = window.__term, el = document.getElementById("terminal");
    const m = t.renderer.getMetrics();
    return { cols: t.cols, rows: t.rows, fitCols: Math.floor((el.clientWidth - 15) / m.width), fitRows: Math.floor(el.clientHeight / m.height) };
  });
  console.log("final size", JSON.stringify(dims));
  if (Math.abs(dims.cols - dims.fitCols) > 1 || dims.rows !== dims.fitRows) throw new Error(`terminal size does not match its container: ${JSON.stringify(dims)}`);
} catch (e) {
  fail = e;
}
console.log(JSON.stringify({ browser: which, rounds, crashed, errors: errors.slice(0, 10), fail: fail && String(fail.message) }, null, 2));
await browser.close().catch(() => {});
server.kill();
process.exit(fail || crashed || errors.length ? 1 : 0);
