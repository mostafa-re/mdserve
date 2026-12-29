#!/bin/sh
# Copy the embedded front-end libraries from npm, at the versions pinned in
# internal/web/package.json. CI runs this too and fails if assets/ differs, so
# the bundle always matches what npm published. Needs node and npm.
set -eu
cd "$(dirname "$0")/.."

assets=internal/web/assets
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

deps="$(node -p 'Object.entries(require("./internal/web/package.json").dependencies).map(d => d.join("@")).join("\n")')"
for dep in $deps; do
  name="${dep%@*}"
  echo "vendor: $dep"
  mkdir -p "$tmp/$name"
  tarball="$(npm pack "$dep" --silent --pack-destination "$tmp")"
  tar -xzf "$tmp/$tarball" -C "$tmp/$name" --strip-components 1
done

cp "$tmp/marked/marked.min.js" "$assets/"
cp "$tmp/marked-footnote/dist/index.umd.js" "$assets/marked-footnote.umd.js"
cp "$tmp/mermaid/dist/mermaid.min.js" "$assets/"

hljs="$tmp/@highlightjs/cdn-assets"
cp "$hljs/highlight.min.js" "$assets/"
cp "$hljs/styles/atom-one-dark.min.css" "$assets/hljs-dark.css"
cp "$hljs/styles/atom-one-light.min.css" "$assets/hljs-theme.css"

katex="$tmp/katex/dist"
cp "$katex/katex.min.js" "$katex/contrib/auto-render.min.js" "$assets/"
cp "$katex"/fonts/*.woff2 "$assets/fonts/"
# every browser we support reads woff2, so drop the older font formats
sed -E 's/,url\([^)]*\) format\("(woff|truetype)"\)//g' "$katex/katex.min.css" > "$assets/katex.min.css"
