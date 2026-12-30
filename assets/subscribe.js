{
  const form = document.querySelector(".subscribe form");
  const answer = document.querySelector(".subscribe .answer");
  const button = form.querySelector("button");

  form.addEventListener("submit", async event => {
    event.preventDefault();
    button.disabled = true;
    answer.textContent = "Subscribing…";
    let reply = {};
    try {
      reply = await (await fetch(form.action, { method: "POST", body: new URLSearchParams(new FormData(form)) })).json();
    } catch {}
    if (!reply.success) {
      button.disabled = false;
      answer.textContent = reply.error?.code === "INVALID_PARAMETERS" ? "That address does not look right." : "That did not go through. Please try again.";
      return;
    }
    form.remove();
    answer.textContent = reply.contact?.status === "PENDING"
      ? "Almost there. Confirm your address from the email that is on its way."
      : "Subscribed. New posts will reach your inbox.";
  });
}
