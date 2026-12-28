// The contact form's load-time token. The page is cached, so the token can't
// be rendered into it; the server drops forms without one or sent too fast.
export function initContact() {
  const token = document.querySelector<HTMLInputElement>("[data-contact-token]");
  if (!token) return;

  fetch("/contact/token", { credentials: "same-origin" })
    .then(r => (r.ok ? (r.json() as Promise<{ t: string }>) : null))
    .then(state => {
      if (state) token.value = state.t;
    })
    .catch(() => {
      /* offline: the form can't be sent anyway */
    });
}
