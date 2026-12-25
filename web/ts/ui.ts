// Small per-component behaviors. Each one is a no-op when its element isn't on the page.
import { gsap, reducedMotion } from "./motion/gsap";

/** Glassy header once the page scrolls. */
export function initHeader() {
  const header = document.querySelector<HTMLElement>(".site-header");
  if (!header) return;
  const onScroll = () => header.classList.toggle("is-scrolled", scrollY > 8);
  addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  // Close the phone language dropdown on outside click or Escape.
  const menu = header.querySelector<HTMLDetailsElement>(".nav__lang-menu");
  if (!menu) return;
  document.addEventListener("click", e => {
    if (menu.open && !menu.contains(e.target as Node)) menu.open = false;
  });
  document.addEventListener("keydown", e => {
    if (e.key !== "Escape" || !menu.open) return;
    menu.open = false;
    menu.querySelector("summary")?.focus();
  });
}

export function initScrollTop() {
  const button = document.querySelector<HTMLButtonElement>(".scroll-top");
  if (!button) return;
  button.addEventListener("click", () => scrollTo({ top: 0 }));
  const update = () => (button.dataset.hidden = String(scrollY < innerHeight * 0.8));
  addEventListener("scroll", update, { passive: true });
  update();
}

/** Fill `{name}` placeholders in a translated string from the page. */
export const fill = (s: string, vars: Record<string, string>) =>
  s.replace(/\{(\w+)\}/g, (m, k: string) => vars[k] ?? m);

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
  const animate = !reducedMotion();

  const moveBar = (el: HTMLElement, mins: number) => {
    const left = `${(mins / 1440) * 100}%`;
    if (animate) gsap.to(el, { left, duration: 1.2, ease: "power3.out" });
    else el.style.left = left;
  };

  /**
   * Show `text` one glyph per cell, rolling only the glyphs that changed: the
   * old one slides up and out while the new one slides in from below.
   */
  const flipTo = (el: HTMLElement, text: string) => {
    el.setAttribute("aria-label", text);
    if (!animate) {
      el.textContent = text;
      return;
    }
    let cells = [...el.querySelectorAll<HTMLElement>(".clock__ch")];
    if (cells.length !== text.length) {
      // First paint: build the cells from whatever placeholder is showing.
      const prev = el.textContent ?? "";
      el.replaceChildren(
        ...[...text].map((_, i) => {
          const cell = document.createElement("span");
          cell.className = "clock__ch";
          cell.setAttribute("aria-hidden", "true");
          const g = document.createElement("span");
          g.textContent = prev[i] ?? " ";
          cell.append(g);
          return cell;
        }),
      );
      cells = [...el.querySelectorAll<HTMLElement>(".clock__ch")];
    }
    [...text].forEach((ch, i) => {
      const cell = cells[i]!;
      const old = cell.lastElementChild as HTMLElement | null;
      if (old?.textContent === ch) return;
      const next = document.createElement("span");
      next.textContent = ch;
      cell.append(next);
      const delay = i * 0.06;
      gsap.fromTo(next, { yPercent: 100 }, { yPercent: 0, duration: 0.5, delay, ease: "power3.out" });
      if (old)
        gsap.to(old, { yPercent: -100, duration: 0.5, delay, ease: "power3.out", onComplete: () => old.remove() });
    });
  };

  function render() {
    const home = minutesIn(tz);
    const you = minutesIn();

    flipTo($('[data-clock="home"]'), hhmm(home));
    flipTo($('[data-clock="you"]'), hhmm(you));
    moveBar($('[data-bar="home"] span'), home);
    moveBar($('[data-bar="you"] span'), you);

    let diff = home - you;
    if (diff > 720) diff -= 1440;
    if (diff < -720) diff += 1440;
    const h = Math.abs(diff) / 60;
    const label = fill(root.dataset.hours ?? "{n}h", { n: Number.isInteger(h) ? String(h) : h.toFixed(1) });
    const t = root.dataset;
    $('[data-clock="diff"]').textContent =
      diff === 0 ? (t.same ?? "") : fill((diff > 0 ? t.ahead : t.behind) ?? "{d}", { d: label });
  }

  render();
  setInterval(render, 30_000);
}

