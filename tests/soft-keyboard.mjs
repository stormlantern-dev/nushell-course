// Soft-keyboard input (Android Gboard and similar): text that arrives only
// through `beforeinput`, without a usable keydown, must reach the shell once;
// desktop keys and IME composition must not be doubled.
//
//   node tests/soft-keyboard.mjs [--browser chromium|firefox]
//
// Serves dist/ and records what the terminal hands to the pty (term.onData).
import { spawn } from "node:child_process";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const which = args.includes("--browser") ? args[args.indexOf("--browser") + 1] : "chromium";
const port = 19000 + Math.floor(Math.random() * 1000);
const server = spawn(process.execPath, ["scripts/serve.mjs", "dist", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));

const browser = which === "firefox"
  ? await firefox.launch({ executablePath: "/usr/bin/firefox", headless: true, channel: "moz-firefox" })
  : await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });
const context = await browser.newContext(which === "chromium" ? { viewport: { width: 393, height: 852 }, isMobile: true, hasTouch: true } : { viewport: { width: 393, height: 852 } });
const page = await context.newPage();
const errors = [];
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && errors.push(m.text()));

const screen = () => page.evaluate(() => {
  const b = window.__term.buffer.active;
  const out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i)?.translateToString(true) ?? "");
  return out.join("\n");
});
const waitFor = async (text, ms = 30000) => {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if ((await screen()).includes(text)) return true;
    await page.waitForTimeout(100);
  }
  throw new Error(`timed out waiting for ${JSON.stringify(text)}\n${await screen()}`);
};

await page.goto(`http://localhost:${port}/`);
await page.waitForFunction(() => window.__term, null, { timeout: 30000 });
await waitFor("0/11");
await page.evaluate(() => {
  window.__sent = [];
  window.__term.onData((d) => window.__sent.push(d));
  window.__term.textarea.focus();
});
// The terminal also answers nu's cursor-position queries (ESC [ row ; col R)
// through onData; those are not typed input, so leave them out.
const take = () => page.evaluate(() => window.__sent.splice(0).join("").replace(/\x1b\[\d+;\d+R/g, ""));

// What Android Chrome/Brave with Gboard does for one character: keydown with
// keyCode 229 / key "Unidentified", then a cancelable beforeinput.
const android = (inputType, data = null) => page.evaluate(([inputType, data]) => {
  const t = window.__term.textarea;
  const kd = new KeyboardEvent("keydown", { key: "Unidentified", bubbles: true, cancelable: true });
  Object.defineProperty(kd, "keyCode", { get: () => 229 });
  t.dispatchEvent(kd);
  t.dispatchEvent(new InputEvent("beforeinput", { inputType, data, bubbles: true, cancelable: true }));
}, [inputType, data]);

const results = [];
const expect = (name, got, want) => {
  const ok = got === want;
  results.push({ name, ok, got: JSON.stringify(got), want: JSON.stringify(want) });
};

for (const ch of "ls") await android("insertText", ch);
expect("android insertText per character", await take(), "ls");
await android("deleteContentBackward");
expect("android backspace", await take(), "\x7f");
await android("deleteWordBackward");
expect("android delete word", await take(), "\x17");
await android("insertLineBreak");
expect("android enter (insertLineBreak)", await take(), "\r");
await android("insertReplacementText", "lesson");
expect("autocorrect replacement is dropped", await take(), "");

// Playwright's insertText: a text commit without key events (CDP
// Input.insertText in Chromium), the same path the in-app browser's "type"
// used, which typed nothing before this fix.
await page.keyboard.insertText("abc");
expect("insertText without key events", await take(), "abc");

// Desktop keys must not be doubled.
await page.keyboard.type("xy");
expect("desktop typing", await take(), "xy");
await page.keyboard.press("Backspace");
expect("desktop backspace", await take(), "\x7f");

// IME composition (Chromium only: needs CDP): sent once, by ghostty-web's
// compositionend handler, not again by ours.
if (which === "chromium") {
  const cdp = await context.newCDPSession(page);
  await cdp.send("Input.imeSetComposition", { text: "he", selectionStart: 2, selectionEnd: 2 });
  await cdp.send("Input.imeSetComposition", { text: "hel", selectionStart: 3, selectionEnd: 3 });
  await cdp.send("Input.insertText", { text: "hello" });
  await page.waitForTimeout(100);
  expect("IME composition committed once", await take(), "hello");
}

// End to end: clear the line nu holds, then run `lesson 1` typed the Android way.
await page.keyboard.press("Control+U");
await take();
for (const ch of "lesson 1") await android("insertText", ch);
await android("insertLineBreak");
await take();
let e2e = true;
try { await waitFor("Lesson 1"); } catch { e2e = false; }
results.push({ name: "end to end: `lesson 1` typed as Android input runs", ok: e2e });

results.push({ name: "no console or page errors", ok: errors.length === 0, got: errors.join(" | ") });
console.log(JSON.stringify({ browser: which, results }, null, 1));
await browser.close();
server.kill();
process.exit(results.every((r) => r.ok) ? 0 : 1);
