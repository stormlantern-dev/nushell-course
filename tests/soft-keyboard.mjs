// Soft-keyboard input (Android Gboard and similar): text that arrives only
// through `beforeinput`/`input` and compositions, without a usable keydown,
// must reach the shell once, and a keyboard's own edits (picking a
// suggestion, autocorrect) must leave the shell's line as the keyboard
// shows it; desktop keys must not be doubled.
//
//   node tests/soft-keyboard.mjs [--browser chromium|firefox]
//
// Serves dist/ and records what the terminal hands to the pty (term.onData).
import { spawn } from "node:child_process";
import { chromium, firefox } from "playwright-core";

const args = process.argv.slice(2);
const which = args.includes("--browser") ? args[args.indexOf("--browser") + 1] : "chromium";
const port = 19000 + Math.floor(Math.random() * 1000);
const server = spawn(process.execPath, ["scripts/serve.mjs", "dist/nushell", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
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

// What the shell's line holds after a stream of input: DEL removes a
// character, ^W a word, anything else is typed.
const line = (stream, from = "") => {
  let l = Array.from(from);
  for (const c of Array.from(stream)) {
    if (c === "\x7f") l.pop();
    else if (c === "\x17") { while (l.length && l.at(-1) === " ") l.pop(); while (l.length && l.at(-1) !== " ") l.pop(); }
    else l.push(c);
  }
  return l.join("");
};
const cdp = which === "chromium" ? await context.newCDPSession(page) : null;
// Trusted keyboard edits, as an Android keyboard makes them (Chromium):
// commit text, or compose over a range of the text field.
const commit = (text) => cdp.send("Input.insertText", { text });
const compose = (text, from, to) => cdp.send("Input.imeSetComposition", {
  text, selectionStart: text.length, selectionEnd: text.length, replacementStart: from, replacementEnd: to,
});
const clearLine = async () => {
  await page.keyboard.press("Control+U"); // a real key: also empties the textarea
  await take();
};

if (cdp) {
  // The report: type "lengg", pick the suggestion "length".
  for (const ch of "lengg") await commit(ch);
  let sent = await take();
  expect("letters, one by one", sent, "lengg");
  await compose("lengg", 0, 5); // the keyboard marks the word it will replace
  await commit("length");
  sent += await take();
  expect("picking a suggestion replaces the word", line(sent), "length");
  await clearLine();

  // Autocorrect on space.
  for (const ch of "teh") await commit(ch);
  await compose("teh", 0, 3);
  await commit("the ");
  expect("autocorrect replaces the word", line(await take()), "the ");
  await clearLine();

  // A second word after a space: only that word is replaced.
  for (const ch of "ls dta") await commit(ch);
  await compose("dta", 3, 6);
  await commit("data");
  expect("a correction leaves earlier words alone", line(await take()), "ls data");
  await clearLine();

  // A word composed letter by letter shows as it is typed and is sent once.
  await compose("he", 0, 0);
  const live = await take();
  await compose("hel", 0, 2);
  await commit("hello");
  const rest = await take();
  expect("composition shows while composing", live, "he");
  expect("composition committed once", line(live + rest), "hello");
  await clearLine();
}

// Keys Android sends as beforeinput without changing the field (the
// field is empty after a reset): sent as keys.
await android("deleteContentBackward");
expect("android backspace on an empty field", await take(), "\x7f");
await android("deleteWordBackward");
expect("android delete word on an empty field", await take(), "\x17");
await android("insertLineBreak");
expect("android enter (insertLineBreak)", await take(), "\r");

// Playwright's insertText: a text commit without key events (CDP
// Input.insertText in Chromium, only `input` in Firefox).
await page.keyboard.insertText("abc");
expect("insertText without key events", line(await take()), "abc");
await clearLine();

// Desktop keys must not be doubled.
await page.keyboard.type("xy");
expect("desktop typing", await take(), "xy");
await page.keyboard.press("Backspace");
expect("desktop backspace", await take(), "\x7f");
// Text typed after desktop keys starts from an empty field.
await page.keyboard.insertText("z");
expect("soft keyboard after desktop keys", await take(), "z");
await page.keyboard.press("Backspace");
await take();

// End to end: clear the line nu holds, then run `lesson 1` typed the Android way.
await page.keyboard.press("Control+U");
await take();
for (const ch of "lesson 1") await (cdp ? commit(ch) : page.keyboard.insertText(ch));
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
