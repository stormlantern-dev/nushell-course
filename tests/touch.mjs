// Touch screens: a swipe scrolls the terminal's scrollback (with momentum),
// a tap still focuses it, and the key bar sends the keys a phone keyboard
// lacks (Tab, Esc, arrows, sticky Ctrl).
//
//   node tests/touch.mjs        (Chromium, mobile emulation)
import { spawn } from "node:child_process";
import { chromium } from "playwright-core";

const port = 19000 + Math.floor(Math.random() * 1000);
const server = spawn(process.execPath, ["scripts/serve.mjs", "dist/nushell", "--port", String(port)], { stdio: ["ignore", "pipe", "inherit"] });
await new Promise((r) => server.stdout.once("data", r));
const browser = await chromium.launch({ executablePath: "/usr/bin/chromium", headless: true });
const context = await browser.newContext({ viewport: { width: 393, height: 852 }, deviceScaleFactor: 2, isMobile: true, hasTouch: true });
const page = await context.newPage();
const errors = [];
page.on("pageerror", (e) => errors.push(String(e)));
page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
const cdp = await context.newCDPSession(page);

const screen = () => page.evaluate(() => {
  const b = window.__term.buffer.active, out = [];
  for (let i = 0; i < b.length; i++) out.push(b.getLine(i)?.translateToString(true) ?? "");
  return out.join("\n");
});
const waitFor = async (text, ms = 60000) => {
  const end = Date.now() + ms;
  while (Date.now() < end) {
    if ((await screen()).includes(text)) return;
    await page.waitForTimeout(100);
  }
  throw new Error(`timed out waiting for ${JSON.stringify(text)}`);
};
const results = [];
const expect = (name, ok, detail = "") => results.push({ name, ok: !!ok, detail });

// A one-finger swipe from y0 to y1 in `steps` moves, `ms` apart.
const swipe = async (x, y0, y1, steps = 12, ms = 16) => {
  await cdp.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [{ x, y: y0 }] });
  for (let i = 1; i <= steps; i++) {
    await cdp.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ x, y: y0 + ((y1 - y0) * i) / steps }] });
    await page.waitForTimeout(ms);
  }
  await cdp.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
};
const vy = () => page.evaluate(() => window.__term.viewportY);

