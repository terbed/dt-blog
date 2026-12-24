const status = document.querySelector(".status");
const linesPerFile = 4;
const context = 48;

const element = (name, properties, ...children) => {
  const created = Object.assign(document.createElement(name), properties);
  created.append(...children);
  return created;
};

const fetchOnce = address => {
  let request;
  return () => request ??= fetch(address).then(response => response.json());
};
const searchIndex = fetchOnce(status.dataset.index);

const excerpt = ({ text, at }, length) => {
  const start = at > context ? text.indexOf(" ", at - context) + 1 : 0;
  const end = at + length + 2 * context;
  return [(start ? "…" : "") + text.slice(start, at), element("mark", {}, text.slice(at, at + length)),
    text.slice(at + length, end) + (end < text.length ? "…" : "")];
};

// Same length in and out, because a match is cut from the original text by position.
const typed = text => text.toLowerCase().replace(/[‘’]/g, "'").replace(/[“”]/g, '"').replace(/[−–—]/g, "-");
const grep = async pattern => {
  const wanted = typed(pattern);
  const results = (await searchIndex()).map(file => ({
    ...file,
    titled: typed(file.title).includes(wanted),
    lines: [{ n: 1, text: file.title }, ...file.lines]
      .map((line, index, all) => ({ ...line, heading: index === 0 || line.id !== all[index - 1].id, at: typed(line.text).indexOf(wanted), href: file.path + (line.id ? "#" + line.id : "") }))
      .filter(line => line.at >= 0)
      .sort((a, b) => b.heading - a.heading),
  })).filter(file => file.lines.length);
  return results.sort((a, b) => b.titled - a.titled || b.lines.length - a.lines.length);
};

const noMatch = "no match, exit status 1";
const plural = (count, noun) => `${count} ${noun}${count === 1 ? "" : "s"}`;
const countLines = files => files.reduce((sum, file) => sum + file.lines.length, 0);
