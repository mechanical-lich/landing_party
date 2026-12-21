(() => {
  const folders = window.FOLDERS;
  const $ = (id) => document.getElementById(id);
  const list = $("folderList"), body = $("body"), msg = $("message"),
        svg = $("connector"), layout = $("layout"), exitEl = $("exit");
  let sel = 0, typeTimer = null;

  folders.forEach((f, i) => {
    const li = document.createElement("li");
    li.textContent = f.name; li.setAttribute("role", "option");
    li.addEventListener("click", () => select(i));
    list.appendChild(li);
  });

  function render(f) {
    body.textContent = "";
    for (const b of f.body) {
      let el;
      if (typeof b === "string") { el = document.createElement("p"); el.textContent = b; }
      else if (b.h) { el = document.createElement("h2"); el.textContent = "== " + b.h.toUpperCase() + " =="; }
      else if (b.list) { el = document.createElement("ul"); b.list.forEach(t => { const li = document.createElement("li"); li.textContent = t; el.appendChild(li); }); }
      else if (b.video) {
        el = document.createElement("video");
        el.className = "media"; el.src = b.video; el.controls = true; el.preload = "metadata"; el.playsInline = true;
        if (b.poster) el.poster = b.poster;
      }
      else if (b.gallery) {
        el = document.createElement("div"); el.className = "gallery";
        b.gallery.forEach(g => {
          const fig = document.createElement("figure"); fig.tabIndex = 0;
          const im = document.createElement("img"); im.src = g.src; im.alt = g.caption; im.loading = "lazy";
          const cap = document.createElement("figcaption"); cap.textContent = g.caption;
          fig.append(im, cap);
          const open = () => openLightbox(g);
          fig.addEventListener("click", open);
          fig.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.stopPropagation(); open(); } });
          el.appendChild(fig);
        });
      }
      else if (b.html) { el = document.createElement("p"); el.innerHTML = b.html; }
      body.appendChild(el);
    }
    body.scrollTop = 0;
  }

  const lb = $("lightbox"), lbImg = lb.querySelector("img"), lbCap = lb.querySelector("figcaption");
  function openLightbox(g) { lbImg.src = g.src; lbImg.alt = g.caption; lbCap.textContent = g.caption.toUpperCase(); lb.hidden = false; }
  function closeLightbox() { lb.hidden = true; lbImg.removeAttribute("src"); }
  lb.addEventListener("click", closeLightbox);

  function typeMessage(text) {
    clearInterval(typeTimer);
    msg.innerHTML = '<span class="ghost"></span><span class="live"></span>';
    const ghost = msg.firstChild, live = msg.lastChild;
    ghost.textContent = text;
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) { live.textContent = text; return; }
    let n = 0;
    typeTimer = setInterval(() => { live.textContent = text.slice(0, ++n); if (n >= text.length) clearInterval(typeTimer); }, 18);
  }

  function select(i) {
    sel = (i + folders.length) % folders.length;
    [...list.children].forEach((li, k) => li.classList.toggle("active", k === sel));
    render(folders[sel]); typeMessage(folders[sel].message);
    drawConnector();
  }

  // elbow line from the active folder's right edge to the message box's left edge
  function drawConnector() {
    const li = list.children[sel];
    if (!li || getComputedStyle(svg).display === "none") return;
    const L = layout.getBoundingClientRect(), a = li.getBoundingClientRect(), m = msg.getBoundingClientRect();
    const x1 = a.right - L.left, y1 = a.top + a.height / 2 - L.top;
    const x2 = m.left - L.left, y2 = m.top + m.height / 2 - L.top;
    const mid = x1 + (x2 - x1) / 2;
    svg.innerHTML = `<polyline points="${x1},${y1} ${mid},${y1} ${mid},${y2} ${x2},${y2}"/>`;
  }

  function scrollBody(dir) { body.scrollBy({ top: dir * body.clientHeight * 0.6, behavior: "smooth" }); }

  addEventListener("keydown", (e) => {
    if (!exitEl.hidden) { exitEl.hidden = true; return; }
    if (!lb.hidden) { if (e.key === "Escape" || e.key === "Enter" || e.key === "q") closeLightbox(); e.preventDefault(); return; }
    if (e.target instanceof HTMLVideoElement && e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
    switch (e.key) {
      case "ArrowUp": select(sel - 1); break;
      case "ArrowDown": select(sel + 1); break;
      case "ArrowLeft": case "PageUp": scrollBody(-1); break;
      case "ArrowRight": case "PageDown": case " ": scrollBody(1); break;
      case "q": case "Q": exitEl.hidden = false; break;
      default: return;
    }
    e.preventDefault();
  });
  addEventListener("resize", drawConnector);
  new ResizeObserver(drawConnector).observe(msg);
  (document.fonts ? document.fonts.ready : Promise.resolve()).then(() => select(0));
  select(0);
})();
