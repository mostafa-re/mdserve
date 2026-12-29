// Package web holds mdserve's embedded front-end: the reader page (an HTML
// template string) and the vendor bundle it uses (marked, highlight.js, mermaid,
// KaTeX + fonts), served at /vendor/. Keeping it all here lets the binary stay
// fully offline.
package web

// PageHTML is the single-page reader shell, ported from the standalone Python
// md_reader.py and adapted for mdserve. It renders Markdown client-side with the
// embedded vendor bundle (marked + highlight.js + mermaid + KaTeX, all under
// /vendor/), so the page is fully offline. Differences from the original:
//   - all icons are Google Material Symbols (Rounded) instead of hand-drawn ones
//   - the bookmark / "where you left off" reading marker is removed
//   - the sidebar carries an mdserve logo + title above the file filter
//   - per-doc scroll position lives in localStorage (no server-side state API)
//
// The live reader and every page of a static build are this same page. Live, it
// loads the tree, file contents, and changes from /api/tree, /raw and /api/poll.
// In a static build MDSERVE.doc names the doc, already rendered in #page, and the
// tree and search text come from vendor/nav.js and vendor/search.js: scripts,
// because a page opened from disk can't fetch. Package server fills in the
// __SENTINELS__; __ROOT__ leads to the site root ("/" live).
const PageHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>__TITLE__</title>
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='7' fill='%232f81f7'/%3E%3Cpath d='M9 11h14M9 16h14M9 21h9' fill='none' stroke='white' stroke-width='2.4' stroke-linecap='round'/%3E%3C/svg%3E">
<link id="hljs-light" rel="stylesheet" href="__ROOT__vendor/hljs-theme.css">
<link id="hljs-dark" rel="stylesheet" href="__ROOT__vendor/hljs-dark.css">
<link rel="stylesheet" href="__ROOT__vendor/katex.min.css">
<script nonce="__NONCE__">window.MDSERVE={reload:__RELOAD__,root:"__ROOT__",doc:__DOC__,defaultDoc:__DEFAULT__};</script>
<style>
` + ReaderCSS + `</style>
</head>
<body data-theme="dark" data-font="sans">
<script nonce="__NONCE__">
// Before the first paint, so a page opens in the look last used. A page without
// storage (a sandbox, or blocked cookies) still works; it just forgets.
const store = (()=>{ try{ localStorage.getItem("x"); return localStorage; }catch(e){ return {getItem(){ return null; }, setItem(){}}; } })();
const STATIC = window.MDSERVE.doc !== null, ROOT = window.MDSERVE.root;
const NONCE = document.currentScript.nonce; // lets this page's scripts add another
const narrow = matchMedia("(max-width:900px)");
function paintTheme(t){
  document.body.dataset.theme = t;
  document.getElementById("hljs-light").disabled = t==="dark";
  document.getElementById("hljs-dark").disabled = t!=="dark";
}
// a rail opens as it was left, but closed on a small screen, where it covers the page
function setRail(id, key){
  const el = document.getElementById(id), w = parseInt(store.getItem(key+"W"));
  el.classList.toggle("collapsed", narrow.matches || store.getItem(key)==="1");
  if(w) el.style.width = w+"px";
}
paintTheme(store.getItem("mdr-theme") || (STATIC && !matchMedia("(prefers-color-scheme: dark)").matches ? "warm" : "dark"));
document.body.dataset.font = store.getItem("mdr-font") || "sans";
</script>

<aside id="sidebar">
  <a id="brand"><svg class="logo" viewBox="0 0 32 32"><rect width="32" height="32" rx="7" fill="#2f81f7"/><path d="M9 11h14M9 16h14M9 21h9" fill="none" stroke="#fff" stroke-width="2.4" stroke-linecap="round"/></svg><span dir="auto" class="name">__NAME__</span><span class="cwd" id="rootname"></span></a>
  <div class="rail-top">
    <div class="filter">
      <span class="sicon"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M378-329q-108.16 0-183.08-75Q120-479 120-585t75-181q75-75 181.5-75t181 75Q632-691 632-584.85 632-542 618-502q-14 40-42 75l242 240q9 8.56 9 21.78T818-143q-9 9-22.22 9-13.22 0-21.78-9L533-384q-30 26-69.96 40.5Q423.08-329 378-329Zm-1-60q81.25 0 138.13-57.5Q572-504 572-585t-56.87-138.5Q458.25-781 377-781q-82.08 0-139.54 57.5Q180-666 180-585t57.46 138.5Q294.92-389 377-389Z"/></svg></span>
      <input id="filter" type="text" dir="auto" aria-label="Search docs" placeholder="Search docs  ( / )" spellcheck="false" autocomplete="off">
      <button class="clr" id="b-clr" title="Clear"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M480-438 270-228q-9 9-21 9t-21-9q-9-9-9-21t9-21l210-210-210-210q-9-9-9-21t9-21q9-9 21-9t21 9l210 210 210-210q9-9 21-9t21 9q9 9 9 21t-9 21L522-480l210 210q9 9 9 21t-9 21q-9 9-21 9t-21-9L480-438Z"/></svg></button>
    </div>
  </div>
  <div id="tree"></div>
  <div id="sidefoot">mdserve <span class="v">__VERSION__</span></div>
  <div class="rail-resize" title="Drag to resize"></div>
</aside>
<script nonce="__NONCE__">setRail("sidebar","mdr-side");</script>

<section id="main">
  <div id="toolbar">
    <button class="tbtn" id="b-side" title="Toggle file list (Cmd/Ctrl B)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M663-380v-200q0-9.92-9.5-13.46Q644-597 637-590l-89 89q-9 9-9 21t9 21l89 89q7 7 16.5 3.46T663-380ZM180-120q-24.75 0-42.37-17.63Q120-155.25 120-180v-600q0-24.75 17.63-42.38Q155.25-840 180-840h600q24.75 0 42.38 17.62Q840-804.75 840-780v600q0 24.75-17.62 42.37Q804.75-120 780-120H180Zm207-60h393v-600H387v600Z"/></svg></button>
    <div class="sep"></div>
    <button class="tbtn" id="b-zout" title="Zoom out (Ctrl -)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M305-556q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h141q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H305Zm73 227q-108.16 0-183.08-75Q120-479 120-585t75-181q75-75 181.5-75t181 75Q632-691 632-584.85 632-542 618-502q-14 40-42 75l242 240q9 8.56 9 21.78T818-143q-9 9-22.22 9-13.22 0-21.78-9L533-384q-30 26-69.96 40.5Q423.08-329 378-329Zm-1-60q81.25 0 138.13-57.5Q572-504 572-585t-56.87-138.5Q458.25-781 377-781q-82.08 0-139.54 57.5Q180-666 180-585t57.46 138.5Q294.92-389 377-389Z"/></svg></button>
    <span id="zoomlbl">100%</span>
    <button class="tbtn" id="b-zin" title="Zoom in (Ctrl +)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M346-556h-52q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h52v-51q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v51h51q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5h-51v52q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-52Zm32 227q-108.16 0-183.08-75Q120-479 120-585t75-181q75-75 181.5-75t181 75Q632-691 632-584.85 632-542 618-502q-14 40-42 75l242 240q9 8.56 9 21.78T818-143q-9 9-22.22 9-13.22 0-21.78-9L533-384q-30 26-69.96 40.5Q423.08-329 378-329Zm-1-60q81.25 0 138.13-57.5Q572-504 572-585t-56.87-138.5Q458.25-781 377-781q-82.08 0-139.54 57.5Q180-666 180-585t57.46 138.5Q294.92-389 377-389Z"/></svg></button>
    <button class="tbtn" id="b-zreset" title="Reset zoom to 100% (Ctrl 0)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M481-158q-131 0-225.5-94.5T161-478v-45l-61 61q-8 8-19 8t-19-8q-8-8-8-19.5t8-19.5l108-109q9-9 21-9t21 9l109 109q8 8 8 19t-8 19q-8 8-19.5 8t-19.5-8l-61-60v45q0 107 76.5 183.5T481-218q20 0 39-2.5t36-7.5q12-3 23.5 1.5T596-211q5 11 0 22t-17 15q-24 8-48.5 12t-49.5 4Zm-1-580q-20 0-39 2.5t-36 7.5q-12 3-24-1.5T364-745q-5-11 0-22.5t16-15.5q25-8 49.5-11.5T480-798q131 0 225.5 94.5T800-478v43l61-61q8-8 19-8t19 8q8 8 8 19.5t-8 19.5L791-348q-9 9-21 9t-21-9L641-456q-8-8-8-20t8-20q8-8 20-8t20 8l59 59v-41q0-107-76.5-183.5T480-738Z"/></svg></button>
    <div class="sep"></div>
    <button class="tbtn on" id="b-select" title="Select text"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M605-105q-19 9-38 2t-28-26L412-401 294-236q-13 18-33.5 11T240-254v-564q0-19 17-27t32 3l443 348q17 14 9.5 34T713-440H505l124 269q9 19 2 38t-26 28Z"/></svg></button>
    <button class="tbtn" id="b-hand" title="Hand tool — drag to pan (H)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M402-40q-27 0-51.5-12.5T311-88L68-446q-6-9-4-20t10-18q17-15 39.5-19t44.57 13.19L280-397v-413q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v330h107v-410q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v410h107v-370q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v370h106v-290q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v580q0 63-43.5 106.5T690-40H402Z"/></svg></button>
    <div class="sep"></div>
    <button class="tbtn" id="b-theme" title="Cycle theme (warm / light / dark)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M480-120q-150 0-255-105T120-480q0-135 79.5-229T408-830q20-5 34-1t22 15q8 10 7.5 25t-8.5 35q-9 23-14 47t-5 49q0 90 63 153t153 63q25 0 48.5-4.5T754-461q22-8 38-7t26 9q10 8 13 23t-2 36q-27 121-121 200.5T480-120Z"/></svg></button>
    <button class="tbtn" id="b-font" title="Reading font (serif / sans)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M304.5-174.58Q290-189.17 290-210v-490H130q-20.83 0-35.42-14.62Q80-729.24 80-750.12 80-771 94.58-785.5 109.17-800 130-800h420q20.83 0 35.42 14.62Q600-770.76 600-749.88q0 20.88-14.58 35.38Q570.83-700 550-700H390v490q0 20.83-14.62 35.42Q360.76-160 339.88-160q-20.88 0-35.38-14.58Zm360 0Q650-189.17 650-210v-290h-80q-20.83 0-35.42-14.62Q520-529.24 520-550.12q0-20.88 14.58-35.38Q549.17-600 570-600h260q20.83 0 35.42 14.62Q880-570.76 880-549.88q0 20.88-14.58 35.38Q850.83-500 830-500h-80v290q0 20.83-14.62 35.42Q720.76-160 699.88-160q-20.88 0-35.38-14.58Z"/></svg></button>
    <button class="tbtn" id="b-full" title="Full screen"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M180-180h103q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H150q-12.75 0-21.37-8.63Q120-137.25 120-150v-133q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v103Zm600 0v-103q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v133q0 12.75-8.62 21.37Q822.75-120 810-120H677q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h103ZM180-780v103q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-133q0-12.75 8.63-21.38Q137.25-840 150-840h133q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H180Zm600 0H677q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h133q12.75 0 21.38 8.62Q840-822.75 840-810v133q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-103Z"/></svg></button>
    <button class="tbtn" id="b-print" title="Print / save as PDF"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M302-120q-24.75 0-42.37-17.63Q242-155.25 242-180v-116H140q-24.75 0-42.37-17.63Q80-331.25 80-356v-186q0-45.05 30.5-75.53Q141-648 186-648h588q45.05 0 75.53 30.47Q880-587.05 880-542v186q0 24.75-17.62 42.37Q844.75-296 820-296H718v116q0 24.75-17.62 42.37Q682.75-120 658-120H302Zm416-558H242v-102q0-24.75 17.63-42.38Q277.25-840 302-840h356q24.75 0 42.38 17.62Q718-804.75 718-780v102Zm21 185q12 0 21-9t9-21q0-12-9-21t-21-9q-12 0-21 9t-9 21q0 12 9 21t21 9ZM302-180h356v-192H302v192Z"/></svg></button>
    <button class="tbtn" id="b-find" title="Find in page (Cmd/Ctrl F)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M378-329q-108.16 0-183.08-75Q120-479 120-585t75-181q75-75 181.5-75t181 75Q632-691 632-584.85 632-542 618-502q-14 40-42 75l242 240q9 8.56 9 21.78T818-143q-9 9-22.22 9-13.22 0-21.78-9L533-384q-30 26-69.96 40.5Q423.08-329 378-329Zm-1-60q81.25 0 138.13-57.5Q572-504 572-585t-56.87-138.5Q458.25-781 377-781q-82.08 0-139.54 57.5Q180-666 180-585t57.46 138.5Q294.92-389 377-389Z"/></svg></button>
    <div id="crumb" dir="auto"></div>
    <button class="tbtn" id="b-out" title="Toggle outline (Cmd/Ctrl \\)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M150-280q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h490q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H150Zm0-170q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h490q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H150Zm0-170q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h490q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H150Zm659.5 340q-12.5 0-21-8.63-8.5-8.62-8.5-21.37 0-12 8.63-21 8.62-9 21.37-9 12 0 21 9t9 21.5q0 12.5-9 21t-21.5 8.5Zm0-170q-12.5 0-21-8.63-8.5-8.62-8.5-21.37 0-12 8.63-21 8.62-9 21.37-9 12 0 21 9t9 21.5q0 12.5-9 21t-21.5 8.5Zm0-170q-12.5 0-21-8.63-8.5-8.62-8.5-21.37 0-12 8.63-21 8.62-9 21.37-9 12 0 21 9t9 21.5q0 12.5-9 21t-21.5 8.5Z"/></svg></button>
  </div>
  <div id="progress"></div>
  <div id="findbar">
    <input id="find-in" type="text" dir="auto" aria-label="Find in page" placeholder="Find in page" spellcheck="false" autocomplete="off">
    <span id="find-count">0/0</span>
    <button class="tbtn" id="find-prev" title="Previous (Shift+Enter)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M480-554 304-378q-9 9-21 8.5t-21-9.5q-9-9-9-21.5t9-21.5l197-197q9-9 21-9t21 9l198 198q9 9 9 21t-9 21q-9 9-21.5 9t-21.5-9L480-554Z"/></svg></button>
    <button class="tbtn" id="find-next" title="Next (Enter)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M469-358q-5-2-10-7L261-563q-9-9-8.5-21.5T262-606q9-9 21.5-9t21.5 9l175 176 176-176q9-9 21-8.5t21 9.5q9 9 9 21.5t-9 21.5L501-365q-5 5-10 7t-11 2q-6 0-11-2Z"/></svg></button>
    <button class="tbtn" id="find-close" title="Close (Esc)"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M480-438 270-228q-9 9-21 9t-21-9q-9-9-9-21t9-21l210-210-210-210q-9-9-9-21t9-21q9-9 21-9t21 9l210 210 210-210q9-9 21-9t21 9q9 9 9 21t-9 21L522-480l210 210q9 9 9 21t-9 21q-9 9-21 9t-21-9L480-438Z"/></svg></button>
  </div>
  <div id="viewport">
    <div id="canvas"><div id="page">__BODY__</div></div>
  </div>
  <button id="fab-up" title="Go to top"><svg viewBox="0 -960 960 960" fill="currentColor"><path d="M450-686 223-459q-9 9-21 9t-21-9q-9-9-9-21t9-21l278-278q5-5 10-7t11-2q6 0 11 2t10 7l278 278q9 9 9 21t-9 21q-9 9-21 9t-21-9L510-686v496q0 13-8.5 21.5T480-160q-13 0-21.5-8.5T450-190v-496Z"/></svg></button>
