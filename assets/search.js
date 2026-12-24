const form = document.querySelector(".grep");
const field = form.querySelector("input");
const matches = document.querySelector(".matches");
const found = document.querySelector(".found");
const everything = document.querySelector(".everything");

const listed = ({ path, title, lines }, length) => {
  const row = line => element("li", {},
    element("a", { href: line.href, ariaLabel: `Line ${line.n}` }, `${line.n}`),
    element("span", {}, ...excerpt(line, length)));
  const list = element("ol", {}, ...lines.slice(0, linesPerFile).map(row));
  const rest = lines.slice(linesPerFile);
  if (rest.length) {
    const more = element("button", { type: "button", onclick: () => {
      const added = rest.map(row);
      more.parentElement.replaceWith(...added);
      added[0].querySelector("a").focus();
    } }, `${rest.length} more`);
    list.append(element("li", { className: "more" }, more));
  }
  return element("li", {}, element("h2", {}, element("a", { href: path }, title)), list);
};

const search = async () => {
  const pattern = field.value.trim();
  history.replaceState(null, "", pattern ? "?q=" + encodeURIComponent(pattern) : location.pathname);
  const files = pattern ? await grep(pattern) : [];
  if (pattern !== field.value.trim()) return;
  everything.hidden = pattern.length > 0;
  found.textContent = !pattern ? "" : files.length ? `${plural(countLines(files), "line")} in ${plural(files.length, "file")}` : noMatch;
  matches.replaceChildren(...files.map(file => listed(file, pattern.length)));
};

form.addEventListener("submit", event => { event.preventDefault(); search(); });
field.addEventListener("focus", searchIndex, { once: true });
field.addEventListener("input", search);
field.value = new URLSearchParams(location.search).get("q") ?? "";
if (field.value) search();
else field.focus();
