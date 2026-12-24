const total = document.querySelector(".total");
const everyPost = total.textContent;
const choices = document.querySelectorAll(".filter a");
const posts = document.querySelectorAll(".log > li");

const filter = () => {
  const tag = new URLSearchParams(location.search).get("tag") ?? "";
  let shown = 0, words = 0;
  for (const post of posts) {
    post.hidden = tag !== "" && !post.dataset.tags.split(" ").includes(tag);
    if (!post.hidden) shown++, words += Number(post.dataset.words);
  }
  for (const choice of choices) {
    if (choice.dataset.tag === tag) choice.setAttribute("aria-current", "true");
    else choice.removeAttribute("aria-current");
  }
  total.textContent = tag ? `total ${shown}, ${words.toLocaleString("en")} words` : everyPost;
};

document.querySelector("main").addEventListener("click", event => {
  const link = event.target.closest("a[data-tag]");
  if (!link || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
  event.preventDefault();
  history.pushState(null, "", link.dataset.tag ? "?tag=" + link.dataset.tag : location.pathname);
  filter();
});
addEventListener("popstate", filter);
filter();
