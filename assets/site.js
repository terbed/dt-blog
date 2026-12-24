const root = document.documentElement;
const system = matchMedia("(prefers-color-scheme: dark)");
const currentTheme = () => root.dataset.theme ?? (system.matches ? "dark" : "light");

const button = document.querySelector(".theme");
const comments = document.querySelector(".giscus");
const commentsTheme = () => new URL(`${comments.dataset.theme}#${currentTheme()}`, location.href).href;

const showTheme = () => {
  const other = currentTheme() === "dark" ? "light" : "dark";
  button.textContent = other;
  button.setAttribute("aria-label", `Switch to the ${other} theme`);
  comments?.querySelector("iframe")?.contentWindow.postMessage(
    { giscus: { setConfig: { theme: commentsTheme() } } }, "https://giscus.app");
};

const choose = (name, value) => {
  if (value) root.dataset[name] = value;
  else delete root.dataset[name];
  try {
    if (value) localStorage.setItem(name, value);
    else localStorage.removeItem(name);
  } catch {}
};
const chosenTheme = () => root.dataset.theme ?? "auto";
const setTheme = theme => {
  choose("theme", theme === "auto" ? "" : theme);
  showTheme();
};
button.addEventListener("click", () => setTheme(currentTheme() === "dark" ? "light" : "dark"));
system.addEventListener("change", showTheme);
showTheme();
button.hidden = false;

if (comments) {
  new IntersectionObserver((entries, observer) => {
    if (!entries.some(entry => entry.isIntersecting)) return;
    observer.disconnect();
    const script = document.createElement("script");
    Object.assign(script, { src: "https://giscus.app/client.js", async: true, crossOrigin: "anonymous" });
    Object.assign(script.dataset, comments.dataset, {
      strict: "1", reactionsEnabled: "1", emitMetadata: "0", inputPosition: "top", lang: "en", theme: commentsTheme(),
    });
    comments.append(script);
  }, { rootMargin: "400px" }).observe(comments);
}

document.addEventListener("selectionchange", () => {
  root.classList.toggle("selecting", !getSelection().isCollapsed);
});

const requested = document.querySelector(".requested");
if (requested) requested.textContent = decodeURI(location.pathname);