</section>

<aside id="outline">
  <div class="rail-resize" title="Drag to resize"></div>
  <div class="rail-top"><span class="rail-title">Navigation</span></div>
  <div id="toc"></div>
</aside>
<script nonce="__NONCE__">setRail("outline","mdr-out");</script>

__LIBS__<script nonce="__NONCE__">
` + ReaderJS + `</script>
</body>
</html>`

// ReaderCSS and ReaderJS are the parts of PageHTML that never change. A static
// build writes them once, as files that all its pages share.
const ReaderCSS = `:root{
  --speed:.18s;
  --bar:50px;          /* shared top-bar height: toolbar + rail headers */
}
` + themeCSS + `
*{box-sizing:border-box}
html,body{height:100%;margin:0}
body{
  font-family:"Vazirmatn",-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;
  background:var(--app-bg); color:var(--ink);
  display:flex; overflow:hidden; transition:background var(--speed);
}
::selection{background:var(--sel)}
svg{fill:currentColor}
/* embedded Arabic/Persian faces — unicode-range-scoped so they apply ONLY to
   Arabic-script glyphs; Latin in the same line keeps the reading font below.
   Both are variable woff2 (one file covers every weight). */
@font-face{font-family:"Vazirmatn";src:url("__ROOT__vendor/fonts/Vazirmatn-arabic.woff2") format("woff2");
  font-weight:100 900;font-display:swap;
  unicode-range:U+0600-06FF,U+0750-077F,U+0870-088E,U+08A0-08FF,U+200C-200D,U+FB50-FDFF,U+FE70-FEFF}
@font-face{font-family:"Noto Sans Arabic";src:url("__ROOT__vendor/fonts/NotoSansArabic-arabic.woff2") format("woff2");
  font-weight:100 900;font-display:swap;
  unicode-range:U+0600-06FF,U+0750-077F,U+0870-088E,U+08A0-08FF,U+200C-200D,U+FB50-FDFF,U+FE70-FEFF}
/* reading font, toggled by the toolbar (serif default, sans optional). The
   Arabic faces are prepended so RTL text uses them while Latin falls through. */
body[data-font="serif"]{--read-font:"Vazirmatn","Iowan Old Style","Palatino Linotype",Palatino,Georgia,"Times New Roman",serif}
body[data-font="sans"]{--read-font:"Noto Sans Arabic",-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,Helvetica,Arial,sans-serif}

/* ---- left sidebar : brand + filter + file tree ---- */
#sidebar{
  flex:none; width:264px; background:var(--rail-bg); border-right:1px solid var(--border);
  display:flex; flex-direction:column; overflow:hidden; position:relative;
  transition:width var(--speed),margin var(--speed),visibility var(--speed);
}
#sidebar.collapsed{width:0!important;margin-left:-1px;border:none;visibility:hidden}
.collapsed .rail-resize{display:none}
.rail-resize{position:absolute;top:0;bottom:0;width:6px;cursor:col-resize;z-index:7}
.rail-resize:hover,.rail-resize.drag{background:var(--accent-soft)}
#sidebar .rail-resize{right:0}
#outline .rail-resize{left:0}
/* mdserve brand, sits ABOVE the file filter */
#brand{
  height:var(--bar); flex:none; display:flex; align-items:center; gap:9px;
  padding:0 13px; border-bottom:1px solid var(--border);
  font-weight:700; color:var(--ink); white-space:nowrap; overflow:hidden; user-select:none; text-decoration:none;
}
#brand .logo{width:22px;height:22px;border-radius:6px;flex:none}
#brand .logo rect{fill:var(--logo)}
#brand .name{font-size:15px;letter-spacing:.01em;overflow:hidden;text-overflow:ellipsis}
/* version footer pinned to the bottom of the sidebar (takes a sliver off the tree) */
#sidefoot{flex:none;padding:7px 13px;border-top:1px solid var(--border);
  font-size:11px;color:var(--faint);white-space:nowrap;overflow:hidden;text-overflow:ellipsis;
  font-variant-numeric:tabular-nums;letter-spacing:.01em}
#sidefoot .v{color:var(--muted);font-weight:600}
#brand .cwd{font-size:12px;font-weight:500;color:var(--muted);overflow:hidden;text-overflow:ellipsis;
  white-space:nowrap;max-width:120px;padding-left:9px;margin-left:2px;border-left:1px solid var(--border)}
#brand .cwd:empty{display:none}
.rail-top{
  height:var(--bar); flex:none; display:flex; align-items:center; gap:8px;
  padding:0 10px; border-bottom:1px solid var(--border); white-space:nowrap;
}
.rail-title{
  font-size:12px; letter-spacing:.13em; text-transform:uppercase;
  color:var(--muted); font-weight:700;
}
.filter{flex:1;margin:0;position:relative}
.filter input{width:100%;border:1px solid var(--border);background:var(--paper);color:var(--ink);
  border-radius:8px;padding:7px 26px 7px 30px;font:inherit;font-size:13px;outline:none;transition:border-color .12s}
.filter input::placeholder{color:var(--faint)}
.filter input:focus{border-color:var(--accent-soft)}
.filter .sicon{position:absolute;left:9px;top:50%;transform:translateY(-50%);width:14px;height:14px;
  color:var(--faint);pointer-events:none;display:flex}
.filter .sicon svg{width:14px;height:14px}
.filter .clr{position:absolute;right:7px;top:50%;transform:translateY(-50%);width:16px;height:16px;
  border:none;background:none;color:var(--faint);cursor:pointer;display:none;align-items:center;justify-content:center;padding:0}
.filter.has .clr{display:flex}
.filter .clr svg{width:14px;height:14px}
/* typing Arabic or Persian turns the whole box around */
.filter input:dir(rtl){padding:7px 30px 7px 26px}
.filter:has(input:dir(rtl)) .sicon{left:auto;right:9px}
.filter:has(input:dir(rtl)) .clr{right:auto;left:7px}
#tree{overflow:auto; padding:4px 8px 18px; flex:1}
#tree .empty-filter{padding:34px 14px;color:var(--muted);font-size:13px;line-height:1.5;text-align:center;overflow-wrap:anywhere}
#tree .empty-filter svg{width:34px;height:34px;color:var(--faint);display:block;margin:0 auto 8px}
#tree .empty-filter small{display:block;color:var(--faint);font-size:12px;margin-top:3px}
/* full-text matches, listed under the file names that match the filter */
.node:not(.hide)~#results{margin-top:8px;padding-top:8px;border-top:1px solid var(--border)}
#results .rail-title{padding:4px 8px;font-size:11px}
#results button{display:block;width:100%;border:none;background:none;color:var(--ink);font:inherit;
  text-align:start;cursor:pointer;border-radius:8px;padding:5px 8px}
#results button:hover,#results button:focus-visible{background:var(--active)}
#results .doc{display:flex;align-items:center;gap:7px;font-size:13.5px;margin-top:4px}
#results .doc .ico{width:16px;height:16px;flex:none;color:var(--muted);opacity:.75}
#results .doc .ico svg{width:16px;height:16px;display:block}
#results .doc .name{flex:1;min-width:0;font-weight:600;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
#results .doc .in{color:var(--faint);font-size:12px;font-weight:400;margin-inline-start:3px}
#results .doc .count{flex:none;font-size:11px;color:var(--muted);background:var(--active);border-radius:9px;padding:1px 7px;font-variant-numeric:tabular-nums}
#results .hit{font-size:12px;line-height:1.5;color:var(--muted);overflow-wrap:anywhere;
  width:auto;max-width:calc(100% - 15px);margin-inline-start:15px;border-start-start-radius:0;border-end-start-radius:0;border-inline-start:1px solid var(--border);padding:4px 9px}