/** Project screenshots and photo stacks → gallery, and the copy-email button. */
export function initHome() {
  document.querySelectorAll<HTMLButtonElement>(".project__shot, button.shots").forEach(btn => {
    btn.addEventListener("click", () => {
      const srcs = (btn.dataset.imagesSrcs ?? "").split(",").filter(Boolean);
      dispatchEvent(new CustomEvent("opengallery", { detail: srcs }));
    });
  });

  const copy = document.querySelector<HTMLButtonElement>(".contact__copy");
  copy?.addEventListener("click", async () => {
    try {
      await navigator.clipboard.writeText(copy.dataset.copy!);
      copy.textContent = copy.dataset.copied ?? "";
    } catch {
      copy.textContent = copy.dataset.failed ?? "";
    }
    setTimeout(() => (copy.textContent = copy.dataset.label ?? ""), 2000);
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
    img.alt = wrapper!.dataset.imgAlt ?? "";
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

  // Arrow keys follow the reading direction; h/l stay vim-style.
  const fwd = document.documentElement.dir === "rtl" ? -1 : 1;

  // Clicking anywhere but the image or the controls closes the viewer.
  let swiped = false;
  wrapper.addEventListener("click", e => {
    if (swiped) return void (swiped = false);
    if (!(e.target as Element).closest("img, button, .gallery__state")) close();
  });

  // Horizontal swipe flips images like the arrow keys; pinches and mostly
  // vertical drags are ignored.
  let start: { x: number; y: number } | null = null;
  wrapper.addEventListener(
    "touchstart",
    e => {
      const t = e.touches[0];
      start = e.touches.length === 1 && t ? { x: t.clientX, y: t.clientY } : null;
    },
    { passive: true },
  );
  wrapper.addEventListener("touchend", e => {
    const t = e.changedTouches[0];
    if (!start || !t) return;
    const dx = t.clientX - start.x;
    const dy = t.clientY - start.y;
    start = null;
    if (Math.abs(dx) < 40 || Math.abs(dx) < Math.abs(dy) * 1.5) return;
    swiped = true;
    setTimeout(() => (swiped = false), 400);
    step(dx < 0 ? fwd : -fwd);
  });
  addEventListener("keyup", e => {
    if (e.code === "Escape") close();
    else if (e.code === "ArrowRight") step(fwd);
    else if (e.code === "ArrowLeft") step(-fwd);
    else if (e.code === "KeyL") step(1);
    else if (e.code === "KeyH") step(-1);
  });
}

/** Tab lists (the personal page's shelf): click or arrow keys switch panels. */
export function initTabs() {
  document.querySelectorAll<HTMLElement>('[role="tablist"]').forEach(list => {
    const tabs = [...list.querySelectorAll<HTMLButtonElement>('[role="tab"]')];

    function select(tab: HTMLButtonElement) {
      for (const t of tabs) {
        const on = t === tab;
        t.setAttribute("aria-selected", String(on));
        t.tabIndex = on ? 0 : -1;
        document.getElementById(t.getAttribute("aria-controls") ?? "")?.classList.toggle("is-active", on);
      }
    }

    list.addEventListener("click", e => {
      const tab = (e.target as Element).closest<HTMLButtonElement>('[role="tab"]');
      if (tab) select(tab);
    });
    list.addEventListener("keydown", e => {
      const i = tabs.indexOf(document.activeElement as HTMLButtonElement);
      if (i < 0) return;
      const fwd = document.documentElement.dir === "rtl" ? -1 : 1;
      const next = {
        ArrowRight: i + fwd,
        ArrowLeft: i - fwd,
        Home: 0,
        End: tabs.length - 1,
      }[e.key];
      if (next === undefined) return;
      e.preventDefault();
      const tab = tabs[(next + tabs.length) % tabs.length]!;
      select(tab);
      tab.focus();
    });
  });
}
