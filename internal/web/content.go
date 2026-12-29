package web

// The parts of PageHTML that concern a doc's content: themes, styles, and the
// buttons and zoom added to it.

// themeCSS defines the three color themes.
const themeCSS = `[data-theme="warm"]{
  --app-bg:#edece6; --rail-bg:#f5f4ef; --paper:#fbfaf6; --ink:#34352f;
  --muted:#8c8b80; --faint:#b6b4a6; --accent:#8a7f6a; --accent-soft:#cdc8ba;
  --active:#e8e5db; --border:#e5e2d8; --code-bg:#f1efe8; --code-ink:#56534a; --sel:#e9e4d6; --sel-strong:#b5651d; --logo:#b5651d;
  --shadow:0 1px 2px rgba(60,55,40,.05),0 8px 26px rgba(60,55,40,.06);
}
[data-theme="light"]{
  --app-bg:#eceef1; --rail-bg:#f6f7f9; --paper:#ffffff; --ink:#23272e;
  --muted:#6b7480; --faint:#aab1bb; --accent:#5b6570; --accent-soft:#cdd3da;
  --active:#e7eaef; --border:#e6e9ee; --code-bg:#f4f6f8; --code-ink:#2f363d; --sel:#d7dde6; --sel-strong:#0969da; --logo:#0969da;
  --shadow:0 1px 2px rgba(40,50,70,.05),0 8px 26px rgba(40,50,70,.07);
}
[data-theme="dark"]{
  --app-bg:#010409; --rail-bg:#0d1117; --paper:#0d1117; --ink:#e6edf3;
  --muted:#8b949e; --faint:#6e7681; --accent:#2f81f7; --accent-soft:#2b466b;
  --active:#21262d; --border:#30363d; --code-bg:#161b22; --code-ink:#c9d1d9; --sel:#26354d; --sel-strong:#2f81f7; --logo:#2f81f7;
  --shadow:0 1px 2px rgba(0,0,0,.3),0 10px 30px rgba(0,0,0,.5);
}`

// alertCSS styles GitHub alerts (> [!NOTE] …). Icons are Material Symbols, masked so they take the alert color.
const alertCSS = `#page .markdown-alert{margin:1.2em 0;padding:.5em 1.1em;border-inline-start:4px solid var(--alert)}
#page .markdown-alert>:last-child{margin-bottom:0}
#page .markdown-alert-title+*{margin-top:0}
#page .markdown-alert-title{display:flex;align-items:center;gap:.45em;margin:0 0 .35em;color:var(--alert);
  font-weight:600;font-family:-apple-system,"Segoe UI",sans-serif}
#page .markdown-alert-title::before{content:"";flex:none;width:1.2em;height:1.2em;background:currentColor;
  -webkit-mask:var(--alert-icon) center/contain no-repeat;mask:var(--alert-icon) center/contain no-repeat}
.markdown-alert-note{--alert:#0969da;--alert-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M453-280h60v-240h-60v240Zm26.98-314q14.02 0 23.52-9.2T513-626q0-14.45-9.48-24.22-9.48-9.78-23.5-9.78t-23.52 9.78Q447-640.45 447-626q0 13.6 9.48 22.8 9.48 9.2 23.5 9.2Zm.29 514q-82.74 0-155.5-31.5Q252-143 197.5-197.5t-86-127.34Q80-397.68 80-480.5t31.5-155.66Q143-709 197.5-763t127.34-85.5Q397.68-880 480.5-880t155.66 31.5Q709-817 763-763t85.5 127Q880-563 880-480.27q0 82.74-31.5 155.5Q817-252 763-197.68q-54 54.31-127 86Q563-80 480.27-80Z'/%3E%3C/svg%3E")}
[data-theme="dark"] .markdown-alert-note{--alert:#2f81f7}
.markdown-alert-tip{--alert:#1a7f37;--alert-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M480-80q-34 0-57.5-23.5T399-161h162q0 34-23.5 57.5T480-80ZM318-223v-60h324v60H318Zm5-121q-66-43-104.5-107.5T180-597q0-122 89-211t211-89q122 0 211 89t89 211q0 81-38 145.5T637-344H323Z'/%3E%3C/svg%3E")}
[data-theme="dark"] .markdown-alert-tip{--alert:#3fb950}
.markdown-alert-important{--alert:#8250df;--alert-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M80-80v-740q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H240L80-80Zm399.98-287q14.02 0 23.52-9.48t9.5-23.5q0-14.02-9.48-23.52t-23.5-9.5q-14.02 0-23.52 9.48t-9.5 23.5q0 14.02 9.48 23.52t23.5 9.5ZM450-509h60v-251h-60v251Z'/%3E%3C/svg%3E")}
[data-theme="dark"] .markdown-alert-important{--alert:#a371f7}
.markdown-alert-warning{--alert:#9a6700;--alert-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='m40-120 440-760 440 760H40Zm444.18-117q12.82 0 21.32-8.68 8.5-8.67 8.5-21.5 0-12.82-8.68-21.32-8.67-8.5-21.5-8.5-12.82 0-21.32 8.68-8.5 8.67-8.5 21.5 0 12.82 8.68 21.32 8.67 8.5 21.5 8.5ZM454-348h60v-224h-60v224Z'/%3E%3C/svg%3E")}
[data-theme="dark"] .markdown-alert-warning{--alert:#d29922}
.markdown-alert-caution{--alert:#cf222e;--alert-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M480-281q14 0 24.5-10.5T515-316q0-14-10.5-24.5T480-351q-14 0-24.5 10.5T445-316q0 14 10.5 24.5T480-281Zm-30-144h60v-263h-60v263ZM330-120 120-330v-300l210-210h300l210 210v300L630-120H330Z'/%3E%3C/svg%3E")}
[data-theme="dark"] .markdown-alert-caution{--alert:#f85149}`