#results mark{background:#ffe08a;color:#000;border-radius:2px}
[data-theme="dark"] #results mark{background:#6e5713;color:#fff}
.node{user-select:none}
.node.hide{display:none}
.row{
  display:flex; align-items:center; gap:7px; padding:5px 8px; border-radius:8px;
  cursor:pointer; font-family:inherit; font-size:13.5px; color:var(--ink); white-space:nowrap; line-height:1.2;
  width:100%; border:none; background:none; text-align:start; text-decoration:none;
}
.row:focus-visible,#results button:focus-visible{outline:2px solid var(--sel-strong);outline-offset:-2px}
.row:hover{background:rgba(0,0,0,.06)}
[data-theme="dark"] .row:hover{background:rgba(255,255,255,.06)}
.row.active,.row.active:hover{background:var(--sel-strong); color:#fff; font-weight:600}
.row.active .ico{opacity:1;color:#fff}
.row .ico{width:16px;height:16px;opacity:.75;flex:none;color:var(--muted);display:flex;align-items:center;justify-content:center}
.row .ico svg{width:16px;height:16px}
.row .ico .f-open,.row .ico .f-closed{display:flex;align-items:center;justify-content:center}
.row .ico .f-closed{display:none}
.node.closed > .row .ico .f-open{display:none}
.node.closed > .row .ico .f-closed{display:flex}
.row .caret{width:14px;height:14px;transition:transform var(--speed);opacity:.55;flex:none;display:flex;align-items:center;justify-content:center}
.row .caret svg{width:14px;height:14px}
.node.closed > .children{display:none}
.node.closed > .row .caret{transform:rotate(-90deg)}
.children{margin-left:13px;border-left:1px dashed var(--border);padding-left:5px}
.row .name{overflow:hidden;text-overflow:ellipsis}

/* ---- center : toolbar + viewport ---- */
#main{flex:1;display:flex;flex-direction:column;overflow:hidden;min-width:0;position:relative}
#toolbar{
  height:var(--bar); flex:none; display:flex; align-items:center; gap:6px;
  padding:0 12px; background:var(--rail-bg); border-bottom:1px solid var(--border); z-index:5;
}
#progress{position:absolute;top:var(--bar);left:0;height:2px;width:0;background:var(--accent);
  opacity:.55;z-index:6;pointer-events:none;transition:width .05s linear}
.tbtn{
  display:inline-flex;align-items:center;justify-content:center;gap:6px;
  height:32px;min-width:32px;padding:0 8px;border:1px solid transparent;
  background:transparent;color:var(--muted);border-radius:8px;cursor:pointer;
  font-size:13px;line-height:1;transition:all .12s;
}
.tbtn svg{width:19px;height:19px;display:block}
.tbtn:hover{background:var(--active);color:var(--ink)}
.tbtn.on{background:var(--active);color:var(--accent);border-color:var(--border)}
.tbtn:active{transform:translateY(1px)}
.sep{width:1px;height:20px;background:var(--border);margin:0 3px}
#zoomlbl{font-size:13px;min-width:46px;text-align:center;color:var(--muted);font-variant-numeric:tabular-nums}
#crumb{
  margin-left:auto;font-size:13px;color:var(--muted);white-space:nowrap;
  overflow:hidden;text-overflow:ellipsis;max-width:40vw;padding-left:10px;
}
#crumb b{color:var(--ink);font-weight:600}

#viewport{flex:1; overflow:auto; position:relative; background:var(--paper)}
#viewport.hand{cursor:grab; user-select:none}
#viewport.hand.grabbing{cursor:grabbing}
#viewport.hand #page{pointer-events:none}
#canvas{ width:calc(100% - 40px); max-width:1040px; margin:0 auto; }
#page{
  width:100%; position:relative; background:transparent; color:var(--ink);
  padding:40px 48px 96px;
  font-family:var(--read-font,"Iowan Old Style","Palatino Linotype",Palatino,Georgia,"Times New Roman",serif);
  font-size:16px; line-height:1.68; transform-origin:0 0;
  overflow-wrap:break-word;
}
/* shown instead of a doc: nothing to read, or it could not be loaded */
#empty{position:absolute;inset:0;display:grid;place-content:center;justify-items:start;
  text-align:left;padding:24px 24px 9vh;color:var(--muted);font-size:14.5px;line-height:1.6;overflow-wrap:anywhere}
#empty .badge{width:78px;height:78px;border-radius:24px;display:grid;place-items:center;margin-bottom:20px;
  background:var(--code-bg);border:1px solid var(--border);color:var(--sel-strong)}
#empty .badge svg{width:40px;height:40px}
#empty h2{max-width:440px;font-size:21px;line-height:1.3;color:var(--ink);margin:0 0 8px}
#empty p{max-width:440px;margin:0 0 6px}
#empty .hint{font-size:13px;color:var(--faint)}
#empty button{margin-top:18px;height:36px;padding:0 18px;border:none;border-radius:9px;background:var(--sel-strong);
  color:#fff;font:inherit;font-size:14px;font-weight:600;cursor:pointer}
#empty button:hover{filter:brightness(1.1)}
#empty button:focus-visible{outline:2px solid var(--sel-strong);outline-offset:3px}

/* ---- markdown content styling ---- */
#page h1,#page h2,#page h3,#page h4{line-height:1.25;font-weight:700;
  scroll-margin-top:24px;font-family:"Noto Sans Arabic",-apple-system,"Segoe UI",sans-serif}
#page h1{font-size:2.05em;margin:.2em 0 .55em;border-bottom:2px solid var(--border);padding-bottom:.28em}
#page h2{font-size:1.5em;margin:1.7em 0 .6em;border-bottom:1px solid var(--border);padding-bottom:.22em}
#page h3{font-size:1.22em;margin:1.5em 0 .5em}
#page h4{font-size:1.05em;margin:1.3em 0 .4em;color:var(--muted)}
#page p{margin:0 0 1.05em}
#page a{color:var(--accent);text-decoration:none;border-bottom:1px solid var(--accent-soft)}
#page a:hover{background:var(--sel)}
#page ul,#page ol{margin:0 0 1.05em;padding-left:1.5em}
#page li{margin:.25em 0}
#page li::marker{color:var(--accent-soft)}
#page input[type=checkbox]{margin-right:.5em;transform:scale(1.15);accent-color:var(--accent)}
#page ul.contains-task-list,#page .task-list-item{list-style:none}
#page .task-list-item{margin-left:-1.2em}
#page blockquote{margin:1.2em 0;padding:.5em 1.1em;border-left:4px solid var(--accent-soft);
  background:rgba(0,0,0,.03);color:var(--muted);border-radius:0 8px 8px 0}
[data-theme="dark"] #page blockquote{background:rgba(255,255,255,.04)}
` + contentCSS + `
#page hr{border:none;border-top:1px solid var(--border);margin:2em 0}
#page img{max-width:100%;border-radius:8px;display:block;margin:1em auto}
#page code{font-family:"SF Mono",ui-monospace,Menlo,Consolas,monospace;font-size:.86em;
  background:var(--code-bg);color:var(--code-ink);padding:.15em .42em;border-radius:5px}
#page pre{background:var(--code-bg);border:1px solid var(--border);border-radius:11px;
  padding:16px 18px;overflow:auto;margin:0 0 1.15em;line-height:1.55}
#page pre code{background:none;padding:0;font-size:13px}
/* code is always left-to-right and isolated, even inside an RTL paragraph */
#page pre,#page code{direction:ltr;unicode-bidi:isolate;text-align:left}
#page .table-wrap{max-width:100%;overflow-x:auto;margin:0 0 1.2em}
#page table{border-collapse:collapse;width:auto;margin:0;font-size:.92em;font-family:"Noto Sans Arabic",-apple-system,sans-serif}
#page th,#page td{border:1px solid var(--border);padding:8px 13px;text-align:start}
#page th{background:var(--code-bg);font-weight:700}
#page tr:nth-child(even) td{background:rgba(0,0,0,.02)}
[data-theme="dark"] #page tr:nth-child(even) td{background:rgba(255,255,255,.03)}
#page .mermaid{margin:1.3em 0;text-align:center;background:transparent}
#page .mermaid svg{max-width:100%;height:auto}
#page .katex-display{overflow:auto hidden;padding:.3em 0}
#page del{color:var(--faint)}
#page h1:first-child,#page h2:first-child{margin-top:.1em}

/* ---- right rail : outline ---- */
#outline{
  flex:none; width:248px;background:var(--rail-bg);border-left:1px solid var(--border);
  display:flex;flex-direction:column;overflow:hidden;position:relative;
  transition:width var(--speed),margin var(--speed),visibility var(--speed);
}
#outline.collapsed{width:0!important;margin-right:-1px;border:none;visibility:hidden}
#toc{overflow:auto;padding:4px 10px 20px;flex:1}
#toc a{display:block;padding:5px 10px;border-radius:7px;font-size:13px;color:var(--muted);text-decoration:none;
  white-space:nowrap;overflow:hidden;text-overflow:ellipsis;line-height:1.35}
#toc a:hover{color:var(--ink);background:rgba(0,0,0,.05)}
[data-theme="dark"] #toc a:hover{background:rgba(255,255,255,.05)}
#toc a.lvl2{padding-inline-start:22px;font-size:12.5px}
#toc a.lvl3{padding-inline-start:34px;font-size:12px}
#toc a.active{color:var(--sel-strong);font-weight:700;background:rgba(0,0,0,.04)}
[data-theme="dark"] #toc a.active{background:rgba(255,255,255,.05)}

/* scrollbars */
::-webkit-scrollbar{width:11px;height:11px}
::-webkit-scrollbar-thumb{background:var(--faint);border-radius:8px;border:3px solid var(--rail-bg)}
#viewport::-webkit-scrollbar-thumb{border-color:var(--app-bg)}
::-webkit-scrollbar-track{background:transparent}

/* floating "go to top" button */
#fab-up{position:absolute;right:22px;bottom:22px;width:40px;height:40px;border-radius:50%;
  background:var(--paper);color:var(--accent);border:1px solid var(--border);box-shadow:var(--shadow);
  cursor:pointer;display:flex;align-items:center;justify-content:center;z-index:8;
  opacity:0;pointer-events:none;transform:translateY(8px);transition:opacity .18s,transform .18s}
#fab-up.show{opacity:1;pointer-events:auto;transform:none}
#fab-up:hover{border-color:var(--accent-soft);color:var(--ink)}
#fab-up svg{width:22px;height:22px}

/* in-page find bar */
#findbar{position:absolute;top:calc(var(--bar) + 8px);right:18px;z-index:9;display:none;
  align-items:center;gap:2px;background:var(--rail-bg);border:1px solid var(--border);
  border-radius:10px;padding:5px 6px;box-shadow:var(--shadow)}
