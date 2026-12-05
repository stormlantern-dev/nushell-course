// The link preview image (Open Graph / Twitter card): tracks/nushell/og-image.jpg,
// 1200x630.
//
//   nu scripts/build-site.nu --track nushell && node scripts/og-image.mjs
//
// 1. Boots the built site (dist/) in Chromium at 2x, runs a short Nushell
//    pipeline over the course data, and screenshots the terminal's used
//    rows: tracks/nushell/og/terminal.png (not committed).
// 2. Renders tracks/nushell/og/card.html (text, the blog's storm image as
//    background, the screenshot in a window) to tracks/nushell/og-image.jpg.
// 3. Saves review copies: build/og-card-1200.jpg and build/og-card-500.png
//    (how a feed shows it, about 500 px wide).
//
// Redo it whenever the terminal's look changes. Uses /usr/bin/chromium.
import { spawn } from "node:child_process";
import { copyFileSync, mkdirSync, statSync, writeFileSync } from "node:fs";
import { chromium } from "playwright-core";

// One stage per line: Nushell continues the input after a trailing "|".
const PIPELINE = ["open data/services.csv |", "into bool healthy | where healthy |", "sort-by replicas --reverse |", "select name language replicas"];
const root = new URL("..", import.meta.url).pathname;
const port = 19700 + Math.floor(Math.random() * 200);

const server = spawn(process.execPath, [root + "scripts/serve.mjs", root + "dist/nushell", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));
const browser = await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });

const text = () => {
  if (!window.__term) return "";
  const b = window.__term.buffer.active, out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
  return out.join("\n");
};
const atPrompt = (fn) => /^❯\s*$/.test(new Function(`return (${fn})()`)().split("\n").filter((l) => l.trim()).at(-1) ?? "");

try {
  // 1. The terminal, as a learner sees it.
  const page = await browser.newPage({ viewport: { width: 420, height: 520 }, deviceScaleFactor: 2 });
  await page.goto(`http://localhost:${port}/`);
  await page.waitForFunction(atPrompt, text.toString(), { timeout: 60000, polling: 100 });
  await page.click("#terminal");
  await page.keyboard.type("clear\n");
  await page.waitForTimeout(300);
  await page.waitForFunction(atPrompt, text.toString(), { timeout: 30000, polling: 100 });
  for (const line of PIPELINE) {
    await page.keyboard.type(line + "\n", { delay: 2 });
    await page.waitForTimeout(250);
  }
  await page.waitForFunction(([fn, n]) => new Function(`return (${fn})()`)().split("\n").filter((l) => /^❯\s*$/.test(l)).length >= n, [text.toString(), 1], { timeout: 30000 });
  await page.waitForFunction(atPrompt, text.toString(), { timeout: 30000, polling: 100 });
  await page.waitForTimeout(400);
  const clip = await page.evaluate(() => {
    const c = window.__term.renderer.getCanvas().getBoundingClientRect();
    const m = window.__term.renderer.getMetrics();
    const rows = window.__term.buffer.active.cursorY + 1;
    return { x: c.left, y: c.top, width: c.width, height: rows * m.height + 6 };
  });
  await page.screenshot({ path: root + "tracks/nushell/og/terminal.png", clip });
  await page.close();

  // 2. The card.
  const card = await browser.newPage({ viewport: { width: 1200, height: 630 }, deviceScaleFactor: 1 });
  await card.goto("file://" + root + "tracks/nushell/og/card.html");
  await card.evaluate(() => document.fonts.ready);
  await card.waitForTimeout(200);
  await card.screenshot({ path: root + "tracks/nushell/og-image.jpg", type: "jpeg", quality: 86 });
  await card.close();

  // 3. Review copies, full size and at feed size.
  mkdirSync(root + "build", { recursive: true });
  copyFileSync(root + "tracks/nushell/og-image.jpg", root + "build/og-card-1200.jpg");
  const small = await browser.newPage({ viewport: { width: 500, height: 263 } });
  writeFileSync(root + "build/og-card-500.html", `<body style="margin:0"><img src="og-card-1200.jpg" style="width:500px;display:block"></body>`);
  await small.goto("file://" + root + "build/og-card-500.html");
  await small.waitForTimeout(200);
  await small.screenshot({ path: root + "build/og-card-500.png" });
  await small.close();
  console.log(`tracks/nushell/og-image.jpg ${statSync(root + "tracks/nushell/og-image.jpg").size} bytes; build/og-card-1200.jpg build/og-card-500.png`);
} finally {
  await browser.close();
  server.kill();
}
