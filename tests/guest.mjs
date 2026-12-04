// Boot build/course.erofs in Node, start nu on a pty the way the page does,
// and drive the course like a learner: wait for the welcome text, run
// `lesson 1`, a wrong and a right `check 1`, and `lesson`.
//
//   node tests/guest.mjs
import { createKernel } from "unkernel";

const image = new URL("../build/course.erofs", import.meta.url).pathname;
const t0 = performance.now();
const vm = await createKernel({ distro: image, memoryMiB: 256 });
const tKernel = performance.now();
const pty = await vm.spawn("nu", [], { cols: 100, rows: 40, env: { TERM: "xterm-256color" } });

let screen = "";
const strip = (s) => s.replace(/\x1b\[[0-9;?]*[ -\/]*[@-~]/g, "").replace(/\x1b\][^\x07\x1b]*(\x07|\x1b\\)/g, "");
const plain = () => strip(screen);
// nu's line editor asks the terminal where the cursor is (DSR, ESC [ 6 n)
// before it draws a prompt, and reads keys as the answer until one comes.
// A real terminal (ghostty-web on the page) answers; here we do.
let dsr = 0;
pty.output.pipeTo(new WritableStream({
  write: (b) => {
    const text = new TextDecoder().decode(b);
    screen += text;
    for (const _ of text.matchAll(/\x1b\[6n/g)) {
      dsr++;
      pty.write("\x1b[1;1R");
    }
  },
}));

async function waitFor(text, ms = 30000) {
  const start = performance.now();
  while (!plain().includes(text)) {
    if (performance.now() - start > ms) throw new Error(`timeout waiting for ${JSON.stringify(text)}\n--- screen ---\n${plain()}`);
    await new Promise((r) => setTimeout(r, 50));
  }
  return Math.round(performance.now() - start);
}
const steps = [];
async function type(line, expect) {
  const mark = screen.length;
  await pty.write(line + "\r");
  const start = performance.now();
  while (!strip(screen.slice(mark)).includes(expect)) {
    if (performance.now() - start > 30000) throw new Error(`timeout after ${JSON.stringify(line)} waiting for ${JSON.stringify(expect)}\n--- screen ---\n${strip(screen.slice(mark))}`);
    await new Promise((r) => setTimeout(r, 50));
  }
  steps.push({ line, ms: Math.round(performance.now() - start) });
}

const welcomeMs = await waitFor("Welcome to the Nushell course!");
await type("lesson 1", "Lesson 1");
await type("check 1 { 7 }", "Not yet");
await type("check 1 { open data/services.csv | length }", "Correct");
await type("cd /tmp", "/tmp");
await type("check 1 { open data/services.csv | length }", "Correct");
await type("lesson", "1 of 11 done");
await type("$env.TERM", "xterm-256color");

console.log(JSON.stringify({
  createKernelMs: Math.round(tKernel - t0),
  welcomeAfterSpawnMs: welcomeMs,
  steps,
  cursorQueriesAnswered: dsr,
}, null, 2));
console.log("ok");
process.exit(0);
