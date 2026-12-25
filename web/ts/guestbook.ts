import { fill } from "./ui";

// Guestbook: live heart counts + progressive-enhanced heart toggling.
// Hearts work without JS (plain form POSTs); this just avoids reloads and
// patches the counts, since the page itself is served from a cache. Signing
// needs the load-time token that comes back with the counts.

type HeartState = { counts: Record<string, number>; mine: number[]; owner: number[]; t: string };

export function initGuestbook() {
  const notes = document.querySelectorAll<HTMLElement>(".note[data-id]");
  const token = document.querySelector<HTMLInputElement>("[data-sign-token]");
  if (!notes.length && !token) return;

  const byId = new Map<string, HTMLElement>();
  notes.forEach(n => byId.set(n.dataset.id!, n));

  function apply(id: string, count: number, mine: boolean, owner: boolean) {
    const note = byId.get(id);
    if (!note) return;
    const btn = note.querySelector<HTMLButtonElement>(".heart-btn");
    const num = note.querySelector<HTMLElement>(".heart-btn__count");
    const ownerBadge = note.querySelector<HTMLElement>(".note__owner");
    if (num) num.textContent = String(count);
    if (btn) {
      btn.setAttribute("aria-pressed", String(mine));
      const label = (mine ? btn.dataset.unlike : btn.dataset.like) ?? "{n}";
      btn.setAttribute("aria-label", fill(label, { n: String(count) }));
    }
    if (ownerBadge) ownerBadge.hidden = !owner;
  }

  fetch("/guestbook/hearts", { credentials: "same-origin" })
    .then(r => (r.ok ? (r.json() as Promise<HeartState>) : null))
    .then(state => {
      if (!state) return;
      if (token) token.value = state.t;
      const mine = new Set(state.mine.map(String));
      const owner = new Set(state.owner.map(String));
      byId.forEach((_, id) => apply(id, state.counts[id] ?? 0, mine.has(id), owner.has(id)));
    })
    .catch(() => {
      /* offline: keep the server-rendered counts */
    });

  document.querySelectorAll<HTMLFormElement>(".heart-form").forEach(form => {
    form.addEventListener("submit", async e => {
      e.preventDefault();
      const btn = form.querySelector<HTMLButtonElement>(".heart-btn");
      if (!btn || btn.disabled) return;
      btn.disabled = true;
      try {
        const res = await fetch(form.action, {
          method: "POST",
          body: new FormData(form),
          headers: { Accept: "application/json" },
          credentials: "same-origin",
        });
        if (res.ok) {
          const s = (await res.json()) as { id: number; count: number; mine: boolean; owner: boolean };
          apply(String(s.id), s.count, s.mine, s.owner);
        }
      } finally {
        btn.disabled = false;
      }
    });
  });

  // Character counter for the message box
  const msg = document.querySelector<HTMLTextAreaElement>("#gb-message");
  const left = document.querySelector<HTMLElement>("[data-chars-left]");
  if (msg && left) {
    const max = msg.maxLength;
    const format = left.dataset.charsLeft ?? "{n}";
    const update = () => (left.textContent = fill(format, { n: String(max - msg.value.length) }));
    msg.addEventListener("input", update);
    update();
  }
}
