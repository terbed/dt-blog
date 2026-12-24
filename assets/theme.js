(() => {
  try {
    const chosen = document.documentElement.dataset;
    const theme = localStorage.getItem("theme");
    if (theme === "light" || theme === "dark") chosen.theme = theme;
    if (localStorage.getItem("keys") === "off") chosen.keys = "off";
  } catch {}
})();
