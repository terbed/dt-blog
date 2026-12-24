(() => {
  const revision = Number(document.currentScript.dataset.revision);
  const ready = Promise.all([document.fonts.ready, new Promise(done => addEventListener("load", done, { once: true }))]);
  const blocks = () => [...document.querySelectorAll("[data-line]")];

  const flash = block => block.animate([{ backgroundColor: "#8888" }, { backgroundColor: "transparent" }], 900);

  const reveal = line => {
    const block = blocks().filter(block => Number(block.dataset.line) <= line).at(-1);
    if (!block) return scrollTo({ top: 0, behavior: "instant" });
    block.scrollIntoView({ block: "center", behavior: "instant" });
    flash(block);
  };

  const wanted = new URLSearchParams(location.search).get("line");
  if (wanted) {
    history.replaceState(null, "", location.pathname + location.hash);
    ready.then(() => reveal(Number(wanted)));
  }

  document.addEventListener("click", event => {
    const block = event.altKey && event.target.closest("[data-line]");
    if (!block) return;
    event.preventDefault();
    flash(block);
    fetch("/__dev/edit", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ path: location.pathname, line: Number(block.dataset.line) }),
    }).then(async response => { if (!response.ok) report(await response.text()); });
  });

  const panel = document.createElement("pre");
  panel.setAttribute("role", "alert");
  panel.style.cssText = "position:fixed;inset:auto 0 0;z-index:9;max-height:50vh;overflow:auto;margin:0;padding:1.6rem 2ch;" +
    "background:CanvasText;color:Canvas;font:inherit;white-space:pre-wrap";
  const report = text => {
    panel.textContent = text;
    if (text) document.body.append(panel);
    else panel.remove();
  };

  const events = new EventSource("/__dev/events");
  let interrupted = false;
  events.onerror = () => { interrupted = true; };
  events.onmessage = ({ data }) => {
    const state = JSON.parse(data);
    report(state.error ? `${state.error}\n\nThis is the last page that worked.` : "");
    if (state.error) return;
    const outdated = interrupted || state.revision !== revision;
    if (state.show && (outdated || state.show.path !== location.pathname)) location.assign(`${state.show.path}?line=${state.show.line}`);
    else if (state.show) reveal(state.show.line);
    else if (outdated) location.reload();
  };
  addEventListener("pagehide", () => events.close(), { once: true });
  addEventListener("pageshow", event => { if (event.persisted) location.reload(); });
})();
