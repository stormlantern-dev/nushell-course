// The Go track's page in a real browser, driven like a learner:
// boot, lesson 1 opens in the editor by itself, a failing Check, the
// solution typed into the editor, Run, a passing Check; then a reload: the
// progress and the edited file are still there (localStorage → ~/course);
// then Start over puts the starter file back. Also: focus follows the
// mouse, Ctrl+Shift+C copies from the terminal, gopls completes and marks
// errors.
//
//   nu scripts/build-site.nu --track go && node tests/ide.mjs [--browser chromium|firefox] [--exe PATH]
//
// Prints timings and fails on any console error or page error.
import { spawn } from "node:child_process";
import { readFileSync } from "node:fs";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const opt = (name, def) => (args.includes(name) ? args[args.indexOf(name) + 1] : def);
const which = opt("--browser", "chromium");
const exe = opt("--exe", which === "firefox" ? "/usr/bin/firefox" : "/usr/bin/chromium");
const root = new URL("..", import.meta.url).pathname;
const port = 19500 + Math.floor(Math.random() * 300);
const SOLUTION = readFileSync(root + "tracks/go/lessons/01-hello/solution/main.go", "utf8");

const server = spawn(process.execPath, [root + "scripts/serve.mjs", root + "dist/go", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));
// Firefox over WebDriver BiDi (channel moz-firefox), as tests/browser.mjs.
const browser = which === "firefox"
  ? await firefox.launch({ executablePath: exe, headless: true, channel: "moz-firefox" })
  : await chromium.launch({ executablePath: exe, headless: true });
const errors = [];
const result = { browser: which };

const screen = () => {
  const b = window.__term?.buffer.active;
  if (!b) return "";
  const out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i).translateToString(true));
  return out.join("\n");
};
// Wait until the terminal shows `text` more often than `before` times.
async function waitText(page, text, before, ms) {
  await page.waitForFunction(([fn, t, n]) => new Function(`return (${fn})()`)().split(t).length - 1 > n, [screen.toString(), text, before], { timeout: ms, polling: 200 });
}
const count = async (page, text) => (await page.evaluate(screen)).split(text).length - 1;