#findbar.show{display:flex}
#find-in{border:none;background:transparent;color:var(--ink);outline:none;font:inherit;font-size:13px;width:170px;padding:4px 8px}
#find-in::placeholder{color:var(--faint)}
#find-count{font-size:12px;color:var(--muted);min-width:46px;text-align:center;font-variant-numeric:tabular-nums}
mark.find{background:#ffe08a;color:#000;border-radius:2px;padding:0 1px}
[data-theme="dark"] mark.find{background:#6e5713;color:#fff}
mark.find.cur{background:#ff9f43;color:#000;box-shadow:0 0 0 2px #e07b1e}

/* small screens: the rails slide over the page, and the toolbar keeps what fits */
@media (max-width:900px){
  #sidebar,#outline{position:fixed;top:var(--bar);bottom:0;z-index:20;max-width:86vw;box-shadow:var(--shadow)}
  #sidebar{left:0}
  #outline{right:0}
  .rail-resize{display:none}
  #zoomlbl,#b-zout,#b-zin,#b-zreset,#b-select,#b-hand,#b-font,#b-full,#b-print,#toolbar .sep{display:none}
  #crumb{max-width:none;flex:1;text-align:end}
  .tbtn{height:38px;min-width:38px}
}
@media (max-width:700px){
  #canvas{width:100%}
  #page{padding:26px 20px 80px}
  #findbar{left:10px;right:10px}
  #find-in{flex:1;min-width:0}
}

@media print{
  /* chrome and overlays off */
  #sidebar,#outline,#toolbar,#progress,#findbar,#fab-up{display:none!important}
  html,body{height:auto!important;overflow:visible!important}
  body{display:block;background:#fff}
  #main{overflow:visible!important}
  #viewport{position:static!important;overflow:visible!important}
  #canvas{width:auto!important;height:auto!important;margin:0!important}
  /* the live page carries an inline pixel width + transform from zoom/layout;
     override both so content reflows to the paper instead of running off it */
  #page{box-shadow:none!important;border:none!important;transform:none!important;
    width:auto!important;max-width:100%!important;padding:0!important}
  /* wrap long code / cells that otherwise overflow the page width */
  #page pre,#page pre code{white-space:pre-wrap!important;word-break:break-word!important;overflow:visible!important}
  #page code{word-break:break-word!important}
  #page .table-wrap{overflow:visible!important}
  #page th,#page td{word-break:break-word!important}
  #page img{max-width:100%!important}
}
`

const ReaderJS = `"use strict";
` + contentJS + `
const $ = s => document.querySelector(s);
const page = $("#page"), viewport = $("#viewport"), toc = $("#toc"), canvas = $("#canvas");
let state = { path:null, failed:false, zoom:1, tool:"select", theme:document.body.dataset.theme, mtimes:{}, treeKey:"", tree:[], rootPath:"", obs:null };
let bootTarget = "";
const PATH = {
  expandMore: 'M469-358q-5-2-10-7L261-563q-9-9-8.5-21.5T262-606q9-9 21.5-9t21.5 9l175 176 176-176q9-9 21-8.5t21 9.5q9 9 9 21.5t-9 21.5L501-365q-5 5-10 7t-11 2q-6 0-11-2Z',
  folder: 'M140-160q-24 0-42-18.5T80-220v-520q0-23 18-41.5t42-18.5h256q12 0 23.5 5t19.5 13l42 42h339q23 0 41.5 18.5T880-680v460q0 23-18.5 41.5T820-160H140Z',
  folderOpen: 'M140-160q-23 0-41.5-18.5T80-220v-520q0-23 18.5-41.5T140-800h256q12 0 23.5 5t19.5 13l42 42h369q13 0 21.5 8.5T880-710q0 13-8.5 21.5T850-680H289q-57 0-103 28t-46 79v353l90-355q5-20 22-32.5t37-12.5h574q29 0 47.5 23t10.5 52l-88 339q-6 24-22 35t-41 11H140Z',
  file: 'M349-250h262q13 0 21.5-8.5T641-280q0-13-8.5-21.5T611-310H349q-13 0-21.5 8.5T319-280q0 13 8.5 21.5T349-250Zm0-170h262q13 0 21.5-8.5T641-450q0-13-8.5-21.5T611-480H349q-13 0-21.5 8.5T319-450q0 13 8.5 21.5T349-420ZM220-80q-24 0-42-18t-18-42v-680q0-24 18-42t42-18h336q12 0 23.5 5t19.5 13l183 183q8 8 13 19.5t5 23.5v496q0 24-18 42t-42 18H220Zm331-584q0 13 8.5 21.5T581-634h159L551-820v156Z',
  panelClose: 'M663-380v-200q0-9.92-9.5-13.46Q644-597 637-590l-89 89q-9 9-9 21t9 21l89 89q7 7 16.5 3.46T663-380ZM180-120q-24.75 0-42.37-17.63Q120-155.25 120-180v-600q0-24.75 17.63-42.38Q155.25-840 180-840h600q24.75 0 42.38 17.62Q840-804.75 840-780v600q0 24.75-17.62 42.37Q804.75-120 780-120H180Zm207-60h393v-600H387v600Z',
  panelOpen: 'M527-580v200q0 9.92 9.5 13.46Q546-363 553-370l89-89q9-9 9-21t-9-21l-89-89q-7-7-16.5-3.46T527-580ZM180-120q-24.75 0-42.37-17.63Q120-155.25 120-180v-600q0-24.75 17.63-42.38Q155.25-840 180-840h600q24.75 0 42.38 17.62Q840-804.75 840-780v600q0 24.75-17.62 42.37Q804.75-120 780-120H180Zm207-60h393v-600H387v600Z',
  full: 'M180-180h103q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H150q-12.75 0-21.37-8.63Q120-137.25 120-150v-133q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v103Zm600 0v-103q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v133q0 12.75-8.62 21.37Q822.75-120 810-120H677q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h103ZM180-780v103q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-133q0-12.75 8.63-21.38Q137.25-840 150-840h133q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H180Zm600 0H677q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h133q12.75 0 21.38 8.62Q840-822.75 840-810v133q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-103Z',
  missing: 'M180-820v295-4 389-680 186-186Zm129 400h134q12.75 0 21.38-8.68 8.62-8.67 8.62-21.5 0-12.82-8.62-21.32-8.63-8.5-21.38-8.5H309q-12.75 0-21.37 8.68-8.63 8.67-8.63 21.5 0 12.82 8.63 21.32 8.62 8.5 21.37 8.5Zm0 170h74q12.75 0 21.38-8.68 8.62-8.67 8.62-21.5 0-12.82-8.62-21.32-8.63-8.5-21.38-8.5h-74q-12.75 0-21.37 8.68-8.63 8.67-8.63 21.5 0 12.82 8.63 21.32 8.62 8.5 21.37 8.5ZM180-80q-24 0-42-18t-18-42v-680q0-24 18-42t42-18h336q12.44 0 23.72 5T559-862l183 183q8 8 13 19.28 5 11.28 5 23.72v91q0 13-8.68 21-8.67 8-21.5 8-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-88H541q-12.75 0-21.37-8.63Q511-651.25 511-664v-156H180v680h264q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32Q456.75-80 444-80H180Zm612.5-332.5Q849-356 849-275t-56.5 137.5Q736-81 655-81t-137.5-56.5Q461-194 461-275t56.5-137.5Q574-469 655-469t137.5 56.5ZM676-159.11q8-8.11 8-20T675.89-199q-8.11-8-20-8T636-198.89q-8 8.11-8 20t8.11 19.89q8.11 8 20 8t19.89-8.11ZM656-412q-20 0-38.29 10.04Q599.43-391.91 588-375q-5 7-1.5 14t11.5 11q6.64 3 13.29-.2 6.64-3.2 12.17-8.87Q629-367 637.31-371q8.31-4 18.28-4 14.41 0 25.41 9.35T692-342q0 11-7 19.5T670-306q-8 7-15.5 13.5T642-277q-4 6-5 13.17t-1 14.9q0 9.93 5.56 17.93 5.55 8 14.44 8 8 0 14-6.39 6-6.38 6-14.9 0-11.71 6.5-21.71t15.7-18.42Q712-296 722-310.44T732-342q0-29.53-22.35-49.77Q687.29-412 656-412Z',
  offline: 'M248-171q-88 0-148-59T40-377q0-80 50.5-134T217-577q2-14 6.5-31.5T236-640L91-785q-9-9-9-21t9-21q9-9 21-9t21 9l707 707q9 9 9 21t-9 21q-9 9-21.5 9T797-78l-94-93H248Zm0-60h397L285-591q-11 15-14.5 34t-3.5 37h-19q-62 0-105 39.5t-43 101q0 61.5 43 105T248-231Zm216-181Zm390 210-47-47q25-17 39-38t14-50q0-43-31-73.5T755-441h-67v-81q0-88-61-147.5T478.47-729q-28.47 0-60.97 9T358-691l-42-42q36-29 77.5-42.5T478-789q111 0 190.5 79T748-520v21q72-1 122 45t50 117q0 35-16.5 73.5T854-202ZM583-470Z',
  noMatch: 'm270-245 57 57q5 5 11.5 4.5T350-189q5-5 5-11.5t-5-11.5l-58-57 60-60q5-5 5-11.5t-5-11.5q-5-5-11.5-5t-11.5 5l-59 59-59-59q-5-5-11-5t-11 5q-5 5-5 11.5t5 11.5l58 59-58 58q-5 5-5 12t5 12q5 5 12 5t12-5l57-57ZM136-136q-56-56-56-134t56-134q56-56 134-56t134 56q56 56 56 134t-56 134q-56 56-134 56t-134-56Zm437-247q-14 11-31.5 21.5T508-344q-5-14-11-28.5T483-399q54-21 91.5-69.5T612-584q0-81-57-138.5T417-780q-82 0-139.5 57.5T220-584q0 17 3.5 35.5T232-517q-13 2-29 6.5T174-500q-7-18-10.5-40t-3.5-44q0-107 75-181.5T417-840q106 0 180.5 75T672-584q0 43-15 85t-41 73l242 240q9 9 9 22t-9 22q-9 9-22 9t-22-9L573-383Z',
  fullExit: 'M253-253H150q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h133q12.75 0 21.38 8.62Q313-295.75 313-283v133q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-103Zm454 0v103q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-133q0-12.75 8.63-21.38Q664.25-313 677-313h133q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H707ZM253-707v-103q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v133q0 12.75-8.62 21.37Q295.75-647 283-647H150q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h103Zm454 0h103q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H677q-12.75 0-21.37-8.63Q647-664.25 647-677v-133q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v103Z'
};
const ICONS = {
  chevron: MS(PATH.expandMore),
  folder:  MS(PATH.folder),
  folderOpen: MS(PATH.folderOpen),
  file:    MS(PATH.file)
};
// the URL that opens a doc: its own page in a static build
const docURL = (rel, frag) => STATIC ? ROOT+rel.split("/").map(encodeURIComponent).join("/")+".html"+(frag||"") : "/#"+encodeURIComponent(rel);

// $$…$$ or $…$. Prices must stay text, so there is no space just inside single
// dollars, no digit after them, and a formula that starts with a digit needs some
// TeX in it: $2\pi$ is math, "$5 or 10$" is not. (\x60 is a backtick.)
const MATH = /\$\$(?!\s*\$\$)[\s\S]+?\$\$|\$(?![\s$])(?!\d[^\\^_$]*\$)(?:\\[\s\S]|[^\\$\x60])*?(?:\\[\s\S]|[^\\$\x60\s])\$(?!\d)/;
// Apply fn to every text node under root, skipping code/math/diagram subtrees.
function mathWalk(root, fn){
  const w=document.createTreeWalker(root, NodeFilter.SHOW_TEXT, {acceptNode(n){
    return n.parentElement && n.parentElement.closest("pre,code,script,style,textarea,.katex,.mermaid")
      ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT; }});
  const out=[]; for(let n; n=w.nextNode();) out.push(n);
  for(const n of out){ const v=fn(n.nodeValue); if(v!==n.nodeValue) n.nodeValue=v; }
}

// Tag block elements dir="auto" so each picks its own direction from its first
// strong character. Works for any RTL script (Arabic, Persian, Hebrew, …) and
// LTR, even mixed in one document. Code stays LTR via CSS.
function tagDir(root){
  root.querySelectorAll("p,li,h1,h2,h3,h4,h5,h6,blockquote,td,th,dt,dd,figcaption,summary")
      .forEach(el=>el.setAttribute("dir","auto"));
  // an alert's English title must not decide its side: follow the first body block
  root.querySelectorAll(".markdown-alert>.markdown-alert-title+*").forEach(el=>{
    el.parentElement.dir = el.previousElementSibling.dir = getComputedStyle(el).direction; });
}

if(!STATIC){ // a static page is rendered already
marked.setOptions({ gfm:true, breaks:false, headerIds:false, mangle:false });
marked.use(markedFootnote());
// GitHub alerts: a quote whose first line is only [!NOTE] (or TIP, …), with
// content after it. Same markup as internal/markdown emits for the static build.
marked.use({ renderer:{ blockquote(html){
  const m = /^<p>\[!(note|tip|important|warning|caution)\][ \t]*(\n|<br>|<\/p>\s*(?=\S))/i.exec(html);
  if(!m) return false;
  const kind = m[1].toLowerCase();
  return '<div class="markdown-alert markdown-alert-'+kind+'">\n<p class="markdown-alert-title">'
    + kind[0].toUpperCase()+kind.slice(1)+'</p>\n'
    + (m[2].startsWith("</p>") ? "" : "<p>") + html.slice(m[0].length) + '</div>\n';
}}});
// Math goes through as written, for KaTeX: Markdown would drop the \\ between
// matrix rows and read _ and * as emphasis. Same rules as internal/markdown/math.go.
const BLOCK_MATH = /^ {0,3}(?:\$\$(?!\s*\$\$)(?:(?!\$\$|\n[ \t]*\n)[\s\S])+\$\$|\\\[(?!\s*\\\])(?:(?!\\\]|\n[ \t]*\n)[\s\S])+\\\])[ \t]*(?:\n+|$)/;
const INLINE_MATH = new RegExp("^(?:"+MATH.source+"|\\\\\\((?!\\s*\\\\\\))[^\\x60]+?\\\\\\))");
const escMath = s => s.replace(/&(?!#?\w+;)/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;");
const mathToken = (type, rx) => src => { const m = rx.exec(src); if(m) return {type, raw:m[0]}; };
marked.use({ extensions:[
  {name:"mathBlock", level:"block", start:src=>src.match(/\n {0,3}(?:\$\$|\\\[)/)?.index,
   tokenizer:mathToken("mathBlock", BLOCK_MATH), renderer:t=>"<p>"+escMath(t.raw.trim())+"</p>\n"},
  {name:"mathInline", level:"inline", start:src=>src.match(/\$|\\[($]/)?.index,
   tokenizer:mathToken("mathInline", INLINE_MATH), renderer:t=>escMath(t.raw)},
  // an escaped dollar sits on its own, so KaTeX can't pair it with another
  {name:"dollar", level:"inline", tokenizer:mathToken("dollar", /^\\\$/), renderer:()=>"<span>$</span>"}
]});
}

/* ---------- file tree ---------- */
async function loadTree(){
  const data = STATIC ? window.MDNAV : await (await fetch("/api/tree")).json();
  state.tree = data.tree;
  state.rootPath = (data.rootPath || "").replace(/\\/g,"/").replace(/\/$/,"");
  if(!STATIC) $("#rootname").textContent = data.root || "";
  $("#rootname").title = data.rootPath || data.root || "";
  const key = JSON.stringify(stripMtime(data.tree));
  if(key === state.treeKey) return data;
  state.treeKey = key;
  $("#tree").innerHTML = "";
  $("#tree").appendChild(renderNodes(data.tree));
  highlightActive();
  if(filterEl.value) filterTree(filterEl.value);
  if(!state.path){
    const direct = location.pathname!=="/" && location.pathname!=="/index.html" ? decodePath(location.pathname) : "";
    const want = docInTree(normalizePath(bootTarget), data.tree) || (direct && docInTree(normalizePath(direct), data.tree))
      || (location.hash || direct ? bootTarget : firstFile(data.tree));
    if(want) openFile(want);
    else showEmpty();
  }
  return data;
}
function docInTree(rel, nodes){
  if(!rel) return firstFile(nodes);
  for(const n of nodes){
    if(n.relpath===rel) return n.type==="file" ? rel : firstFile(n.children||[]);
    if(n.type==="dir"){
      const found = docInTree(rel, n.children||[]);
      if(found) return found;
    }
  }
  return null;
}
function stripMtime(nodes){
  return nodes.map(n => n.type==="dir"
    ? {n:n.name, c:stripMtime(n.children)} : {f:n.relpath});
}
// firstFile picks the doc to open on load: prefer a file at the current level
// (any "readme*" first, then index/home, else the first file here); only if this
// level has no files does it descend into folders, in order.
function firstFile(nodes){
  const files = nodes.filter(n=>n.type==="file");
  const readme = files.find(n=>/^readme/i.test(n.name));
  if(readme) return readme.relpath;
  const landing = files.find(n=>/^(index|home)\b/i.test(n.name));
  if(landing) return landing.relpath;
  if(files.length) return files[0].relpath;
  for(const n of nodes){
    const f = firstFile(n.children||[]);
    if(f) return f;
  }
  return null;
}
// folders left open, by relpath
const openDirs = (()=>{ try{ return new Set(JSON.parse(store.getItem("mdr-open"))); }catch(e){ return new Set(); } })();
function renderNodes(nodes){
  const frag = document.createDocumentFragment();
  for(const n of nodes){
    const node = document.createElement("div");
    node.className = "node";
    const row = document.createElement(n.type==="dir" ? "button" : "a");
    row.className = "row";
    row.setAttribute("dir","auto"); // RTL-named items (Arabic/Persian/Hebrew/…) flip the row
    if(n.type==="dir"){
      if(!openDirs.has(n.relpath)) node.classList.add("closed"); // the active doc's branch auto-opens
      row.innerHTML = '<span class="caret">'+ICONS.chevron+'</span><span class="ico"><span class="f-open">'+ICONS.folderOpen+'</span><span class="f-closed">'+ICONS.folder+'</span></span>';
      const nm = document.createElement("span"); nm.className="name"; nm.textContent=n.name;
      row.appendChild(nm);
      row.onclick = () => {
        if(node.classList.toggle("closed")) openDirs.delete(n.relpath); else openDirs.add(n.relpath);
        store.setItem("mdr-open", JSON.stringify([...openDirs]));
      };
      node.appendChild(row);
      const ch = document.createElement("div"); ch.className="children";
      ch.appendChild(renderNodes(n.children));
      node.appendChild(ch);
    } else {
      row.dataset.path = n.relpath;
      row.innerHTML = '<span class="caret"></span><span class="ico">'+ICONS.file+'</span>';
      const nm = document.createElement("span"); nm.className="name";
      nm.textContent = n.name.replace(/\.md$/i,"");
      row.appendChild(nm);
      row.href = docURL(n.relpath);
      if(!STATIC) row.onclick = e => {
        if(e.metaKey||e.ctrlKey||e.shiftKey) return; // the browser opens a new tab or window
        e.preventDefault(); openFile(n.relpath);
      };
      node.appendChild(row);
    }
    frag.appendChild(node);
  }
  return frag;
}
function highlightActive(){
  document.querySelectorAll(".row.active").forEach(r=>r.classList.remove("active"));
  if(!state.path) return;
  const r = document.querySelector('.row[data-path="'+cssEsc(state.path)+'"]');
  if(r){ r.classList.add("active");
    let p = r.parentElement;
    while(p){ if(p.classList && p.classList.contains("node")) p.classList.remove("closed"); p=p.parentElement; }
    r.scrollIntoView({block:"nearest"});
  }
}
const cssEsc = s => s.replace(/["\\]/g, "\\$&");

/* ---------- open + render a markdown file ---------- */
// marked turns leading tabs into spaces, which would break a copied Makefile, so
// tabs inside fenced code travel as a private-use character (\x60 is a backtick)
const TAB = "\uE000", FENCED = /^ {0,3}(\x60{3,}|~{3,})[^\n]*\n[\s\S]*?^ {0,3}\1/gm;
// anchor scrolls to a heading; hit jumps to that match of the find bar's text
async function openFile(relpath, keepScroll, anchor, hit){
  if(narrow.matches) closeRails();
  if(STATIC){
    saveScrollNow();
    location.href = docURL(relpath, hit!=null ? "#?q="+encodeURIComponent($("#find-in").value)+"&n="+hit : anchor);
    return;
  }
  if(state.path && state.path!==relpath) saveScrollNow();
  const prevRatio = keepScroll ? viewport.scrollTop / Math.max(1, viewport.scrollHeight) : null;
  let md, status = 0;
  try{
    const response = await fetch("/raw?path="+encodeURIComponent(relpath));
    status = response.status;
    if(response.ok) md = await response.text();
  }catch(e){}
  state.path = relpath;
  document.title = relpath.split("/").pop().replace(/\.md$/i,"") + " — mdserve";
  location.hash = encodeURIComponent(relpath);
  state.failed = md==null;
  if(state.failed){ showFailed(relpath, status); return; }
  store.setItem("mdr-last", relpath);
  page.innerHTML = inert(marked.parse(md.replace(FENCED, block=>block.replace(/\t/g, TAB))));
  showDoc(relpath, prevRatio, anchor, hit);
}
// frames and meta refreshes act without a script, so the CSP can't stop them; the
// static build renames them the same way
const inert = html => html.replace(/<(\/?)iframe\b/gi, "<$1doc-iframe").replace(/<meta\b/gi, "<wbr");
// showDoc finishes the doc whose HTML is in #page. ratio is where to scroll to,
// instead of where the reader last left it.
function showDoc(relpath, ratio, anchor, hit){
  $("#empty")?.remove();
  page.style.display = "";
  enhance(relpath);
  buildOutline();
  highlightActive();
  crumb(relpath);
  const place = ()=>{
    layoutPage(); applyTransform();
    if(ratio!=null) viewport.scrollTop = ratio * viewport.scrollHeight;
    else applyRatio(savedRatio(relpath));
  };
  place();
  if($("#findbar").classList.contains("show")) runFind($("#find-in").value);
  updateProgress(); updateFab();
  setTimeout(()=>{ place(); jumpTo(anchor, hit); updateProgress(); updateFab(); }, 80);
}
function jumpTo(anchor, hit){
  if(anchor) scrollToEl(byFragment(anchor));
  if(hit!=null && findMarks.length){ findIdx = Math.min(hit, findMarks.length-1); focusFind(); }
}
// a static page's address can carry "#heading", or "#?q=text&n=2" from a search
// result; returns what jumpTo needs
function readFragment(){
  const m = /^#\?q=([^&]*)&n=(\d+)$/.exec(location.hash);
  if(!m) return [location.hash, null];
  const q = decodePath(m[1]);
  try{ history.replaceState(null, "", location.pathname+location.search); }catch(e){}
  $("#find-in").value = q; $("#findbar").classList.add("show");
  if(filterEl.value!==q){ filterEl.value = q; $(".filter").classList.add("has"); filterTree(q); }
  return ["", +m[2]];
}
function crumb(relpath){
  const parts = relpath.split("/");
  const file = parts.pop().replace(/\.md$/i,"");
  $("#crumb").innerHTML = (parts.length? esc(parts.join(" / "))+" / ":"") + "<b>"+esc(file)+"</b>";
}
const esc = s => s.replace(/[&<>]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;"}[c]));

// the element a "#fragment" names; footnote ids keep their %-escapes
const byFragment = f => document.getElementById(f.slice(1)) || document.getElementById(decodePath(f.slice(1)));
// headings of the doc itself, and their text without footnote numbers
const headings = sel => [...page.querySelectorAll(sel)].filter(h=>!h.closest(".footnotes"));
function headingText(h){
  const c = h.cloneNode(true);
  c.querySelectorAll("[data-footnote-ref],.katex-mathml,.notice").forEach(e=>e.remove());
  return c.textContent;
}

/* content that can't be shown, or must not run, gets a notice in its place */
const fileName = url => /^data:/i.test(url||"") ? "" : decodePath((url||"").split(/[?#]/)[0].split("/").pop());
function replaceBlocked(relpath){
  page.querySelectorAll("script").forEach(s=>{
    if(/^$|javascript|module/i.test(s.type)) s.replaceWith(notice("block", "Script blocked", s.getAttribute("src")));
  });
  page.querySelectorAll("svg").forEach(s=>{ if(!s.childElementCount) s.replaceWith(notice("image", "Empty drawing")); });
  page.querySelectorAll("embed,object").forEach(o=>{ // an object can hold its own fallback
    if(!o.childElementCount && !o.textContent.trim()) o.replaceWith(notice("block", "Embedded file blocked", fileName(o.getAttribute("src")||o.getAttribute("data"))));
  });
  page.querySelectorAll("doc-iframe").forEach(f=>openFrame(f, relpath));
}
// openFrame shows a page from the docs folder in a sandbox, which the live server
// adds by itself. Another site waits for a click, and so does a PDF in a static
// build: browsers refuse to show a sandboxed one.
function openFrame(el, relpath){
  const src = el.getAttribute("src"), f = document.createElement("iframe");
  let url = null;
  try{ url = new URL(src, location.href); }catch(e){}
  const local = src && url && (STATIC ? url.protocol===location.protocol && url.host===location.host : localURL(src, relpath));
  if(!src || !url || el.hasAttribute("srcdoc") || !local && !/^https?:$/.test(url.protocol)){
    el.replaceWith(notice("block", "Embedded page blocked")); return;
  }
  for(const a of ["width","height","title","style","allowfullscreen"]) if(el.hasAttribute(a)) f.setAttribute(a, el.getAttribute(a));
  f.src = local && !STATIC ? fileURL(local.path)+local.hash : url.href;
  if(local && !(STATIC && /\.pdf$/i.test(url.pathname))){
    if(STATIC) f.setAttribute("sandbox", "allow-scripts allow-forms allow-popups");
    el.replaceWith(f); return;
  }
  const n = notice("page", local ? "Embedded PDF" : "Embedded page", local ? fileName(src) : url.host);
  const b = document.createElement("button"); b.type = "button"; b.textContent = "Load"; b.onclick = ()=>n.replaceWith(f);
  n.append(b); el.replaceWith(n);
}
function blockLink(a){
  if(a.childElementCount) a.removeAttribute("href");
  else a.replaceWith(notice("block", "Link blocked", a.textContent));
}
// KaTeX marks what it can't set with this color, which no doc would pick
const TEX_ERROR = "#cc0001";
// HTML pasted between dollars is not a formula; $a<b>c$ is
const HTML_IN_TEX = /<\/[a-z]+\s*>|<[a-z]{3,}\s[^<>]*=[^<>]*>/i;
function replaceBadMath(){
  page.querySelectorAll(".katex-error,.katex").forEach(k=>{
    const tex = k.matches(".katex-error") ? k.textContent : k.querySelector("annotation")?.textContent || "";
    if(k.matches(".katex-error") || k.querySelector('[style*="204, 0, 1"]') || HTML_IN_TEX.test(tex))
      (k.closest(".katex-display")||k).replaceWith(notice("error", "Formula not supported", tex.trim()));
  });
}

/* code blocks -> mermaid / highlight, headings, links, math, tables */
function enhance(relpath){
  replaceBlocked(relpath);
  tagDir(page);
  const seen={};
  if(!STATIC) headings("h1,h2,h3,h4").forEach(h=>{ // before math rewrites their text
    let id = slug(headingText(h));
    if(seen[id]!=null){ seen[id]++; id=id+"-"+seen[id]; } else seen[id]=0;
    h.id = id;
  });
  page.querySelectorAll("pre > code").forEach(code=>{
    if(code.textContent.includes(TAB)) code.textContent = code.textContent.replaceAll(TAB, "\t");
    const cls = [...code.classList].find(c=>c.startsWith("language-"));
    const lang = cls ? cls.slice(9) : "";
    if(lang==="mermaid"){
      const div = document.createElement("div");
      div.className = "mermaid";
      div.source = code.textContent;
      code.parentElement.replaceWith(div);
    } else {
      try{ hljs.highlightElement(code); }catch(e){}
    }
  });
  drawDiagrams();
  try{
    // hide every other dollar sign from KaTeX, or it would set the text between
    // two prices as math, then put them back
    const PH="\u0000";
    const rx = new RegExp(MATH.source+"|\\$","g");
    mathWalk(page, s => s.replace(rx, m => m==="$" ? PH : m));
    if(window.renderMathInElement) renderMathInElement(page,{
      delimiters:[
        {left:"$$",right:"$$",display:true},
        {left:"\\[",right:"\\]",display:true},
        {left:"$",right:"$",display:false},
        {left:"\\(",right:"\\)",display:false}
      ],
      ignoredTags:["script","noscript","style","textarea","pre","code"],
      throwOnError:false, errorColor:TEX_ERROR,
      trust: c => /^\\(href|url)$/.test(c.command) && /^https?$/.test(c.protocol)
    });
    mathWalk(page, s => s.split(PH).join("$"));
    replaceBadMath();
  }catch(e){}
  // the static build has already pointed links and images at the right files
  if(STATIC) page.querySelectorAll("a[href]").forEach(a=>{ // opened from disk, a good link is file: too
    if(/^(javascript|data|vbscript):$/.test(a.protocol) || /^\s*file:/i.test(a.getAttribute("href"))) blockLink(a);
  });
  else page.querySelectorAll("a[href]").forEach(a=>{
    const href = a.getAttribute("href");
    if(href.startsWith("#")){
      a.onclick = e=>{ e.preventDefault();
        scrollToEl(byFragment(href));
      };
    } else {
      const local = localURL(href, relpath);
      if(local){
        const doc = docInTree(local.path, state.tree) || (/\.md$/i.test(local.path) ? local.path : null);
        if(doc){
          a.setAttribute("href", docURL(doc));
          a.onclick = e=>{ e.preventDefault(); openFile(doc, false, local.hash); };
          return;
        }
        a.setAttribute("href", fileURL(local.path)+local.hash);
      } else {
        // keep app links (vscode:, obsidian:, …); drop schemes that run or embed
        // content. URL() sees through the whitespace and case tricks browsers accept.
        let scheme = "";
        try{ scheme = new URL(href, location.href).protocol; }catch(e){}
        if(/^(javascript:|data:|vbscript:|file:|)$/.test(scheme)){ blockLink(a); return; }
      }
      a.target="_blank"; a.rel="noopener noreferrer";
    }
  });
  // Resolve images with the same URL rules as links, including root-relative
  // paths and encoded filenames. Remote and data URLs stay untouched.
  page.querySelectorAll("img").forEach(img=>{
    const src=img.getAttribute("src");
    const local = !STATIC && src && !src.startsWith("#") && localURL(src, relpath);
    if(local) img.setAttribute("src", fileURL(local.path)+local.hash);
    watchImage(img, fileName(src));
  });
  page.querySelectorAll("table").forEach(t=>{
    if(t.parentElement && t.parentElement.classList.contains("table-wrap")) return;
    const w=document.createElement("div"); w.className="table-wrap";
    t.replaceWith(w); w.appendChild(t);
  });
  decorate(page);
}
// diagrams have their colors baked in, so a theme change draws them again
async function drawDiagrams(){
  const nodes = [...page.querySelectorAll(".mermaid")].filter(n=>n.source);
  if(!nodes.length) return;
  const turn = state.drawing = {};
  nodes.forEach(n=>{ n.removeAttribute("data-processed"); n.textContent = n.source; });
  try{
    mermaid.initialize({startOnLoad:false, securityLevel:"antiscript",
      theme:mermaidTheme(state.theme),
      fontFamily:'-apple-system,Segoe UI,Roboto,sans-serif'});
    await mermaid.run({nodes, suppressErrors:true});
  }catch(e){ console.warn("mermaid", e); }
  if(turn!==state.drawing) return; // drawing again already, in another theme
  nodes.forEach(n=>{
    if(n.querySelector("svg") && !n.querySelector(".error-icon")){
      n.querySelectorAll("img").forEach(img=>watchImage(img, fileName(img.getAttribute("src"))));
      return;
    }
    const pre = document.createElement("pre");
    pre.appendChild(document.createElement("code")).textContent = n.source;
    n.replaceChildren(notice("error", "Diagram has a syntax error"), pre);
  });
}
const slug = t => t.toLowerCase().trim()
  .replace(/[^\p{L}\p{N}\s_-]/gu,"").replace(/\s+/g,"-").replace(/-+/g,"-").replace(/^-+|-+$/g,"") || "section";
function normalizePath(p){
  const out=[]; for(const seg of p.split("/")){
    if(seg===".."){ out.pop(); } else if(seg!=="." && seg!=="") out.push(seg);
  } return out.join("/");
}
function decodePath(p){
  try{ return decodeURIComponent(p); }catch(e){ return p; }
}
// Resolve against the document, not the reader shell at /. Decode only after
// URL parsing, so encoded spaces, # and ? remain part of the filename. Absolute
// disk paths are mapped only when they lie inside the configured document root.
function localURL(href, relpath){
  let url;
  try{ url = new URL(href, location.origin+"/"+relpath.split("/").map(encodeURIComponent).join("/")); }
  catch(e){ return null; }
  let p = decodePath(url.pathname);
  const root = state.rootPath;
  const inRoot = root && (p===root || p.startsWith(root+"/"));
  if(url.protocol==="file:"){
    if((url.hostname && url.hostname!=="localhost") || !inRoot) return null;
  } else if(url.origin!==location.origin){
    return null;
  }
  if(inRoot) p = p.slice(root.length);
  return {path:normalizePath(p), hash:url.hash};
}
// URL for a local asset (image, etc.) served by the backend, relative to a doc
const fileURL = p => "/file?path=" + encodeURIComponent(normalizePath(p));
window.addEventListener("hashchange", ()=>{
  if(STATIC){
    const [anchor, hit] = readFragment();
    if(hit!=null) runFind($("#find-in").value);
    jumpTo(anchor, hit);
    return;
  }
  const rel = normalizePath(decodePath(location.hash.slice(1)));
  const doc = docInTree(rel, state.tree) || rel;
  if(doc && doc!==state.path) openFile(doc);
});

/* scroll viewport so an element reaches the top — works through #page's transform */
function scrollToEl(el){
  if(!el) return;
  const r = el.getBoundingClientRect(), vr = viewport.getBoundingClientRect();
  const top = viewport.scrollTop + (r.top - vr.top) - 16;
  viewport.scrollTo({ top: Math.max(0, top), behavior: "smooth" });
}

/* ---------- responsive page width (fills the column, capped) ---------- */
const PAGE_MAX = 1040;
function layoutPage(){
  const avail = viewport.clientWidth;
  page.style.width = Math.max(280, Math.min(PAGE_MAX, avail>660 ? avail-40 : avail)) + "px";
}

/* ---------- per-doc scroll position (localStorage) ---------- */
const scrollRange = () => Math.max(1, viewport.scrollHeight - viewport.clientHeight);
const curRatio = () => viewport.scrollTop / scrollRange();
function applyRatio(r){ viewport.scrollTop = Math.max(0, (+r || 0) * scrollRange()); }
const scrollKey = p => "mdr-scroll:" + (STATIC ? location.pathname : p); // other sites can share the storage
function savedRatio(p){ const v = parseFloat(store.getItem(scrollKey(p))); return isFinite(v) ? v : 0; }
let saveTimer = null;
function saveScroll(){
  if(!state.path) return;
  clearTimeout(saveTimer);
  saveTimer = setTimeout(()=>{ if(state.path) store.setItem(scrollKey(state.path), curRatio()); }, 300);
}
function saveScrollNow(){ if(state.path) store.setItem(scrollKey(state.path), curRatio()); }

/* ---------- floating go-to-top ---------- */
function updateFab(){ $("#fab-up").classList.toggle("show", viewport.scrollTop > 240); }

/* ---------- resizable rails ---------- */
function makeResizable(railId, key, side){
  const rail=document.getElementById(railId);
  const h=rail.querySelector(".rail-resize"); if(!h) return;
  let st=null;
  h.addEventListener("mousedown",e=>{ st={x:e.clientX, w:rail.getBoundingClientRect().width};
    rail.style.transition="none"; h.classList.add("drag"); document.body.style.cursor="col-resize"; e.preventDefault(); });
  window.addEventListener("mousemove",e=>{ if(!st) return;
    const dx=e.clientX-st.x;
    let w = side==="left" ? st.w+dx : st.w-dx;
    rail.style.width = Math.max(170, Math.min(520, w)) + "px"; });
  window.addEventListener("mouseup",()=>{ if(!st) return; st=null; rail.style.transition="";
    h.classList.remove("drag"); document.body.style.cursor="";
    store.setItem(key, parseInt(rail.style.width)||"");
    layoutPage(); applyTransform(); updateProgress(); });
}

/* ---------- in-page find (case-insensitive) ---------- */
// q as a pattern: literal, except that a space matches a line break too
const pattern = q => new RegExp(q.trim().replace(/[.*+?^${}()|[\]\\]/g,"\\$&").replace(/\s+/g,"\\s+"),"gi");
let findMarks=[], findIdx=-1;
function clearFind(){
  findMarks.forEach(m=>{ const t=document.createTextNode(m.textContent); m.replaceWith(t); });
  if(findMarks.length) page.normalize();
  findMarks=[]; findIdx=-1; const c=$("#find-count"); if(c) c.textContent="0/0";
}
function runFind(q){
  clearFind(); q=(q||"").trim(); if(!q) return;
  const rx=pattern(q);
  const walker=document.createTreeWalker(page, NodeFilter.SHOW_TEXT, {
    acceptNode(n){
      if(!n.nodeValue || !n.nodeValue.trim()) return NodeFilter.FILTER_REJECT;
      const p=n.parentNode; if(!p || p.nodeType!==1) return NodeFilter.FILTER_REJECT;
      if(p.tagName==="MARK") return NodeFilter.FILTER_REJECT;
      if(p.closest(".mermaid,.katex,.notice,script,style")) return NodeFilter.FILTER_REJECT;
      return NodeFilter.FILTER_ACCEPT;
    }});
  const nodes=[]; let n; while(n=walker.nextNode()) nodes.push(n);
  nodes.forEach(node=>{
    const text=node.nodeValue; rx.lastIndex=0; if(!rx.test(text)) return;
    rx.lastIndex=0; const frag=document.createDocumentFragment(); let last=0, m;
    while((m=rx.exec(text))){
      if(m.index>last) frag.appendChild(document.createTextNode(text.slice(last,m.index)));
      const mk=document.createElement("mark"); mk.className="find"; mk.textContent=m[0];
      frag.appendChild(mk); findMarks.push(mk); last=m.index+m[0].length;
      if(m[0].length===0) rx.lastIndex++;
    }
    if(last<text.length) frag.appendChild(document.createTextNode(text.slice(last)));
    node.parentNode.replaceChild(frag, node);
  });
  if(findMarks.length){ findIdx=0; focusFind(); }
  else $("#find-count").textContent="0/0";
}
function focusFind(){
  findMarks.forEach(m=>m.classList.remove("cur"));
  const m=findMarks[findIdx]; if(!m) return;
  m.classList.add("cur"); scrollToEl(m);
  $("#find-count").textContent=(findIdx+1)+"/"+findMarks.length;
}
function findNext(d){ if(!findMarks.length) return; findIdx=(findIdx+d+findMarks.length)%findMarks.length; focusFind(); }
function openFind(){ $("#findbar").classList.add("show"); const i=$("#find-in"); i.focus(); i.select(); if(i.value) runFind(i.value); }
function closeFind(){ $("#findbar").classList.remove("show"); clearFind(); }

/* ---------- outline + scrollspy ---------- */
function buildOutline(){
  toc.innerHTML = "";
  const hs = headings("h1,h2,h3");
  if(!hs.length){ toc.innerHTML='<div style="padding:10px;color:var(--faint);font-size:12px">No headings</div>'; }
  hs.forEach(h=>{
    const a=document.createElement("a");
    a.textContent=headingText(h); a.href="#"+h.id;
    a.setAttribute("dir","auto"); // RTL headings get an RTL outline entry
    a.className = h.tagName==="H2"?"lvl2":h.tagName==="H3"?"lvl3":"";
    a.onclick=e=>{ e.preventDefault(); if(narrow.matches) closeRails(); scrollToEl(h);
      if(STATIC) try{ history.replaceState(null, "", a.href); }catch(e){} };
    toc.appendChild(a);
  });
  if(state.obs) state.obs.disconnect();
  state.obs = new IntersectionObserver(es=>{
    es.forEach(en=>{ if(en.isIntersecting) setActiveToc(en.target.id); });
  },{root:viewport, rootMargin:"0px 0px -75% 0px", threshold:0});
  hs.forEach(h=>state.obs.observe(h));
}
function setActiveToc(id){
  toc.querySelectorAll("a").forEach(a=>
    a.classList.toggle("active", a.getAttribute("href")==="#"+id));
}

/* ---------- shown instead of a doc ---------- */
function showMessage(icon, title, text, hint, button, action){
  $("#empty")?.remove();
  page.style.display="none"; page.innerHTML=""; canvas.style.height="0"; toc.innerHTML="";
  const d=document.createElement("div"); d.id="empty"; d.setAttribute("role","status");
  const add=(tag, cls, str)=>{ const e=document.createElement(tag); e.className=cls; e.textContent=str; e.dir="auto"; d.appendChild(e); return e; };
  add("div","badge","").innerHTML=MS(icon);
  add("h2","",title); add("p","",text); add("p","hint",hint);
  if(button) add("button","",button).onclick=action;
  viewport.appendChild(d);
  updateProgress(); updateFab();
}
function showEmpty(){
  $("#crumb").textContent="";
  showMessage(PATH.folderOpen, "No Markdown here yet", "Add a .md file to this folder and it opens here on its own.",
    "To serve another folder, run: mdserve path/to/docs");
}
function showFailed(relpath, status){
  highlightActive(); crumb(relpath);
  const home = firstFile(state.tree);
  if(!status) showMessage(PATH.offline, "mdserve isn't running", "The page can't reach mdserve, so it can't load "+relpath+".",
    "Start mdserve again in your terminal. This page reconnects on its own.", "Try again", ()=>openFile(relpath));
  else showMessage(PATH.missing, "Could not load "+relpath.split("/").pop(), "There is no readable doc at "+relpath+". It may have been moved, renamed, or deleted.",
    "Pick a doc from the list, or press / to search.", home && "Open "+home.replace(/\.md$/i,""), ()=>openFile(home));
}

/* ---------- zoom — transform:scale on #page, #canvas sized to match ---------- */
// At 100% the page carries no transform at all, so it scrolls on the browser's
// fast path instead of living on a permanently-rasterized compositor layer
// (a permanent will-change:transform made long docs janky). The GPU hint is
// added only while actively zooming, then dropped once idle.
let whTimer = null;
function hintTransform(){
  page.style.willChange = "transform";
  clearTimeout(whTimer);
  whTimer = setTimeout(()=>{ page.style.willChange = "auto"; }, 400);
}
function applyTransform(){
  page.style.transform = state.zoom === 1 ? "none" : "scale("+state.zoom+")";
  canvas.style.width  = (page.offsetWidth  * state.zoom) + "px";
  canvas.style.height = (page.offsetHeight * state.zoom) + "px";
  if(state.zoom !== 1) hintTransform();
}
function applyZoom(z){
  state.zoom = Math.min(3, Math.max(.4, z));
  applyTransform();
  $("#zoomlbl").textContent = Math.round(state.zoom*100)+"%";
}
function zoomTo(z, cx, cy){
  z = Math.min(3, Math.max(.4, z));
  const vr = viewport.getBoundingClientRect();
  const ax = (cx==null ? vr.left + viewport.clientWidth/2  : cx);
  const ay = (cy==null ? vr.top  + viewport.clientHeight/2 : cy);
  const pr = page.getBoundingClientRect();
  const withinX = (ax - pr.left) / state.zoom;
  const withinY = (ay - pr.top ) / state.zoom;
  state.zoom = z;
  applyTransform();
  $("#zoomlbl").textContent = Math.round(z*100)+"%";
  const pr2 = page.getBoundingClientRect();
  const prevSB = viewport.style.scrollBehavior;
  viewport.style.scrollBehavior = "auto";
  viewport.scrollLeft += (pr2.left + withinX*z) - ax;
  viewport.scrollTop  += (pr2.top  + withinY*z) - ay;
  viewport.style.scrollBehavior = prevSB;
  store.setItem("mdr-zoom", z);
  updateProgress();
}

/* ---------- reading progress ---------- */
function updateProgress(){
  const max = viewport.scrollHeight - viewport.clientHeight;
  $("#progress").style.width = (max>0 ? (viewport.scrollTop/max)*100 : 0) + "%";
}
viewport.addEventListener("scroll", ()=>{ updateProgress(); updateFab(); saveScroll(); }, {passive:true});
let resizeTimer=null;
window.addEventListener("resize", ()=>{ clearTimeout(resizeTimer);
  resizeTimer=setTimeout(()=>{ layoutPage(); applyTransform(); updateProgress(); }, 120); });

/* ---------- collapsible rails (persisted) ---------- */
// the sidebar button shows left-panel-close while open, left-panel-open while collapsed
function updSide(){
  const b=$("#b-side"); if(!b) return;
  const collapsed=$("#sidebar").classList.contains("collapsed");
  b.innerHTML=MS(collapsed?PATH.panelOpen:PATH.panelClose);
  b.title=(collapsed?"Show":"Hide")+" file list (Cmd/Ctrl B)";
}
function closeRails(){
  $("#sidebar").classList.add("collapsed"); $("#outline").classList.add("collapsed"); updSide();
}
narrow.addEventListener("change", ()=>{ setRail("sidebar","mdr-side"); setRail("outline","mdr-out"); updSide(); });
viewport.addEventListener("click", ()=>{ if(narrow.matches) closeRails(); });
function toggleRail(id, key){
  const el = document.getElementById(id), open = el.classList.contains("collapsed");
  if(narrow.matches) closeRails(); // one at a time
  el.classList.toggle("collapsed", !open);
  if(!narrow.matches) store.setItem(key, open ? "0" : "1");
  if(id==="sidebar") updSide();
  setTimeout(()=>{ layoutPage(); applyTransform(); updateProgress(); }, 220);
}

/* ---------- sidebar search: file names at once, then the text of every doc ---------- */
function filterTree(q){
  q = q.trim();
  const tree = $("#tree"), low = q.toLowerCase();
  tree.querySelector(".empty-filter")?.remove();
  const nodes = tree.querySelectorAll(".node");
  if(!q){ nodes.forEach(n=>n.classList.remove("hide")); searchDocs("", 0); return; }
  nodes.forEach(n=>n.classList.add("hide"));
  let names = 0;
  tree.querySelectorAll('.row[data-path]').forEach(row=>{
    if(row.querySelector(".name").textContent.toLowerCase().includes(low)){
      names++;
      let n = row.parentElement;
      while(n && n !== tree){
        if(n.classList && n.classList.contains("node")){
          n.classList.remove("hide"); n.classList.remove("closed");
        }
        n = n.parentElement;
      }
    }
  });
  searchDocs(q, names);
}
let searchTimer = null, searchSeq = 0;
function searchDocs(q, names){
  const seq = ++searchSeq;
  clearTimeout(searchTimer);
  if(q.length < 2){ showResults(q, names, []); return; }
  searchTimer = setTimeout(async ()=>{
    let docs = [];
    try{ docs = await searchText(q); }catch(e){}
    if(seq === searchSeq) showResults(q, names, docs);
  }, 150);
}
async function searchText(q){
  if(!STATIC) return (await fetch("/api/search?q="+encodeURIComponent(q))).json();
  if(!window.MDTEXT) await new Promise((done, fail)=>{ // loaded on the first search only
    const e = document.createElement("script");
    e.nonce = NONCE; e.src = ROOT+"vendor/search.js"; e.onload = done; e.onerror = fail; document.head.append(e);
  });
  // the same answer as /api/search
  const rx = pattern(q), docs = [];
  for(const [relpath, text] of Object.entries(window.MDTEXT)){
    const found = [...text.matchAll(rx)];
    if(found.length) docs.push({relpath, total:found.length, hits:found.slice(0,3).map((m,n)=>{
      const end = m.index+m[0].length;
      return {n, match:m[0].replace(/\s+/g," "), before:text.slice(0,m.index).split("\n").pop().slice(-60),
        after:text.slice(end).split("\n",1)[0].slice(0,60)};
    })});
    if(docs.length===50) break;
  }
  return docs;
}
function showResults(q, names, docs){
  const tree = $("#tree");
  $("#results")?.remove(); tree.querySelector(".empty-filter")?.remove();
  const add = (parent, tag, cls, text) => {
    const e = document.createElement(tag); e.className = cls; e.textContent = text||"";
    e.dir = "auto"; parent.appendChild(e); return e;
  };
  if(q && !names && !docs.length){
    const none = add(tree, "div", "empty-filter", "No docs match “"+q+"”");
    none.insertAdjacentHTML("afterbegin", MS(PATH.noMatch));
    add(none, "small", "", "Check the spelling, or try fewer words.");
  }
  if(!docs.length) return;
  const box = document.createElement("div"); box.id = "results"; tree.appendChild(box);
  add(box, "div", "rail-title", "In the text");
  docs.forEach(d=>{
    const open = n => { $("#find-in").value = q; $("#findbar").classList.add("show"); openFile(d.relpath, false, null, n); };
    const row = add(box, "button", "doc"), dirs = d.relpath.split("/"), file = dirs.pop();
    row.title = d.relpath;
    row.innerHTML = '<span class="ico">'+ICONS.file+'</span>';
    const name = add(row, "span", "name", file.replace(/\.md$/i,"")+" ");
    if(dirs.length) add(name, "span", "in", dirs.join(" / "));
    add(row, "span", "count", d.total);
    row.querySelectorAll("[dir]").forEach(e=>e.removeAttribute("dir")); // the row's direction, from the name, rules them all
    row.onclick = ()=>open(0);
    d.hits.forEach(h=>{
      const b = add(box, "button", "hit", h.before);
      add(b, "mark", "", h.match); b.append(h.after);
      b.onclick = ()=>open(h.n);
    });
  });
}

/* ---------- toolbar wiring ---------- */
$("#b-zin").onclick   = ()=>zoomTo(state.zoom*1.15);
$("#b-zout").onclick  = ()=>zoomTo(state.zoom/1.15);
$("#b-zreset").onclick= ()=>zoomTo(1);
$("#b-side").onclick  = ()=>toggleRail("sidebar","mdr-side");
$("#b-out").onclick   = ()=>toggleRail("outline","mdr-out");
$("#b-print").onclick = ()=>window.print();
// paper is white, whatever the theme
window.addEventListener("beforeprint", ()=>paintTheme("light"));
window.addEventListener("afterprint", ()=>paintTheme(state.theme));
$("#b-select").onclick= ()=>setTool("select");
$("#b-hand").onclick  = ()=>setTool("hand");
$("#b-find").onclick  = ()=>($("#findbar").classList.contains("show") ? closeFind() : openFind());
$("#fab-up").onclick  = ()=>viewport.scrollTo({top:0, behavior:"smooth"});
$("#find-next").onclick=()=>findNext(1);
$("#find-prev").onclick=()=>findNext(-1);
$("#find-close").onclick=closeFind;
$("#find-in").addEventListener("input", e=>runFind(e.target.value));
$("#find-in").addEventListener("keydown", e=>{
  if(e.key==="Enter"){ e.preventDefault(); findNext(e.shiftKey?-1:1); }
  else if(e.key==="Escape"){ e.preventDefault(); closeFind(); }
});
$("#b-theme").onclick = ()=>{
  const i=THEMES.indexOf(state.theme); setTheme(THEMES[(i+1)%THEMES.length]);
};
// reading font — toggle the #page body type between serif (default) and sans
const FONTS = ["serif","sans"];
function setFont(f){
  document.body.dataset.font = f; store.setItem("mdr-font", f);
  const b=$("#b-font"); if(b){ b.classList.toggle("on", f==="serif"); b.title="Reading font: "+f+" — click for "+(f==="serif"?"sans":"serif"); }
}
$("#b-font").onclick = ()=>{ const i=FONTS.indexOf(document.body.dataset.font||"serif"); setFont(FONTS[(i+1)%FONTS.length]); };
// fullscreen toggle (icon swaps enter/exit)
function updFull(){
  const on=!!document.fullscreenElement, b=$("#b-full");
  if(b){ b.innerHTML=MS(on?PATH.fullExit:PATH.full); b.classList.toggle("on",on); b.title=on?"Exit full screen":"Full screen"; }
}
$("#b-full").onclick = ()=>{ if(document.fullscreenElement) document.exitFullscreen(); else if(document.documentElement.requestFullscreen) document.documentElement.requestFullscreen(); };
document.addEventListener("fullscreenchange", updFull);
const filterEl = $("#filter");
filterEl.addEventListener("input", e=>{
  $(".filter").classList.toggle("has", !!e.target.value);
  filterTree(e.target.value);
});
filterEl.addEventListener("keydown", e=>{ if(e.key==="Escape"){ filterEl.value=""; $(".filter").classList.remove("has"); filterTree(""); filterEl.blur(); }});
$("#b-clr").onclick = ()=>{ filterEl.value=""; $(".filter").classList.remove("has"); filterTree(""); filterEl.focus(); };
function setTool(t){
  state.tool=t;
  viewport.classList.toggle("hand", t==="hand");
  $("#b-hand").classList.toggle("on", t==="hand");
  $("#b-select").classList.toggle("on", t==="select");
}
// favicon recolors with the theme (brown on warm, blue otherwise) to match the
// menubar logo, which is themed via --logo.
const FAVCOL = {dark:"#2f81f7", light:"#0969da", warm:"#b5651d"};
function favSvg(c){
  return "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Crect width='32' height='32' rx='7' fill='"+encodeURIComponent(c)+"'/%3E%3Cpath d='M9 11h14M9 16h14M9 21h9' fill='none' stroke='white' stroke-width='2.4' stroke-linecap='round'/%3E%3C/svg%3E";
}
function setFavicon(t){ const l=document.querySelector('link[rel="icon"]'); if(l) l.href=favSvg(FAVCOL[t]||FAVCOL.dark); }
function setTheme(t){
  const changed = t!==state.theme;
  state.theme=t; paintTheme(t);
  if(changed){ store.setItem("mdr-theme", t); drawDiagrams(); }
  setFavicon(t);
  const b=$("#b-theme");
  if(b){ b.innerHTML=MS(THEME_ICONS[t]); b.title="Theme: "+t+" (click to change)"; }
}

/* ---------- hand / pan drag ---------- */
let drag=null;
viewport.addEventListener("mousedown",e=>{
  if(state.tool!=="hand" && e.button!==1) return;
  drag={x:e.clientX,y:e.clientY,l:viewport.scrollLeft,t:viewport.scrollTop};
  viewport.style.scrollBehavior="auto";
  viewport.classList.add("grabbing"); e.preventDefault();
});
window.addEventListener("mousemove",e=>{
  if(!drag) return;
  e.preventDefault();
  viewport.scrollLeft = drag.l-(e.clientX-drag.x);
  viewport.scrollTop  = drag.t-(e.clientY-drag.y);
});
window.addEventListener("mouseup",()=>{
  if(!drag) return;
  drag=null; viewport.style.scrollBehavior=""; viewport.classList.remove("grabbing");
});

/* ctrl/cmd + wheel zoom — anchored at the cursor */
viewport.addEventListener("wheel",e=>{
  if(e.ctrlKey||e.metaKey){ e.preventDefault();
    zoomTo(state.zoom * Math.exp(-e.deltaY*0.0015), e.clientX, e.clientY); }
},{passive:false});

/* keyboard */
window.addEventListener("keydown",e=>{
  const mod=e.ctrlKey||e.metaKey;
  if(mod && (e.key==="="||e.key==="+")){ e.preventDefault(); zoomTo(state.zoom*1.15); }
  else if(mod && e.key==="-"){ e.preventDefault(); zoomTo(state.zoom/1.15); }
  else if(mod && e.key==="0"){ e.preventDefault(); zoomTo(1); }
  else if(mod && e.key.toLowerCase()==="b"){ e.preventDefault(); toggleRail("sidebar","mdr-side"); }
  else if(mod && e.key==="\\"){ e.preventDefault(); toggleRail("outline","mdr-out"); }
  else if(mod && e.key.toLowerCase()==="f"){ e.preventDefault(); openFind(); }
  else if(e.key==="Escape" && $("#findbar").classList.contains("show")){ closeFind(); }
  else if(e.key==="/" && !inField()){ e.preventDefault();
    if($("#sidebar").classList.contains("collapsed")) toggleRail("sidebar","mdr-side");
    setTimeout(()=>$("#filter").focus(), 30); } // once the rail is visible
  else if(e.key==="h" && !mod && !inField()){ setTool(state.tool==="hand"?"select":"hand"); }
});
const inField = ()=>/^(input|textarea|select)$/i.test(document.activeElement.tagName);

/* ---------- auto-reload polling ---------- */
async function poll(){
  try{
    const m = await (await fetch("/api/poll")).json();
    const oldKeys = Object.keys(state.mtimes).sort().join("|");
    const newKeys = Object.keys(m).sort().join("|");
    if(oldKeys !== newKeys) await loadTree();
    if(state.path && m[state.path] && (state.failed || m[state.path] !== state.mtimes[state.path])){
      await openFile(state.path, true);
    }
    state.mtimes = m;
  }catch(e){}
}

enableZoom(page);

/* ---------- boot ---------- */
(function init(){
  setTheme(state.theme);
  setFont(document.body.dataset.font);
  updFull();
  updSide();
  makeResizable("sidebar","mdr-sideW","left");
  makeResizable("outline","mdr-outW","right");
  layoutPage();
  const z0 = parseFloat(store.getItem("mdr-zoom"));
  if(z0 && z0>0) applyZoom(z0);
  if(STATIC){
    $("#brand").href = ROOT+"index.html";
    state.path = window.MDSERVE.doc;
    loadTree();
    const [anchor, hit] = readFragment();
    showDoc(state.path, null, anchor, hit);
    return;
  }
  bootTarget = (location.hash ? decodePath(location.hash.slice(1)) : "")
             || (location.pathname!=="/" && location.pathname!=="/index.html" ? decodePath(location.pathname) : "")
             || store.getItem("mdr-last")
             || (window.MDSERVE && window.MDSERVE.defaultDoc) || "";
  loadTree().then(()=>{
    fetch("/api/poll").then(r=>r.json()).then(m=>state.mtimes=m).catch(()=>{});
  });
  if(!(window.MDSERVE && window.MDSERVE.reload===false)) setInterval(poll, 2000);
})();
`