let fail = null;
try {
  await page.goto(`http://localhost:${port}/`);
  await page.waitForFunction(() => window.__term, null, { timeout: 30000 });
  await waitFor("0/11");
  expect("no focus at load on a touch screen (keyboard waits for a tap)", await page.evaluate(() => document.activeElement !== window.__term.textarea));
  const bar = await page.evaluate(() => {
    const b = document.getElementById("keys");
    return { visible: !b.hidden && getComputedStyle(b).display !== "none", buttons: b.querySelectorAll("button").length, h: b.getBoundingClientRect().height };
  });
  expect("key bar shown on a touch screen", bar.visible && bar.buttons > 8, JSON.stringify(bar));
  // Every key in view and big enough to hit, on this phone and a 320 px one.
  const keysInView = () => page.evaluate(() => {
    const bs = [...document.querySelectorAll("#keys button")].map((b) => b.getBoundingClientRect());
    return { inView: bs.every((r) => r.left >= 0 && r.right <= innerWidth + 0.5), narrowest: Math.round(Math.min(...bs.map((r) => r.width))) };
  });
  for (const width of [393, 320]) {
    await page.setViewportSize({ width, height: 852 });
    await page.waitForTimeout(300);
    const k = await keysInView();
    expect(`every key in view at ${width} px`, k.inView && k.narrowest >= 26, `narrowest ${k.narrowest} px`);
  }
  await page.setViewportSize({ width: 393, height: 852 });
  await page.waitForTimeout(300);

  await page.evaluate(() => {
    window.__sent = [];
    window.__term.onData((d) => window.__sent.push(d));
    window.__term.textarea.focus();
  });
  const take = () => page.evaluate(() => window.__sent.splice(0).join("").replace(/\x1b\[\d+;\d+R/g, ""));
  await page.keyboard.type("1..200 | each {|i| $'row ($i)' } | str join (char nl)\r");
  await waitFor("row 200");
  await page.waitForTimeout(300);
  await take();

  expect("starts at the bottom", (await vy()) === 0);
  await swipe(200, 200, 600); // finger down: older lines
  const afterSwipe = await vy();
  await page.waitForTimeout(800);
  const afterMomentum = await vy();
  expect("swipe down scrolls back", afterSwipe > 10, `viewportY ${afterSwipe}`);
  expect("momentum keeps scrolling after release", afterMomentum > afterSwipe, `${afterSwipe} → ${afterMomentum}`);
  await swipe(200, 650, 100, 10, 16);
  await page.waitForTimeout(1500);
  expect("swipe up returns to the bottom", (await vy()) === 0, `viewportY ${await vy()}`);
  expect("swipes send nothing to the shell", (await take()) === "");

  // A swipe must not bring up the keyboard: with the terminal unfocused
  // (keyboard closed), scrolling leaves it unfocused.
  await page.evaluate(() => {
    document.activeElement?.blur();
    window.__focused = [];
    document.addEventListener("focusin", (e) => window.__focused.push(e.target.tagName), { capture: true });
  });
  await swipe(200, 200, 500);
  await page.waitForTimeout(800);
  await swipe(200, 600, 150, 8, 30); // slow, short swipe: no momentum
  await page.waitForTimeout(1500);
  const focused = await page.evaluate(() => ({ active: document.activeElement?.tagName, events: window.__focused }));
  expect("a swipe does not focus the terminal (no keyboard)", focused.events.length === 0 && focused.active !== "TEXTAREA", JSON.stringify(focused));
  await swipe(200, 650, 100, 10, 16);
  await page.waitForTimeout(1500);

  // Focused without a keyboard (as after the back gesture): Android would
  // bring the keyboard up when the finger lifts, so a swipe lets go of
  // the focus.
  await page.evaluate(() => window.__term.textarea.focus());
  await swipe(200, 200, 500, 8, 30);
  await page.waitForTimeout(300);
  expect("a swipe drops a focus that has no keyboard", await page.evaluate(() => document.activeElement !== window.__term.textarea));
  // With the keyboard up (the viewport shrinks), a swipe keeps it.
  await page.evaluate(() => window.__term.textarea.focus());
  await page.setViewportSize({ width: 393, height: 500 });
  await page.waitForTimeout(300);
  await swipe(200, 150, 400, 8, 30);
  await page.waitForTimeout(300);
  expect("a swipe keeps the keyboard that is up", await page.evaluate(() => document.activeElement === window.__term.textarea));
  await page.setViewportSize({ width: 393, height: 852 });
  await page.waitForTimeout(300);
  await swipe(200, 650, 100, 10, 16);
  await page.waitForTimeout(1500);

  // A tap is still a tap: no scroll.
  await page.evaluate(() => document.activeElement?.blur());
  await page.touchscreen.tap(200, 400);
  await page.waitForTimeout(200);
  expect("tap focuses the terminal", await page.evaluate(() => document.activeElement === window.__term.textarea));
  expect("tap does not scroll", (await vy()) === 0);

  const press = (label) => page.evaluate((label) => {
    const b = [...document.querySelectorAll("#keys button")].find((x) => x.textContent === label);
    b.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true, cancelable: true, pointerType: "touch" }));
    b.dispatchEvent(new PointerEvent("pointerup", { bubbles: true, pointerType: "touch" }));
  }, label);
  // Sticky Ctrl, then a letter from the (soft) keyboard.
  await press("Ctrl");
  expect("Ctrl shows pressed", await page.evaluate(() => document.querySelector("#keys [data-ctrl]").getAttribute("aria-pressed") === "true"));
  // The Ctrl is applied on the way to the shell, so check what the shell
  // does: Ctrl+c must stop a running command.
  await press("Ctrl"); // off again
  await page.keyboard.type("sleep 20sec; 'not stopped'\r");
  await page.waitForTimeout(1500);
  await press("Ctrl");
  await page.keyboard.insertText("c");
  const t0 = Date.now();
  await page.keyboard.type("'after ' + 'ctrl-c'\r");
  await waitFor("after ctrl-c", 8000).catch(() => {});
  const s = await screen();
  const stopped = s.includes("Operation interrupted") && s.includes("after ctrl-c");
  expect("Ctrl + c (soft keyboard) stops a command", stopped, stopped ? `${Date.now() - t0} ms` : s.split("\n").filter(Boolean).slice(-12).join("\n"));
  expect("Ctrl is released after one key", await page.evaluate(() => document.querySelector("#keys [data-ctrl]").getAttribute("aria-pressed") === "false"));
  await take();
  for (const [label, want] of [["Tab", "\t"], ["Esc", "\x1b"], ["↑", "\x1b[A"], ["|", "|"], ["^C", "\x03"]]) {
    await press(label);
    expect(`key bar: ${label}`, (await take()) === want);
  }
  expect("key bar keeps the focus", await page.evaluate(() => document.activeElement === window.__term.textarea));
  await page.keyboard.press("Backspace");
  await take();
  // The bar takes room from the terminal, which fits above it.
  const fits = await page.evaluate(() => {
    const t = window.__term, c = t.canvas.getBoundingClientRect(), k = document.getElementById("keys").getBoundingClientRect();
    return c.bottom <= k.top + 1;
  });
  expect("terminal ends above the key bar", fits);
  await page.screenshot({ path: "build/touch-keys.png" });
} catch (e) {
  fail = e;
}
for (const r of results) console.log(`${r.ok ? "ok  " : "FAIL"} ${r.name}${r.detail ? `  (${r.detail})` : ""}`);
if (errors.length) console.log("errors:", errors);
if (fail) console.log("fail:", fail.message);
await browser.close();
server.kill();
process.exit(fail || errors.length || results.some((r) => !r.ok) ? 1 : 0);
