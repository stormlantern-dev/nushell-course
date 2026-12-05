// Write a test pattern straight into the page's terminal (no guest needed)
// and save a 2x screenshot, to see what ghostty-web actually draws.
//   node tests/render-check.mjs [--label name]
import { spawn } from "node:child_process";
import { chromium } from "playwright-core";
const args = process.argv.slice(2);
const label = args.includes("--label") ? args[args.indexOf("--label") + 1] : "now";
const port = 19500 + Math.floor(Math.random() * 400);
const server = spawn(process.execPath, ["scripts/serve.mjs", "dist/nushell", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));
const browser = await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });
const page = await browser.newPage({ viewport: { width: 900, height: 560 }, deviceScaleFactor: 2 });
// ?shell=sh: the guest stays quiet; the pattern is written to the terminal directly.
await page.goto(`http://localhost:${port}/?shell=sh`);
await page.waitForFunction(() => window.__course?.marks?.firstOutput, null, { timeout: 60000 });
await page.waitForTimeout(500);
const E = "\x1b";
const lines = [
  `${E}[2J${E}[H`,
  `1 truecolor:   ${E}[38;2;255;120;0morange${E}[0m ${E}[38;2;0;200;255mcyan${E}[0m ${E}[48;2;120;0;160m bg ${E}[0m   256: ${E}[38;5;208m208${E}[0m`,
  `2 styles:      ${E}[1mbold${E}[0m ${E}[3mitalic${E}[0m ${E}[1;3mbold-italic${E}[0m ${E}[2mdim${E}[0m ${E}[9mstrike${E}[0m ${E}[7minverse${E}[0m ${E}[5mblink${E}[0m`,
  `3 underline:   ${E}[4msingle${E}[0m ${E}[4:2mdouble${E}[0m ${E}[4:3mcurly${E}[0m ${E}[4:4mdotted${E}[0m ${E}[4:5mdashed${E}[0m`,
  `4 ul colour:   ${E}[4;58;2;255;0;0mred underline${E}[0m ${E}[4:3;58;5;46mgreen curly${E}[0m`,
  `5 OSC 8 link:  ${E}]8;;https://www.nushell.sh/${E}\\nushell.sh${E}]8;;${E}\\ (hover / ctrl-click)`,
  `6 ligatures:   -> => != === >= <= |> :: www`,
  `7 box drawing: ┌──┬──┐ ╭──╮ ┏━━┓ ║ ░▒▓█ ▀▄`,
  `               │  │  │ │  │ ┃  ┃ ║ ░▒▓█ ▀▄`,
  `               └──┴──┘ ╰──╯ ┗━━┛ ║ ░▒▓█ ▀▄`,
  `8 powerline:   ${E}[48;2;137;180;250;38;2;30;30;46m ~/data ${E}[0m${E}[38;2;137;180;250m${E}[0m   `,
  `9 nerd icons:   folder   python   rust   go   db   file   ok   fail`,
  `10 emoji/wide: ✓ ✗ → 🚀 日本語`,
];
await page.evaluate((ls) => window.__term.write(ls.join("\r\n") + "\r\n"), lines);
await page.waitForTimeout(500);
await page.screenshot({ path: `build/render-${label}.png`, clip: { x: 0, y: 30, width: 900, height: 330 } });
// OSC 8: hover the link (row 5, column 18), then Ctrl-click it with
// window.open stubbed to record the URL.
const at = await page.evaluate(() => {
  const c = window.__term.renderer.getCanvas().getBoundingClientRect(), m = window.__term.renderer.getMetrics();
  window.__opened = [];
  window.open = (u) => { window.__opened.push(String(u)); return null; };
  return { x: c.left + 18.5 * m.width, y: c.top + 5.5 * m.height };
});
await page.mouse.move(at.x, at.y);
await page.waitForTimeout(300);
await page.screenshot({ path: `build/render-${label}-link-hover.png`, clip: { x: 0, y: 30 + 4 * 17, width: 900, height: 60 } });
await page.keyboard.down("Control");
await page.mouse.click(at.x, at.y);
await page.keyboard.up("Control");
const box = await page.locator("#terminal canvas").boundingBox();
await page.locator("#terminal canvas").click({ position: { x: at.x - box.x, y: at.y - box.y }, modifiers: ["ControlOrMeta"] });
const viaDom = await page.evaluate(({ x, y }) => {
  const el = document.elementFromPoint(x, y);
  for (const type of ["mousedown", "mouseup", "click"]) el.dispatchEvent(new MouseEvent(type, { bubbles: true, cancelable: true, clientX: x, clientY: y, ctrlKey: true, button: 0 }));
  return { target: el.tagName, opened: window.__opened };
}, at);
console.log("synthetic ctrl-click:", JSON.stringify(viaDom));
await page.waitForTimeout(200);
console.log("opened on ctrl-click:", JSON.stringify(await page.evaluate(() => window.__opened)));
const fonts = await page.evaluate(() => ({ family: window.__term.options?.fontFamily, loaded: [...document.fonts].map((f) => `${f.family}:${f.status}`) }));
console.log(JSON.stringify(fonts), `build/render-${label}.png`);
await browser.close();
server.kill();
