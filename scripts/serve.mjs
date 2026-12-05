// Static file server for local development and testing.
//
//   node scripts/serve.mjs [dir] [--port 8080] [--isolate]
//
// It serves HTTP Range requests (unkernel reads the distro image lazily with
// them), sends `application/wasm` for .wasm, and with --isolate adds the
// COOP/COEP headers that make the page cross-origin isolated. GitHub Pages
// sends no such headers, so the default (no --isolate) is what Pages gives.
import { createServer } from "node:http";
import { createReadStream, statSync } from "node:fs";
import { extname, join, normalize, resolve } from "node:path";

const args = process.argv.slice(2);
const flag = (name) => args.includes(name);
const opt = (name, def) => {
  const i = args.indexOf(name);
  return i >= 0 ? args[i + 1] : def;
};
const root = resolve(args.find((a, i) => !a.startsWith("--") && !(i > 0 && ["--port", "--prefix"].includes(args[i - 1]))) ?? "dist/nushell");
const port = Number(opt("--port", "8080"));
const isolate = flag("--isolate");
// --prefix /lessons/nushell: serve the site under that path (as the blog
// will), and nothing outside it. Like a host without directory redirects,
// /lessons/nushell (no slash) serves index.html too.
const prefix = (opt("--prefix", "") ?? "").replace(/\/+$/, "");
// --log: one JSON line per response on stdout (path, status, bytes sent),
// so tests can count what a boot downloads, the worker's requests included.
const log = flag("--log");
// --pages-cache: cache headers like GitHub Pages sends (measured on the
// blog, NOTES.md): Cache-Control max-age=600, an ETag made of the file's
// mtime and size, Last-Modified, and 304 for a matching If-None-Match.
const pagesCache = flag("--pages-cache");
const logLine = (req, status, bytes) => log && console.log(JSON.stringify({ path: new URL(req.url, "http://x").pathname, status, range: req.headers.range ?? null, bytes }));

const types = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".mjs": "text/javascript; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".json": "application/json",
  ".wasm": "application/wasm",
  ".svg": "image/svg+xml",
  ".jpg": "image/jpeg",
  ".png": "image/png",
  ".woff2": "font/woff2",
  ".md": "text/markdown; charset=utf-8",
  ".txt": "text/plain; charset=utf-8",
};

createServer((req, res) => {
  const url = new URL(req.url, "http://x");
  let pathname = decodeURIComponent(url.pathname);
  if (prefix) {
    if (pathname !== prefix && !pathname.startsWith(prefix + "/")) {
      logLine(req, 404, 0);
      return void res.writeHead(404).end("not found (outside --prefix)");
    }
    pathname = pathname.slice(prefix.length) || "/";
  }
  let path = normalize(join(root, pathname));
  if (!path.startsWith(root)) return void res.writeHead(403).end();
  let st;
  try {
    st = statSync(path);
    if (st.isDirectory()) {
      path = join(path, "index.html");
      st = statSync(path);
    }
  } catch {
    logLine(req, 404, 0);
    return void res.writeHead(404).end("not found");
  }
  const headers = {
    "Content-Type": types[extname(path)] ?? "application/octet-stream",
    "Accept-Ranges": "bytes",
    "Cache-Control": pagesCache ? "max-age=600" : "no-cache",
  };
  if (pagesCache) {
    const etag = `"${Math.floor(st.mtimeMs / 1000).toString(16)}-${st.size.toString(16)}"`;
    headers.ETag = etag;
    headers["Last-Modified"] = st.mtime.toUTCString();
    if (req.headers["if-none-match"] === etag) {
      res.writeHead(304, headers).end();
      logLine(req, 304, 0);
      return;
    }
  }
  if (isolate) {
    headers["Cross-Origin-Opener-Policy"] = "same-origin";
    headers["Cross-Origin-Embedder-Policy"] = "require-corp";
  }
  const range = /^bytes=(\d*)-(\d*)$/.exec(req.headers.range ?? "");
  if (range) {
    let start = range[1] === "" ? st.size - Number(range[2]) : Number(range[1]);
    let end = range[1] === "" || range[2] === "" ? st.size - 1 : Number(range[2]);
    end = Math.min(end, st.size - 1);
    if (start > end || start < 0) {
      res.writeHead(416, { "Content-Range": `bytes */${st.size}` }).end();
      return;
    }
    res.writeHead(206, { ...headers, "Content-Range": `bytes ${start}-${end}/${st.size}`, "Content-Length": end - start + 1 });
    logLine(req, 206, end - start + 1);
    if (req.method === "HEAD") return void res.end();
    createReadStream(path, { start, end }).pipe(res);
    return;
  }
  res.writeHead(200, { ...headers, "Content-Length": st.size });
  logLine(req, 200, req.method === "HEAD" ? 0 : st.size);
  if (req.method === "HEAD") return void res.end();
  createReadStream(path).pipe(res);
}).listen(port, () => {
  console.log(`serving ${root} on http://localhost:${port}${prefix}/${isolate ? " (cross-origin isolated)" : ""}`);
});
