if (navigator.clipboard) {
  for (const block of document.querySelectorAll(".code")) {
    const button = element("button", { type: "button", className: "copy" }, "copy");
    button.addEventListener("click", async () => {
      const code = block.querySelector("code").textContent.replace(/\n$/, "");
      try {
        await navigator.clipboard.writeText(code);
      } catch {
        return say("the clipboard refused");
      }
      const lines = code.split("\n").length;
      say(`copied ${lines} ${lines === 1 ? "line" : "lines"}`);
      button.textContent = "copied";
      setTimeout(() => { button.textContent = "copy"; }, 1500);
    });
    block.append(button);
  }
}
