const pending = status.querySelector(".pending");
const hint = status.querySelector(".hint");
const paletteEntries = fetchOnce(status.dataset.palette);
const linked = selector => document.querySelector(selector)?.getAttribute("href");
const visit = href => href && location.assign(href);
const scroll = distance => scrollBy({ top: distance, behavior: "instant" });
const scrollLines = lines => scroll(lines * parseFloat(getComputedStyle(root).lineHeight));

let silence;
const say = text => {
  clearTimeout(silence);
  pending.textContent = text;
  silence = setTimeout(() => { pending.textContent = ""; }, 1500);
};
const cycleTheme = () => {
  setTheme({ auto: "light", light: "dark", dark: "auto" }[chosenTheme()]);
  say("theme " + chosenTheme());
};
const keysAreOff = () => root.dataset.keys === "off";
const toggleKeys = () => {
  choose("keys", keysAreOff() ? "" : "off");
  say(keysAreOff() ? "keys off" : "keys on");
};

const page = (label, path, keys) => ({ kind: "page", keys, label, run: () => visit(path) });
const source = linked('link[type="text/markdown"]');
const onMac = navigator.platform.startsWith("Mac");
const goto = "g ";
const actions = [
  { keys: "/", label: "grep", run: () => openPicker(grepMode) },
  { keys: ":", label: "palette", keyOnly: true, run: () => openPicker(paletteMode) },
  { keys: "g", label: "go to…", keyOnly: true, run: () => openGoto() },
  page("home", "/", "g h"),
  page("writing", "/writing/", "g w"),
  page("projects", "/projects/", "g p"),
  page("about", "/about/", "g a"),
  page("cv", "/cv/", "g c"),
  page("tags", "/tags/", "g t"),
  { keys: "g g", label: "top", run: () => scrollTo({ top: 0, behavior: "instant" }) },
  { keys: "g e", label: "end", run: () => scrollTo({ top: root.scrollHeight, behavior: "instant" }) },
  { keys: "j", label: "down", keyOnly: true, run: () => scrollLines(3) },
  { keys: "k", label: "up", keyOnly: true, run: () => scrollLines(-3) },
  ...(onMac ? [
    { keys: "ctrl-d", label: "half a page down", keyOnly: true, run: () => scroll(innerHeight / 2) },
    { keys: "ctrl-u", label: "half a page up", keyOnly: true, run: () => scroll(-innerHeight / 2) },
  ] : []),
  { keys: "]", label: "newer post", run: () => visit(linked('a[rel="next"]')) },
  { keys: "[", label: "older post", run: () => visit(linked('a[rel="prev"]')) },
  { keys: "t", label: "cycle theme", run: cycleTheme },
  { keys: "?", label: "list the keys", run: () => showKeys() },
  { label: "keys on/off", run: toggleKeys },
  ...["light", "dark", "auto"].map(theme => ({ label: "theme " + theme, run: () => setTheme(theme) })),
  ...(source ? [page("view source", source)] : []),
  page("feed", "/feed.xml"),
  page("cv.txt", "/cv.txt"),
];
const bound = keys => actions.find(action => action.keys === keys);

const popup = element("dialog", { className: "popup", tabIndex: -1, closedBy: "any" });
let prefix = "";
const openPopup = (title, rows, ...more) => {
  clearTimeout(silence);
  pending.textContent = prefix;
  popup.ariaLabel = title;
  popup.replaceChildren(element("h2", {}, title), element("dl", {}, ...rows.map(({ keys, label }) =>
    element("div", {}, element("dt", {}, keys), element("dd", {}, label)))), ...more);
  popup.showModal();
  popup.focus();
};
const openGoto = () => {
  prefix = goto;
  openPopup("goto", actions.filter(({ keys }) => keys?.startsWith(goto)).map(({ keys, label }) => ({ keys: keys.slice(goto.length), label })));
};
const showKeys = () => openPopup(keysAreOff() ? "keys (off)" : "keys",
  [...actions.filter(({ keys }) => keys && !keys.startsWith(goto)), { keys: "esc", label: "close" }],
  element("button", { type: "button", onclick: () => { popup.close(); toggleKeys(); } }, keysAreOff() ? "turn keys on" : "turn keys off"));
popup.addEventListener("close", () => {
  if (prefix) pending.textContent = "";
  prefix = "";
});