try {
  const context = await browser.newContext({ viewport: { width: 1400, height: 900 } });
  const page = await context.newPage();
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  page.on("pageerror", (e) => errors.push(String(e)));
  const t0 = Date.now();
  await page.goto(`http://localhost:${port}/`);

  // Boot: the banner, then lesson 1 opened by the page.
  await waitText(page, "Welcome to the Go course!", 0, 120000);
  result.welcomeMs = Date.now() - t0;
  await waitText(page, "Your files", 0, 60000);
  await page.waitForFunction(() => window.__editor?.getModel()?.getValue().includes("Hello, world!"), null, { timeout: 30000 });
  result.lessonOpenMs = Date.now() - t0;
  result.title = await page.textContent("#lesson-title");
  result.paneHasCode = await page.evaluate(() => !!document.querySelector("#lesson-body pre.code"));

  // Opening a lesson must not take the keyboard away from the terminal:
  // keys typed after `lesson 2` go to the shell, not into the code.
  await page.click("#terminal");
  await page.keyboard.type("lesson 2\n");
  await page.waitForFunction(() => document.querySelector("#lesson-title")?.textContent.startsWith("2."), null, { timeout: 60000 });
  await page.waitForTimeout(800);
  result.focusAfterLesson = await page.evaluate(() => (document.activeElement?.closest("#terminal-pane") ? "terminal" : "elsewhere"));
  if (result.focusAfterLesson !== "terminal") throw new Error("opening a lesson took the focus from the terminal");
  await page.keyboard.type("lesson 1\n");
  await page.waitForFunction(() => document.querySelector("#lesson-title")?.textContent.startsWith("1."), null, { timeout: 60000 });
  await page.waitForFunction(() => window.__editor?.getModel()?.getValue().startsWith("package main"), null, { timeout: 30000 });

  // Focus follows the mouse: over the editor the keys go there, over the
  // terminal back to the shell.
  const focused = () => page.evaluate(() => (document.activeElement?.closest("#editor-pane") ? "editor" : document.activeElement?.closest("#terminal-pane") ? "terminal" : "elsewhere"));
  await page.mouse.move(700, 200);
  await page.mouse.move(800, 220);
  await page.waitForTimeout(200);
  const overEditor = await focused();
  await page.mouse.move(800, 750);
  await page.mouse.move(820, 760);
  await page.waitForTimeout(200);
  const overTerminal = await focused();
  result.focusFollowsMouse = { overEditor, overTerminal };
  if (overEditor !== "editor" || overTerminal !== "terminal") throw new Error("focus does not follow the mouse: " + JSON.stringify(result.focusFollowsMouse));

  // Copy from the terminal: a selection made with the mouse is in the
  // clipboard (Chromium: clipboard permissions granted for the test).
  if (which === "chromium") {
    await context.grantPermissions(["clipboard-read", "clipboard-write"], { origin: `http://localhost:${port}` });
    await page.evaluate(() => window.__term.selectAll());
    await page.locator("#terminal").focus();
    await page.keyboard.press("Control+Shift+C");
    await page.waitForTimeout(300);
    const clip = await page.evaluate(() => navigator.clipboard.readText());
    result.copied = clip.includes("Welcome to the Go course!");
    if (!result.copied) throw new Error("Ctrl+Shift+C did not copy the terminal's selection: " + clip.slice(0, 200));
    await page.evaluate(() => window.__term.clearSelection?.());
  }

  // gopls: completion after `fmt.`, a diagnostic for an unused variable.
  await page.waitForFunction(() => window.__course?.marks?.goplsReady, null, { timeout: 120000 });
  result.goplsReadyMark = await page.evaluate(() => window.__course.marks.goplsReady);
  const starter = await page.evaluate(() => window.__editor.getValue());
  let tl = Date.now();
  await page.evaluate(() => {
    const ed = window.__editor;
    ed.setValue('package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Pr\n}\n');
    ed.setPosition({ lineNumber: 6, column: 8 });
    ed.focus();
    ed.trigger("test", "editor.action.triggerSuggest", {});
  });
  await page.waitForFunction(() => [...document.querySelectorAll(".suggest-widget .monaco-list-row")].some((r) => r.textContent.includes("Println")), null, { timeout: 120000, polling: 250 });
  result.firstCompletionMs = Date.now() - tl;
  await page.keyboard.press("Escape");
  await page.evaluate(() => window.__editor.setValue('package main\n\nfunc main() {\n\tx := 1\n}\n'));
  tl = Date.now();
  await page.waitForFunction(() => window.__monaco.editor.getModelMarkers({ owner: "gopls" }).some((m) => /declared and not used/.test(m.message)), null, { timeout: 60000, polling: 250 });
  result.diagnosticMs = Date.now() - tl;
  await page.evaluate((s) => window.__editor.setValue(s), starter);
  await page.waitForTimeout(1200); // saved back
  await page.mouse.move(820, 760); // the keys back to the terminal

  // A failing check.
  let t = Date.now();
  let n = await count(page, "Not yet");
  await page.click("#btn-check");
  await waitText(page, "Not yet", n, 300000);
  result.firstCheckMs = Date.now() - t;

  // Type the solution, run it, check it.
  await page.evaluate((s) => window.__editor.getModel().setValue(s), SOLUTION);
  t = Date.now();
  n = await count(page, "I am learning Go in my browser.");
  await page.click("#btn-run");
  await waitText(page, "I am learning Go in my browser.", n, 300000);
  result.runMs = Date.now() - t;
  t = Date.now();
  await page.click("#btn-check");
  await waitText(page, "Correct", 0, 300000);
  result.passingCheckMs = Date.now() - t;
  // A passing check opens the next lesson by itself.
  await page.waitForFunction(() => document.querySelector("#lesson-title")?.textContent.startsWith("2."), null, { timeout: 60000 });
  await page.waitForFunction(() => window.__editor?.getModel()?.uri.path.includes("02-variables"), null, { timeout: 60000 });
  result.advancedTo = await page.textContent("#lesson-title");
  await page.waitForTimeout(1500); // the debounced localStorage copy
  const stored = await page.evaluate(() => ({ progress: localStorage.getItem("lessons/go/progress"), files: localStorage.getItem("lessons/go/files") }));
  result.progress = JSON.parse(stored.progress);
  const files = JSON.parse(stored.files);
  if (!files.files["01-hello/main.go"]?.includes("I am learning Go")) throw new Error("the edited file is not in localStorage: " + stored.files.slice(0, 300));
  if (Object.keys(files.files).some((p) => !/\.(go|mod|txt|log|md)$/.test(p))) throw new Error("non-text files stored: " + Object.keys(files.files));
  result.storedFiles = Object.keys(files.files);
  if (!result.progress.passed.includes(1)) throw new Error("progress not stored");

  // Reload: progress and file come back.
  t = Date.now();
  await page.reload();
  await waitText(page, "Welcome back: 1 of", 0, 120000);
  await page.waitForFunction(() => document.querySelector("#lesson-title")?.textContent.startsWith("2."), null, { timeout: 60000 });
  await page.selectOption("#lesson-select", "1");
  await page.waitForFunction(() => window.__editor?.getModel()?.getValue().includes("I am learning Go"), null, { timeout: 60000 });
  result.reloadRestoreMs = Date.now() - t;
  result.doneShown = await page.isVisible("#lesson-done");

  // Start over: confirm, and the starter file is back in the editor and
  // in localStorage.
  t = Date.now();
  page.once("dialog", (d) => d.accept());
  await page.click("#btn-restart");
  await page.waitForFunction(() => window.__editor?.getModel()?.getValue().includes("Hello, world!"), null, { timeout: 60000 });
  await page.waitForTimeout(1500);
  const after = JSON.parse(await page.evaluate(() => localStorage.getItem("lessons/go/files")));
  if (!after.files["01-hello/main.go"]?.includes("Hello, world!")) throw new Error("Start over did not reach localStorage");
  result.startOverMs = Date.now() - t;

  // Narrow screen: one pane at a time.
  await page.setViewportSize({ width: 390, height: 844 });
  await page.click('#pane-switch button[data-pane="code"]');
  result.narrow = await page.evaluate(() => ({
    lessonHidden: getComputedStyle(document.querySelector("#lesson-pane")).display === "none",
    editorShown: getComputedStyle(document.querySelector("#editor-pane")).display !== "none",
  }));
  await page.screenshot({ path: root + "build/ide-narrow.png" });
  await page.setViewportSize({ width: 1400, height: 900 });
  await page.waitForTimeout(500);
  await page.screenshot({ path: root + "build/ide-desktop.png" });
  result.marks = await page.evaluate(() => window.__course.marks);
  result.consoleErrors = errors;
  console.log(JSON.stringify(result, null, 2));
  if (errors.length) throw new Error("console errors: " + errors.join(" | "));
  console.log("ok");
} finally {
  await browser.close();
  server.kill();
}
