document.addEventListener("htmx:beforeRequest", (event) => {
  const form = event.detail.elt.closest("form");
  form?.parentElement.querySelector(":scope > .request-feedback")?.remove();
});

document.addEventListener("htmx:responseError", (event) => {
  const { elt, xhr } = event.detail;
  const form = elt.closest("form");
  if (!form || (xhr.status !== 429 && xhr.status !== 503)) return;

  const notice = document.createElement("p");
  notice.className = "request-feedback small text-danger mb-0";
  notice.setAttribute("role", "alert");
  const seconds = Number(xhr.getResponseHeader("Retry-After"));
  if (xhr.status === 429 && seconds > 0) {
    const minutes = Math.ceil(seconds / 60);
    notice.textContent = `Too many requests. Try again in ${minutes} ${minutes === 1 ? "minute" : "minutes"}.`;
  } else {
    notice.textContent = "The request could not be completed. Try again shortly.";
  }
  form.after(notice);
});