// contentCSS styles rendered content beyond plain Markdown elements.
const contentCSS = alertCSS + `
#page sup{line-height:0}
#page .footnotes{margin-top:2.6em;padding-top:.9em;border-top:1px solid var(--border);font-size:.92em;color:var(--muted)}
#page .sr-only{position:absolute;width:1px;height:1px;margin:-1px;padding:0;border:0;overflow:hidden;clip-path:inset(50%);white-space:nowrap}
#page [data-footnote-ref],#page [data-footnote-backref]{border:none;text-decoration:none}
.code-wrap{position:relative}
#page pre{tab-size:4}
.copy{position:absolute;top:8px;right:8px;width:30px;height:30px;padding:6px;border:1px solid var(--border);border-radius:8px;
  background:var(--code-bg);color:var(--muted);cursor:pointer;opacity:0;transition:opacity .12s}
.code-wrap:hover .copy,.copy:focus-visible,.copy.done{opacity:1}
.copy:hover{color:var(--ink)}
.copy::before{content:"";display:block;width:100%;height:100%;background:currentColor;
  -webkit-mask:var(--copy-icon) center/contain no-repeat;mask:var(--copy-icon) center/contain no-repeat;
  --copy-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M300-200q-24 0-42-18t-18-42v-560q0-24 18-42t42-18h440q24 0 42 18t18 42v560q0 24-18 42t-42 18H300ZM180-80q-24 0-42-18t-18-42v-590q0-13 8.5-21.5T150-760q13 0 21.5 8.5T180-730v590h470q13 0 21.5 8.5T680-110q0 13-8.5 21.5T650-80H180Z'/%3E%3C/svg%3E")}
.copy.done{color:#2da44e}
.copy.done::before{--copy-icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='m378-332 363-363q9.27-9 21.64-9 12.36 0 21.36 9.05 9 9.06 9 21.5 0 12.45-9 21.45L399-267q-9 9-21 9t-21-9L175-449q-9-9.07-8.5-21.53.5-12.47 9.55-21.47 9.06-9 21.5-9 12.45 0 21.45 9l159 160Z'/%3E%3C/svg%3E")}
@media (hover:none){.copy{opacity:1}}
#page img,#page .mermaid svg{cursor:zoom-in}
#page a img,#page .mermaid svg a{cursor:pointer}
dialog.zoom{width:100vw;height:100vh;max-width:none;max-height:none;margin:0;padding:0;border:none;
  background:var(--paper);color:var(--ink);overflow:hidden;cursor:grab;touch-action:none}
dialog.zoom[open]{display:grid;place-items:center}
dialog.zoom:active{cursor:grabbing}
dialog.zoom>img,dialog.zoom>svg{max-width:94vw!important;max-height:92vh;user-select:none;-webkit-user-drag:none}
dialog.zoom>button{position:fixed;top:16px;right:16px;z-index:1;width:42px;height:42px;padding:9px;border:1px solid var(--border);
  border-radius:50%;background:var(--rail-bg);color:var(--ink);box-shadow:var(--shadow);cursor:pointer}
dialog.zoom>button:hover{background:var(--active)}
dialog.zoom>button svg{width:100%;height:100%;display:block}
/* stands in for what a doc has but can't be shown */
.notice{display:inline-flex;align-items:center;gap:.55em;max-width:100%;margin:2px 0;white-space:nowrap;padding:.35em .8em;border:1px dashed var(--accent-soft);
  border-radius:8px;background:var(--code-bg);color:var(--muted);vertical-align:middle;text-align:left;
  font:500 13px/1.5 "Vazirmatn",-apple-system,"Segoe UI",Roboto,sans-serif}
.notice::before{content:"";flex:none;width:18px;height:18px;background:currentColor;
  -webkit-mask:var(--icon) center/contain no-repeat;mask:var(--icon) center/contain no-repeat}
#page .notice code{background:none;padding:0;font-size:12px;font-family:"Vazirmatn","SF Mono",ui-monospace,Menlo,Consolas,monospace;color:var(--ink);white-space:pre-wrap;overflow-wrap:anywhere;min-width:0}
.notice button{flex:none;border:1px solid var(--border);border-radius:6px;background:var(--paper);color:var(--ink);font:inherit;padding:2px 10px;cursor:pointer}
.notice button:hover{background:var(--active)}
#page>.notice,#page>div>.notice{display:flex;width:fit-content;margin:1em 0}
#page iframe{max-width:100%;border:1px solid var(--border);border-radius:8px}
#page .mermaid .notice+pre{text-align:left;margin-top:.7em}
.mermaid svg .notice{font-size:0;gap:0;padding:0;border:none;background:none}
#page .mermaid svg .notice code{display:none}
.notice-image{--icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M180-120q-24 0-42-18t-18-42v-600q0-24 18-42t42-18h600q24 0 42 18t18 42v600q0 24-18 42t-42 18H180Zm43-314 151-151q9-9 21-9t21 9l149 149 150-150q9-9 21-9t21 9l23 23v-217H180v303l43 43Zm-43 254h600v-298l-44-44-150 150q-9 9-21 9t-21-9L395-521 244-370q-9 9-21 9t-21-9l-22-22v212Zm0 0v-298 60-362 600Z'/%3E%3C/svg%3E")}
.notice-block{--icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M324-111.5Q251-143 197-197t-85.5-127Q80-397 80-480t31.5-156Q143-709 197-763t127-85.5Q397-880 480-880t156 31.5Q709-817 763-763t85.5 127Q880-563 880-480t-31.5 156Q817-251 763-197t-127 85.5Q563-80 480-80t-156-31.5ZM480-140q61.01 0 117.51-20.5Q654-181 699-220L220-699q-38 46-59 102.17T140-480q0 142.37 98.81 241.19Q337.63-140 480-140Zm259-121q37-45 59-101.49 22-56.5 22-117.51 0-142.38-98.81-241.19T480-820q-60.66 0-116.83 21T261-739l478 478ZM480-480Z'/%3E%3C/svg%3E")}
.notice-error{--icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M503.5-289.48q9.5-9.48 9.5-23.5t-9.48-23.52q-9.48-9.5-23.5-9.5t-23.52 9.48q-9.5 9.48-9.5 23.5t9.48 23.52q9.48 9.5 23.5 9.5t23.52-9.48Zm1-152.15q8.5-8.62 8.5-21.37v-193q0-12.75-8.68-21.38-8.67-8.62-21.5-8.62-12.82 0-21.32 8.62-8.5 8.63-8.5 21.38v193q0 12.75 8.68 21.37 8.67 8.63 21.5 8.63 12.82 0 21.32-8.63ZM480.27-80q-82.74 0-155.5-31.5Q252-143 197.5-197.5t-86-127.34Q80-397.68 80-480.5t31.5-155.66Q143-709 197.5-763t127.34-85.5Q397.68-880 480.5-880t155.66 31.5Q709-817 763-763t85.5 127Q880-563 880-480.27q0 82.74-31.5 155.5Q817-252 763-197.68q-54 54.31-127 86Q563-80 480.27-80Zm.23-60Q622-140 721-239.5t99-241Q820-622 721.19-721T480-820q-141 0-240.5 98.81T140-480q0 141 99.5 240.5t241 99.5Zm-.5-340Z'/%3E%3C/svg%3E")}
.notice-page{--icon:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 -960 960 960'%3E%3Cpath d='M140-160q-24 0-42-18t-18-42v-520q0-24 18-42t42-18h680q24 0 42 18t18 42v520q0 24-18 42t-42 18H140Zm0-60h680v-436H140v436Z'/%3E%3C/svg%3E")}
@media print{.copy,.notice button{display:none}}`

