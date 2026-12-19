// Small per-component behaviors. Each one is a no-op when its element isn't on the page.

const reducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

/** Glassy header once the page scrolls. */
export function initHeader() {
  const header = document.querySelector<HTMLElement>(".site-header");
  if (!header) return;
  const onScroll = () => header.classList.toggle("is-scrolled", scrollY > 8);
  addEventListener("scroll", onScroll, { passive: true });
  onScroll();
}

export function initScrollTop() {
  const button = document.querySelector<HTMLButtonElement>(".scroll-top");
  if (!button) return;
  button.addEventListener("click", () => scrollTo({ top: 0 }));
  const update = () => (button.dataset.hidden = String(scrollY < innerHeight * 0.8));
  addEventListener("scroll", update, { passive: true });
  update();
}

/** Home vs. visitor clock. The home time zone comes from `data-tz`. */
export function initClock() {
  const root = document.querySelector<HTMLElement>(".clock");
  if (!root) return;
  const tz = root.dataset.tz!;

  const minutesIn = (timeZone?: string) => {
    const parts = new Intl.DateTimeFormat("en-GB", {
      hour: "2-digit",
      minute: "2-digit",
      hour12: false,
      timeZone,
    }).formatToParts(new Date());
    const h = Number(parts.find(p => p.type === "hour")?.value ?? 0) % 24;
    const m = Number(parts.find(p => p.type === "minute")?.value ?? 0);
    return h * 60 + m;
  };

  const hhmm = (mins: number) =>
    `${String(Math.floor(mins / 60)).padStart(2, "0")}:${String(mins % 60).padStart(2, "0")}`;

  const $ = (sel: string) => root.querySelector<HTMLElement>(sel)!;

  function render() {
    const home = minutesIn(tz);
    const you = minutesIn();

    $('[data-clock="home"]').textContent = hhmm(home);
    $('[data-clock="you"]').textContent = hhmm(you);
    $('[data-bar="home"] span').style.left = `${(home / 1440) * 100}%`;
    $('[data-bar="you"] span').style.left = `${(you / 1440) * 100}%`;

    let diff = home - you;
    if (diff > 720) diff -= 1440;
    if (diff < -720) diff += 1440;
    const h = Math.abs(diff) / 60;
    const label = Number.isInteger(h) ? `${h}h` : `${h.toFixed(1)}h`;
    $('[data-clock="diff"]').textContent =
      diff === 0 ? "Same time as you" : diff > 0 ? `${label} ahead of you` : `${label} behind you`;
  }

  render();
  setInterval(render, 30_000);
}

/** Project screenshots → gallery, and the copy-email button. */
export function initHome() {
  document.querySelectorAll<HTMLButtonElement>(".project__shot").forEach(btn => {
    btn.addEventListener("click", () => {
      const srcs = (btn.dataset.imagesSrcs ?? "").split(",").filter(Boolean);
      dispatchEvent(new CustomEvent("opengallery", { detail: srcs }));
    });
  });

  const copy = document.querySelector<HTMLButtonElement>(".contact__copy");
  copy?.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(copy.dataset.copy!);
      copy.textContent = "Copied ✓";
    } catch {
      copy.textContent = "Couldn't copy";
    }
    setTimeout(() => (copy.textContent = "Copy"), 2000);
  });
}

/** Personal page: type out each greeting, pause, delete, next. */
export function initGreetings() {
  const el = document.querySelector<HTMLElement>(".p-hero__word");
  if (!el || reducedMotion()) return;
  const words: string[] = JSON.parse(el.dataset.greetings ?? "[]");
  if (words.length < 2) return;

  let w = 0;
  const sleep = (ms: number) => new Promise(r => setTimeout(r, ms));
  (async () => {
    for (;;) {
      await sleep(1800);
      const word = words[w]!;
      for (let i = word.length; i >= 0; i--) {
        el.textContent = word.slice(0, i);
        await sleep(45);
      }
      w = (w + 1) % words.length;
      const next = words[w]!;
      for (let i = 1; i <= next.length; i++) {
        el.textContent = next.slice(0, i);
        await sleep(85);
      }
    }
  })();
}

/** Full-screen screenshot viewer, opened by the `opengallery` event. */
export function initGallery() {
  const wrapper = document.querySelector<HTMLElement>(".gallery");
  const image = wrapper?.querySelector<HTMLElement>(".gallery__image");
  if (!wrapper || !image) return;

  const [current, total] = wrapper.querySelectorAll<HTMLElement>(".gallery__state span");
  const buttons = wrapper.querySelectorAll<HTMLButtonElement>(".buttons button");
  let index = 1;
  let srcs: string[] = [];
  let open = false;

  const pad = (n: number) => String(n).padStart(2, "0");

  function show() {
    const img = document.createElement("img");
    img.src = srcs[index - 1]!;
    img.alt = "a preview image of one of my projects";
    image!.replaceChildren(img);
    current!.textContent = pad(index);
    wrapper!.classList.toggle("gallery--start", index === 1);
    wrapper!.classList.toggle("gallery--end", index === srcs.length);
  }

  function step(by: number) {
    if (!open || !srcs.length) return;
    index = ((index - 1 + by + srcs.length) % srcs.length) + 1;
    show();
  }

  function setFocusable(on: boolean) {
    buttons.forEach(b => (b.tabIndex = on ? 0 : -1));
  }

  function close() {
    if (!open) return;
    open = false;
    wrapper!.dataset.isOpen = "false";
    wrapper!.style.transition =
      "opacity var(--show-transition-duration) ease-in-out, translate 0ms ease var(--show-transition-duration)";
    setTimeout(() => image!.replaceChildren(), 200);
    setFocusable(false);
  }

  addEventListener("opengallery", e => {
    srcs = (e as CustomEvent<string[]>).detail;
    if (!srcs.length) return;
    index = 1;
    total!.textContent = pad(srcs.length);
    show();
    setFocusable(true);
    open = true;
    wrapper.dataset.isOpen = "true";
    wrapper.style.transition =
      "opacity var(--show-transition-duration) ease-in-out var(--show-transition-duration), translate 0ms ease";
  });

  wrapper.querySelector(".buttons__next")?.addEventListener("click", () => step(1));
  wrapper.querySelector(".buttons__prev")?.addEventListener("click", () => step(-1));
  wrapper.querySelector(".buttons__close")?.addEventListener("click", close);

  addEventListener("keyup", e => {
    if (e.code === "Escape") close();
    else if (e.code === "ArrowRight" || e.code === "KeyL") step(1);
    else if (e.code === "ArrowLeft" || e.code === "KeyH") step(-1);
  });
}