const fuzzy = (pattern, text) => {
  let score = text.includes(pattern) ? 10 * pattern.length : 0;
  let last = -1;
  for (const character of pattern.replaceAll(" ", "")) {
    const next = text.indexOf(character, last + 1);
    if (next < 0) return -1;
    score += next === last + 1 ? 3 : /[^a-z0-9]/.test(text[next - 1] ?? " ") ? 2 : 0;
    last = next;
  }
  return score;
};
const paletteMode = {
  sign: ":", name: "Palette",
  rows: async pattern => {
    const commands = actions.filter(({ keyOnly }) => !keyOnly).map(action => ({ kind: "command", ...action }));
    const isPage = ({ kind }) => kind === "page";
    const entries = [...commands.filter(isPage), ...await paletteEntries(), ...commands.filter(entry => !isPage(entry))];
    return entries
      .map(entry => ({ ...entry, score: fuzzy(pattern, typed(`${entry.kind} ${entry.label}`)) }))
      .filter(entry => entry.score >= 0)
      .sort((a, b) => pattern ? b.score - a.score : 0)
      .map(entry => ({ cells: [element("span", {}, entry.kind), entry.label], run: entry.run ?? (() => visit(entry.path)) }));
  },
};
const grepMode = {
  sign: "/", name: "Grep",
  rows: async pattern => {
    if (!pattern) return [];
    const files = await grep(pattern);
    const shown = files.flatMap(file => file.lines.slice(0, linesPerFile).map(line => ({
      cells: [element("span", {}, file.title), element("span", {}, `${line.n}`), element("span", {}, ...excerpt(line, pattern.length))],
      run: () => visit(line.href),
    })));
    const hidden = countLines(files) - shown.length;
    if (hidden) shown.push({ cells: [element("span", {}, "/search/"), element("span"), `${hidden} more`], run: () => visit("/search/?q=" + encodeURIComponent(pattern)) });
    return shown;
  },
};

const options = element("ul", { id: "site.picker-options", role: "listbox" });
const sign = element("label", { htmlFor: "site.picker-pattern" });
const prompt = element("input", { id: "site.picker-pattern", type: "text", role: "combobox", autocomplete: "off", autocapitalize: "off", spellcheck: false });
const tally = element("output");
const nothing = element("p", { className: "nothing", role: "status" });
const picker = element("dialog", { className: "picker", closedBy: "any" }, options, nothing, element("div", { className: "prompt" }, sign, prompt, tally));
prompt.setAttribute("aria-controls", options.id);
prompt.setAttribute("aria-expanded", "true");
document.body.append(popup, picker);

let mode, rows = [], selected = 0;
const select = index => {
  options.children[selected]?.setAttribute("aria-selected", "false");
  selected = rows.length ? (index + rows.length) % rows.length : 0;
  const option = options.children[selected];
  option?.setAttribute("aria-selected", "true");
  option?.scrollIntoView({ block: "nearest", behavior: "instant" });
  prompt.setAttribute("aria-activedescendant", option?.id ?? "");
  tally.textContent = `${rows.length ? selected + 1 : 0}/${rows.length}`;
};
const accept = () => {
  const row = rows[selected];
  if (!row) return;
  picker.close();
  row.run();
};
const update = async () => {
  const pattern = prompt.value.trim().toLowerCase();
  const latest = await mode.rows(pattern);
  if (pattern !== prompt.value.trim().toLowerCase()) return;
  rows = latest;
  options.replaceChildren(...rows.map((row, index) => element("li", { id: `site.option-${index}`, role: "option", onclick: () => { select(index); accept(); } }, ...row.cells)));
  nothing.textContent = pattern && !rows.length ? noMatch : "";
  select(0);
};
const openPicker = chosen => {
  mode = chosen;
  const field = document.querySelector("#q");
  if (mode === grepMode && field) return field.focus();
  picker.ariaLabel = mode.name;
  sign.textContent = mode.sign;
  sign.ariaLabel = mode.name;
  prompt.value = "";
  picker.showModal();
  prompt.focus();
  update();
};
prompt.addEventListener("input", update);
prompt.addEventListener("keydown", event => {
  if (event.isComposing) return;
  const step = { ArrowDown: 1, ArrowUp: -1 }[event.key];
  if (step) select(selected + step);
  else if (event.key === "Enter") accept();
  else return;
  event.preventDefault();
});

// On many layouts brackets and slashes need AltGr, which arrives as Alt or as Ctrl+Alt.
const pressed = event => {
  if (event.altKey) return /^[\w\s]$/.test(event.key) ? "" : event.key;
  return (event.ctrlKey ? "ctrl-" : "") + event.key;
};
document.addEventListener("keydown", event => {
  if (event.defaultPrevented || event.isComposing || picker.open || event.metaKey) return;
  if (["Shift", "Control", "Alt", "AltGraph"].includes(event.key)) return;
  if (popup.open) {
    if (["Escape", "Tab", "Enter", " "].includes(event.key)) return;
    event.preventDefault();
    const chosen = prefix && bound(prefix + event.key);
    popup.close();
    return chosen && chosen.run();
  }
  if (event.target.closest("input, textarea, select, [contenteditable]")) return event.key === "Escape" && event.target.blur();
  if (event.key === "Escape") return document.activeElement.blur();
  const action = keysAreOff() ? undefined : bound(pressed(event));
  if (!action) return;
  event.preventDefault();
  action.run();
});

hint.addEventListener("click", showKeys);
hint.hidden = false;