// contentJS is the behavior that goes with it, plus the theme list and icons.
const contentJS = `const THEMES = ["warm","light","dark"];
const mermaidTheme = t => t==="dark" ? "dark" : (t==="warm" ? "neutral" : "default");
// Google Material Symbols (Rounded), wrapped as inline svgs that fill currentColor.
const MS = p => '<svg viewBox="0 -960 960 960" fill="currentColor"><path d="'+p+'"/></svg>';
const THEME_ICONS = {
  warm: 'M792-670q9 9 9 21t-9 21l-43 43q-9.07 9-21.53 9-12.47 0-21.34-9.05-9.13-9.06-8.63-21.5Q698-619 707-628l43-42q9-8 21-8.5t21 8.5ZM110-170q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32Q97.25-230 110-230h740q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H110Zm391.5-621.38q8.5 8.63 8.5 21.38v60q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63-8.5-8.62-8.5-21.37v-60q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62ZM169-672q9-9 21-9t21 9l44 44q9 9.07 9 21.53 0 12.47-9 21.86-9 8.61-21.5 8.11T212-586l-43-44q-8-9-8.5-21t8.5-21Zm31 352q0-117 81.5-198.5T480-600q117 0 198.5 81.5T760-320H200Z',
  light: 'M338.5-338.5Q280-397 280-480t58.5-141.5Q397-680 480-680t141.5 58.5Q680-563 680-480t-58.5 141.5Q563-280 480-280t-141.5-58.5ZM70-450q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32Q57.25-510 70-510h100q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H70Zm720 0q-12.75 0-21.37-8.68-8.63-8.67-8.63-21.5 0-12.82 8.63-21.32 8.62-8.5 21.37-8.5h100q12.75 0 21.38 8.68 8.62 8.67 8.62 21.5 0 12.82-8.62 21.32-8.63 8.5-21.38 8.5H790ZM458.5-768.63Q450-777.25 450-790v-100q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v100q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63Zm0 720Q450-57.25 450-70v-100q0-12.75 8.68-21.38 8.67-8.62 21.5-8.62 12.82 0 21.32 8.62 8.5 8.63 8.5 21.38v100q0 12.75-8.68 21.37-8.67 8.63-21.5 8.63-12.82 0-21.32-8.63ZM240-678l-57-56q-9-9-8.63-21.6.37-12.61 8.53-21.5 8.89-8.9 21.5-8.9 12.6 0 21.6 9l56 57q8 9 8 21t-8 20.5q-8 8.5-20.5 8.5t-21.5-8Zm494 495-56-57q-8-9-8-21.38 0-12.37 8.5-20.62 8.5-9 20.5-9t21 9l57 56q9 9 8.63 21.6-.37 12.61-8.53 21.5-8.89 8.9-21.5 8.9-12.6 0-21.6-9Zm-56-495q-9-9-9-21t9-21l56-57q9-9 21.6-8.63 12.61.37 21.5 8.53 8.9 8.89 8.9 21.5 0 12.6-9 21.6l-57 56q-8 8-20.36 8-12.37 0-21.64-8ZM182.9-182.9q-8.9-8.89-8.9-21.5 0-12.6 9-21.6l57-56q8.8-9 20.9-9 12.1 0 20.71 9 9.39 9 9.39 21t-9 21l-56 57q-9 9-21.6 8.63-12.61-.37-21.5-8.53Z',
  dark: 'M480-120q-150 0-255-105T120-480q0-135 79.5-229T408-830q20-5 34-1t22 15q8 10 7.5 25t-8.5 35q-9 23-14 47t-5 49q0 90 63 153t153 63q25 0 48.5-4.5T754-461q22-8 38-7t26 9q10 8 13 23t-2 36q-27 121-121 200.5T480-120Z'
};

const CLOSE_ICON = 'M480-438 270-228q-9 9-21 9t-21-9q-9-9-9-21t9-21l210-210-210-210q-9-9-9-21t9-21q9-9 21-9t21 9l210 210 210-210q9-9 21-9t21 9q9 9 9 21t-9 21L522-480l210 210q9 9 9 21t-9 21q-9 9-21 9t-21-9L480-438Z';

// notice stands in for something that can't be shown: what it is, and which one.
function notice(kind, text, detail){
  const n = document.createElement("span");
  n.className = "notice notice-"+kind; n.dir = "ltr"; n.append(text);
  if(detail){ const c = document.createElement("code"); c.textContent = detail; n.append(c); }
  return n;
}
// watchImage swaps an image that fails to load for a notice.
function watchImage(img, name){
  img.addEventListener("error", ()=>{
    const n = notice("image", "Image not available", img.alt || name);
    n.title = name; img.replaceWith(n);
  }, {once:true});
  if(img.complete && !img.naturalWidth) img.src = img.src; // failed before this ran: ask again
}

// decorate prepares a freshly rendered doc: a copy button on each code block, and
// keyboard focus for whatever enableZoom can open.
function decorate(root){
  root.querySelectorAll("pre").forEach(pre=>{
    const wrap = document.createElement("div"), b = document.createElement("button");
    wrap.className = "code-wrap"; pre.replaceWith(wrap); wrap.append(pre, b);
    b.className = "copy"; b.type = "button"; b.title = "Copy"; b.setAttribute("aria-label","Copy code");
    b.onclick = async ()=>{
      try{ await navigator.clipboard.writeText(pre.textContent.replace(/\n$/,"")); }
      catch(e){ // browsers hide the clipboard API on plain http from another machine
        const sel = getSelection(), r = document.createRange();
        r.selectNodeContents(pre); sel.removeAllRanges(); sel.addRange(r);
        document.execCommand("copy"); sel.removeAllRanges();
      }
      b.classList.add("done"); b.title = "Copied";
      setTimeout(()=>{ b.classList.remove("done"); b.title = "Copy"; }, 1500);
    };
  });
  root.querySelectorAll(".mermaid, img").forEach(el=>{ if(!el.closest("a")) el.tabIndex = 0; });
}

// enableZoom opens an image or diagram full screen on click or Enter.
function enableZoom(root){
  root.addEventListener("click", e=>{
    const el = e.target.closest(".mermaid svg, img");
    if(el && !e.target.closest("a") && getSelection().isCollapsed) openZoom(el);
  });
  root.addEventListener("keydown", e=>{
    if(e.key!=="Enter" || !e.target.matches(".mermaid, img")) return;
    const el = e.target.matches("img") ? e.target : e.target.querySelector("svg");
    if(el){ e.preventDefault(); openZoom(el); }
  });
}
// wheel zooms at the cursor, drag pans; Esc, the button, or a plain click closes
function openZoom(el){
  const d = document.createElement("dialog"), c = el.cloneNode(true), x = document.createElement("button");
  d.className = "zoom"; x.type = "button"; x.innerHTML = MS(CLOSE_ICON);
  x.title = "Close (Esc)"; x.setAttribute("aria-label", "Close"); c.removeAttribute("tabindex");
  if(c.viewBox){ // fill the screen: a diagram is sharp at any size
    const v = el.viewBox.baseVal, k = Math.min(innerWidth*.94/v.width, innerHeight*.92/v.height);
    if(v.width && v.height){ c.setAttribute("width", v.width*k); c.setAttribute("height", v.height*k); c.style.maxWidth = "none"; }
  }
  let s = 1, tx = 0, ty = 0, from = null, moved = false;
  const draw = ()=>{ c.style.transform = "translate("+tx+"px,"+ty+"px) scale("+s+")"; };
  d.addEventListener("wheel", e=>{
    e.preventDefault();
    const n = Math.min(12, Math.max(.5, s*Math.exp(-e.deltaY*.002)));
    const px = e.clientX-innerWidth/2, py = e.clientY-innerHeight/2;
    tx = px-(px-tx)*n/s; ty = py-(py-ty)*n/s; s = n; draw();
  }, {passive:false});
  d.addEventListener("pointerdown", e=>{ if(!x.contains(e.target)){ from = {x:e.clientX-tx, y:e.clientY-ty, cx:e.clientX, cy:e.clientY}; moved = false; } });
  d.addEventListener("pointermove", e=>{
    if(!from) return;
    if(Math.hypot(e.clientX-from.cx, e.clientY-from.cy) > 4) moved = true;
    tx = e.clientX-from.x; ty = e.clientY-from.y; draw();
  });
  d.addEventListener("pointerup", ()=>{ from = null; });
  d.addEventListener("click", e=>{ e.preventDefault(); if(x.contains(e.target) || !moved) d.close(); });
  d.addEventListener("close", ()=>d.remove());
  d.append(c, x); document.body.append(d); d.showModal();
}`
