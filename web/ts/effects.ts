import { reducedMotion } from "./motion/gsap";

/** Fade/rise elements marked with `data-reveal` once they scroll into view. */
export function initReveal() {
  const elements = document.querySelectorAll<HTMLElement>("[data-reveal]");
  if (!("IntersectionObserver" in window)) {
    elements.forEach(el => el.classList.add("is-visible"));
    return;
  }

  // Once revealed, drop the stagger delay so it doesn't also hold back hover
  // transitions, and let CSS switch those to their snappier stepped timing.
  const settle = (el: HTMLElement) => {
    el.style.removeProperty("--reveal-delay");
    el.classList.add("is-revealed");
  };

  const observer = new IntersectionObserver(
    entries => {
      // Everything entering together cascades in DOM order, 35ms apart (CSS).
      entries
        .filter(e => e.isIntersecting)
        .map(e => e.target as HTMLElement)
        .sort((a, b) => (a.compareDocumentPosition(b) & Node.DOCUMENT_POSITION_FOLLOWING ? -1 : 1))
        .forEach((el, i) => {
          el.style.setProperty("--reveal-delay", String(i));
          el.classList.add("is-visible");
          setTimeout(() => settle(el), 400 + i * 35 + 50);
          observer.unobserve(el);
        });
    },
    { threshold: 0.12, rootMargin: "0px 0px -40px 0px" },
  );

  elements.forEach(el => observer.observe(el));
}

/** Animated film grain on a fixed canvas. Renders at low res and ~12fps. */
export function initGrain() {
  const canvas = document.querySelector<HTMLCanvasElement>("#grain");
  const ctx = canvas?.getContext("2d");
  if (!canvas || !ctx) return;

  const SCALE = 2; // draw at half res, CSS scales it up — chunkier, cheaper
  let img: ImageData;

  function resize() {
    canvas!.width = Math.ceil(innerWidth / SCALE);
    canvas!.height = Math.ceil(innerHeight / SCALE);
    img = ctx!.createImageData(canvas!.width, canvas!.height);
  }

  function draw() {
    const d = img.data;
    for (let i = 0; i < d.length; i += 4) {
      const v = (Math.random() * 255) | 0;
      d[i] = d[i + 1] = d[i + 2] = v;
      d[i + 3] = 255;
    }
    ctx!.putImageData(img, 0, 0);
  }

  resize();
  addEventListener("resize", resize);
  draw();
  if (reducedMotion()) return;

  let last = 0;
  function loop(ts: number) {
    requestAnimationFrame(loop);
    if (document.hidden || ts - last < 80) return;
    last = ts;
    draw();
  }
  requestAnimationFrame(loop);
}

/** Cursor-following spotlight on `[data-spotlight]` cards (sets --mx / --my). */
export function initSpotlight() {
  if (matchMedia("(hover: none)").matches) return;
  document.querySelectorAll<HTMLElement>("[data-spotlight]").forEach(el => {
    el.addEventListener("pointermove", e => {
      const r = el.getBoundingClientRect();
      el.style.setProperty("--mx", `${e.clientX - r.left}px`);
      el.style.setProperty("--my", `${e.clientY - r.top}px`);
    });
  });
}

const GLYPHS = "!<>-_\\/[]{}=+*^?#░▒▓█";

/** Scramble text on hover/focus for `[data-scramble]`, then settle on the real text. */
export function initScramble() {
  if (reducedMotion()) return;

  document.querySelectorAll<HTMLElement>("[data-scramble]").forEach(el => {
    // Latin glyph noise would break Arabic letter joining; leave it be.
    if (/[\u0600-\u06FF]/.test(el.textContent ?? "")) return;
    const target = el.closest<HTMLElement>("a, button, [data-scramble-host]") ?? el;
    const original = el.textContent ?? "";
    let frame = 0;
    let raf = 0;

    function run() {
      cancelAnimationFrame(raf);
      frame = 0;
      const total = original.length * 2 + 6;
      const tick = () => {
        const settled = Math.floor((frame / total) * original.length);
        el.textContent = [...original]
          .map((ch, i) => (i < settled || ch === " " ? ch : GLYPHS[(Math.random() * GLYPHS.length) | 0]))
          .join("");
        if (frame++ < total) raf = requestAnimationFrame(tick);
        else el.textContent = original;
      };
      tick();
    }

    target.addEventListener("pointerenter", run);
    target.addEventListener("focus", run);
  });
}

