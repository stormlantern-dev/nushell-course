// Fill the Go build cache of a Go course image, inside the image itself:
// boot it, build, vet and test every lesson's solution (with its hidden
// checks) and the standard library packages lessons may use, then save
// $HOME/.cache/go-build (and gopls's cache, $HOME/.cache/gopls) as a tar
// file. scripts/build-image.nu puts that
// into the final image, so a learner's first `go run` takes seconds
// instead of minutes (the compiler runs emulated; NOTES.md, "Go in the
// guest").
//
//   node scripts/warm-go-cache.mjs <image.erofs> <out dir>
//
// It runs as the course user with the course's environment (go.env in the
// image), because cache entries are keyed by the exact build settings.
import { createKernel, nodeFs } from "unkernel";

const [image, out] = process.argv.slice(2);
if (!image || !out) {
  console.error("usage: node scripts/warm-go-cache.mjs <image.erofs> <out dir>");
  process.exit(2);
}

// Packages a learner may import (tracks/go/LESSONS.md): built even when no
// lesson does, so experiments stay fast too.
const EXTRA = "fmt strings strconv unicode unicode/utf8 errors math sort slices maps cmp iter bytes bufio io os time sync sync/atomic context encoding/json testing flag regexp log net/http net/http/httptest";

const script = `
set -e
export HOME=/home/user
cd /tmp
go version
mkdir -p /tmp/warm/extra
cd /tmp/warm/extra
printf 'module extra\\n\\ngo 1.27\\n' > go.mod
echo "== std packages"
go build ${EXTRA}
for d in /opt/training/lessons/*/; do
  slug=$(basename "$d")
  w=/tmp/warm/$slug
  rm -rf "$w"; mkdir -p "$w"
  cp -r "$d"solution/. "$w"/
  [ -d "$d"check/impl ] && cp -r "$d"check/impl/. "$w"/
  [ -d "$d"check ] && find "$d"check -name '*_test.go' -not -path '*/mutants/*' -not -path '*/impl/*' | while read f; do
    rel=\${f#"$d"check/}; mkdir -p "$w/$(dirname "$rel")"; cp "$f" "$w/$rel"; done
  cd "$w"
  start=$(date +%s)
  go build ./... >/dev/null
  go vet ./... || true
  go test -count=1 ./... >/dev/null || echo "   ($slug: tests failed)"
  echo "== $slug $(( $(date +%s) - start ))s"
done
du -sh $HOME/.cache/go-build
# gopls's cache (web/lsp.js): every lesson's solution type-checked where
# the page has its files (~/course/<lesson>), so the editor's first
# completion loads the standard library's facts instead of computing them.
echo "== gopls"
for d in /opt/training/lessons/*/; do
  slug=$(basename "$d")
  w=$HOME/course/$slug
  mkdir -p "$w"
  cp -r "$d"solution/. "$w"/
  cd "$w"
  start=$(date +%s)
  gopls check $(find . -name '*.go' -not -name '*_test.go') >/dev/null 2>&1 || true
  echo "== gopls $slug $(( $(date +%s) - start ))s"
done
cd /tmp
rm -rf $HOME/course
du -sh $HOME/.cache/gopls
tar -C $HOME/.cache -cf /tmp/go-build.tar go-build gopls
`;

const t0 = performance.now();
const vm = await createKernel({ distro: image, memoryMiB: 1024, mounts: { "/out": nodeFs(out) } });
const r = await vm.exec("sh", ["-c", script], { user: "user", cwd: "/home/user" , encoding: "utf8", maxBuffer: 256 << 20 });
process.stdout.write(r.stdout);
process.stderr.write(r.stderr);
// The mount is root's; the tar file is the course user's.
if (r.exitCode === 0) {
  const c = await vm.exec("cp", ["/tmp/go-build.tar", "/out/go-build.tar"], { user: "root" });
  if (c.exitCode !== 0) throw new Error("copy out: " + c.stderr);
}
console.log(`warm-go-cache: exit ${r.exitCode}, ${Math.round((performance.now() - t0) / 1000)} s`);
process.exit(r.exitCode === 0 ? 0 : 1);
