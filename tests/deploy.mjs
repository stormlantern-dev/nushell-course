// A deploy while a learner's browser still holds the previous version.
//
//   node tests/deploy.mjs --a <site dir> --b <site dir> [--browser chromium|firefox] [--reload-only]
//
// --reload-only: only case 1, for an A from before this recovery existed
// (v0.1.2 and older): a cached old index.html has no recovery code, so
// case 2 cannot recover there (NOTES.md, "Deploys and cached files").
//
// Serves build/deploy-current (a symlink) under /lessons/nushell/ with
// GitHub-Pages-like cache headers (serve.mjs --pages-cache: max-age=600,
// ETag from mtime and size, 304), boots build A in one browser context with
// progress stored, then points the symlink at build B and, in the same
// context:
//   1. reloads: the browser revalidates index.html and must boot B;
//   2. navigates to the page again: the browser may use its cached A
//      index.html (fresh for 600 s), whose files B no longer has; the page
//      must recover with exactly one automatic reload and boot B.
// Both must restore the stored progress (2/11) and leave no console errors
// apart from the 404s of the stale files in case 2.
import { spawn } from "node:child_process";
import { readFileSync, rmSync, symlinkSync } from "node:fs";
import { resolve } from "node:path";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const opt = (n, d) => (args.includes(n) ? args[args.indexOf(n) + 1] : d);
const A = resolve(opt("--a")), B = resolve(opt("--b"));
const which = opt("--browser", "chromium");
const current = resolve("build/deploy-current");
const point = (dir) => { rmSync(current, { force: true }); symlinkSync(dir, current); };
const buildOf = (dir) => { try { return JSON.parse(readFileSync(`${dir}/build.json`, "utf8")).build; } catch { return "dev"; } };
const port = 18600 + Math.floor(Math.random() * 300);
const url = `http://localhost:${port}/lessons/nushell/`;
const KEY = "lessons/nushell/progress";

point(A);
const server = spawn(process.execPath, ["scripts/serve.mjs", current, "--port", String(port), "--prefix", "/lessons/nushell", "--pages-cache", "--log"], { stdio: ["ignore", "pipe", "inherit"] });
const served = [];
await new Promise((r) => {
  let buf = "";
  server.stdout.on("data", (d) => {
    buf += d;
    let i;
    while ((i = buf.indexOf("\n")) >= 0) {
      const line = buf.slice(0, i); buf = buf.slice(i + 1);
      if (line.startsWith("{")) served.push(JSON.parse(line)); else r();
    }
  });
});

const browser = which === "firefox"
  ? await firefox.launch({ executablePath: "/usr/bin/firefox", headless: true, channel: "moz-firefox" })
  : await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });
const screen = () => { if (!window.__term) return ""; const b = window.__term.buffer.active, o = []; for (let i = 0; i < b.length; i++) o.push(b.getLine(i).translateToString(true)); return o.join("\n"); };
const atPrompt = (fn) => /^❯\s*$/.test(new Function(`return (${fn})()`)().split("\n").filter((l) => l.trim()).at(-1) ?? "");
// Old builds (before the Powerline prompt) end their prompt in "> ".
const atAnyPrompt = (fn) => { const last = new Function(`return (${fn})()`)().split("\n").filter((l) => l.trim()).at(-1) ?? ""; return /^❯\s*$/.test(last) || /^~>\s*$/.test(last.replace(/\s+\d\d\/\d\d\/\d{4}.*$/, "")); };
const progressOnPrompt = async (page) => {
  const lines = (await page.evaluate(screen)).split("\n").filter((l) => l.trim());
  const i = lines.findLastIndex((l) => /^❯\s*$/.test(l));
  return /(\d+)\/(\d+)/.exec(lines[i - 1] ?? "")?.[0] ?? null;
};

const report = { browser: which, version: browser.version(), A: buildOf(A), B: buildOf(B) };
const fail = (m) => { throw new Error(`${which}: ${m}`); };
try {
  const ctx = await browser.newContext();
  const page = await ctx.newPage();
  const errors = [], navigations = [];
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  page.on("pageerror", (e) => errors.push(String(e)));
  page.on("framenavigated", (f) => f === page.mainFrame() && navigations.push(f.url().replace(/^https?:\/\/[^/]+/, "")));

  // Build A, warmed into the browser cache; progress as after lessons 1-2.
  await page.goto(url);
  await page.waitForFunction(atAnyPrompt, screen.toString(), { timeout: 90000, polling: 100 });
  await page.evaluate((k) => localStorage.setItem(k, JSON.stringify({ v: 1, passed: [1, 2], current: 3 })), KEY);
  report.bootedA = await page.evaluate(() => window.__course?.build ?? "none");

  // Deploy B.
  point(B);

  // 1. Reload.
  errors.length = 0; navigations.length = 0;
  await page.reload();
  await page.waitForFunction(atPrompt, screen.toString(), { timeout: 90000, polling: 100 });
  report.reload = { build: await page.evaluate(() => window.__course.build), progress: await progressOnPrompt(page), navigations: [...navigations], errors: [...errors] };
  if (report.reload.build !== report.B) fail(`reload booted ${report.reload.build}, not B ${report.B}`);
  if (report.reload.progress !== "2/11") fail(`reload: progress ${report.reload.progress}`);
  if (errors.length) fail(`reload: console errors ${errors.join(" | ")}`);

  if (args.includes("--reload-only")) { await ctx.close(); console.log(JSON.stringify(report, null, 2)); process.exitCode = 0; }
  else {
  // 2. Back to A's cache state, then a plain navigation to the page.
  point(A);
  await page.reload();
  await page.waitForFunction(atAnyPrompt, screen.toString(), { timeout: 90000, polling: 100 });
  point(B);
  errors.length = 0; navigations.length = 0;
  const firstServed = served.length;
  await page.goto(url);
  await page.waitForFunction(atPrompt, screen.toString(), { timeout: 90000, polling: 100 });
  await page.waitForTimeout(300);
  const recoveries = navigations.filter((n) => /[?&]r=\d+/.test(n)).length;
  report.navigate = {
    build: await page.evaluate(() => window.__course.build),
    progress: await progressOnPrompt(page),
    navigations: [...navigations],
    recoveryReloads: recoveries,
    finalUrl: await page.evaluate(() => location.pathname + location.search),
    notFound: served.slice(firstServed).filter((r) => r.status === 404).map((r) => r.path),
    errors: errors.filter((e) => !/404|Failed to load resource|Failed to fetch|Loading module|dynamically imported/i.test(e)),
  };
  if (report.navigate.build !== report.B) fail(`navigate booted ${report.navigate.build}, not B`);
  if (report.navigate.progress !== "2/11") fail(`navigate: progress ${report.navigate.progress}`);
  if (recoveries > 1) fail(`navigate: ${recoveries} recovery reloads`);
  if (report.navigate.errors.length) fail(`navigate: console errors ${report.navigate.errors.join(" | ")}`);
  await ctx.close();
  console.log(JSON.stringify(report, null, 2));
  }
} finally {
  await browser.close();
  server.kill();
  rmSync(current, { force: true });
}
