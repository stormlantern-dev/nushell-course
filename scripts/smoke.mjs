// Boot build/nushell.erofs in Node and run nu non-interactively.
//   node scripts/smoke.mjs ['nu code']
import { createKernel } from "unkernel";
const code = process.argv[2] ?? "version | select version build_target | to nuon";
const t0 = performance.now();
const vm = await createKernel({ distro: new URL("../build/nushell.erofs", import.meta.url).pathname, memoryMiB: 512 });
const t1 = performance.now();
const r = await vm.exec("nu", ["-c", code], { env: { TERM: "xterm-256color" } });
const t2 = performance.now();
process.stdout.write(r.stdout);
if (r.stderr) process.stderr.write(r.stderr);
console.error(`exit ${r.exitCode}; createKernel ${(t1 - t0) | 0} ms, nu -c ${(t2 - t1) | 0} ms`);
await vm.stop?.();
process.exit(r.exitCode ?? 1);