/** Flicker the nav logo's pixels on hover/focus, settling left to right. */
export function initLogoFlicker() {
  if (reducedMotion()) return;

  document.querySelectorAll<HTMLElement>(".nav__brand").forEach(brand => {
    const cells = [...brand.querySelectorAll<SVGRectElement>(".logo__px")];
    if (!cells.length) return;
    const cols = cells.map(c => Number(c.getAttribute("x")));
    const width = Math.max(...cols) + 1;
    const total = 14;
    let frame = 0;
    let raf = 0;

    function run() {
      cancelAnimationFrame(raf);
      frame = 0;
      const tick = () => {
        const settled = (frame / total) * width;
        cells.forEach((c, i) => {
          c.style.opacity = cols[i] < settled || Math.random() < 0.55 ? "" : "0";
        });
        if (frame++ < total) raf = requestAnimationFrame(tick);
        else cells.forEach(c => (c.style.opacity = ""));
      };
      tick();
    }

    brand.addEventListener("pointerenter", run);
    brand.addEventListener("focus", run);
  });
}

/** Stream `[data-stream]` text in word-by-word. Content is in the HTML, so no-JS is fine. */
export function initStream() {
  if (reducedMotion()) return;

  document.querySelectorAll<HTMLElement>("[data-stream]").forEach(root => {
    const words: HTMLElement[] = [];

    const walk = (node: Node) => {
      [...node.childNodes].forEach(child => {
        if (child.nodeType === Node.TEXT_NODE) {
          const frag = document.createDocumentFragment();
          (child.textContent ?? "").split(/(\s+)/).forEach(part => {
            if (!part) return;
            if (/^\s+$/.test(part)) return frag.append(part);
            const span = document.createElement("span");
            span.textContent = part;
            span.style.opacity = "0";
            words.push(span);
            frag.append(span);
          });
          child.replaceWith(frag);
        } else if (child instanceof HTMLElement && child.tagName === "A") {
          child.style.opacity = "0";
          words.push(child);
        } else {
          walk(child);
        }
      });
    };
    walk(root);

    const start = Number(root.dataset.streamDelay ?? 300);
    words.forEach((w, i) => {
      setTimeout(
        () => {
          w.style.opacity = "";
          w.classList.add("word-in");
        },
        start + i * 28,
      );
    });
  });
}

/** Count `[data-count]` numbers up from 0 when they become visible. */
export function initCounters() {
  const els = document.querySelectorAll<HTMLElement>("[data-count]");
  if (reducedMotion() || !("IntersectionObserver" in window)) return;

  const io = new IntersectionObserver(
    entries => {
      entries.forEach(entry => {
        if (!entry.isIntersecting) return;
        io.unobserve(entry.target);
        const el = entry.target as HTMLElement;
        const to = Number(el.dataset.count);
        const from = el.dataset.countFrom ? Number(el.dataset.countFrom) : 0;
        const suffix = el.dataset.suffix ?? "";
        const t0 = performance.now();
        const D = 1200;
        const step = (t: number) => {
          const p = Math.min(1, (t - t0) / D);
          const eased = 1 - Math.pow(1 - p, 3);
          el.textContent = `${Math.round(from + (to - from) * eased)}${suffix}`;
          if (p < 1) requestAnimationFrame(step);
        };
        requestAnimationFrame(step);
      });
    },
    { threshold: 0.5 },
  );

  els.forEach(el => io.observe(el));
}

export const ACCENTS = ["ember", "leather", "nile", "sand", "brick"] as const;
export type Accent = (typeof ACCENTS)[number];
const ACCENT_KEY = "accent";

/** Swatch buttons `[data-accent-pick]` set `data-accent` on <html> and persist it. */
export function initAccent() {
  const buttons = document.querySelectorAll<HTMLButtonElement>("[data-accent-pick]");
  const current = () => (document.documentElement.dataset.accent as Accent | undefined) ?? "ember";

  const sync = () =>
    buttons.forEach(b => b.setAttribute("aria-pressed", String(b.dataset.accentPick === current())));

  buttons.forEach(b =>
    b.addEventListener("click", () => {
      const accent = b.dataset.accentPick as Accent;
      if (accent === "ember") delete document.documentElement.dataset.accent;
      else document.documentElement.dataset.accent = accent;
      try {
        localStorage.setItem(ACCENT_KEY, accent);
      } catch {
        /* storage blocked — fine, it just won't persist */
      }
      sync();
    }),
  );
  sync();
}

export function initEffects() {
  initReveal();
  initGrain();
  initSpotlight();
  initScramble();
  initLogoFlicker();
  initStream();
  initCounters();
  initAccent();
}
