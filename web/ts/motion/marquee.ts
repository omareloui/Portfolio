// Marquees driven by GSAP instead of the CSS keyframe: scrolling kicks them
// faster and flips their direction to follow the scroll, hovering stops them.
// CSS animation stays the fallback without JS or with reduced motion.
import { gsap, reducedMotion } from "./gsap";

const MAX_BOOST = 4;

export function initMarquee() {
  const marquees = document.querySelectorAll<HTMLElement>(".marquee");
  if (!marquees.length || reducedMotion()) return;

  const loops = [...marquees].flatMap(m => {
    const track = m.querySelector<HTMLElement>(".marquee__track");
    if (!track) return [];
    const duration = parseFloat(getComputedStyle(m).getPropertyValue("--duration")) || 40;
    const base = m.classList.contains("marquee--reverse") ? -1 : 1;

    m.classList.add("is-gsap");
    // Loop 0 → -50% (the list is rendered twice). Start deep into the repeat so
    // a negative timeScale (scrolling up) has room to rewind.
    const loop = gsap.fromTo(track, { xPercent: 0 }, { xPercent: -50, duration, ease: "none", repeat: -1 });
    loop.totalTime(duration * 1000);

    const hover = { k: 1 }; // eases to 0 while hovered
    const state = { base, hover, loop, visible: true };
    const settle = (k: number) =>
      gsap.to(hover, { k, duration: 0.5, ease: "power2.out", overwrite: true, onUpdate: apply });
    m.addEventListener("pointerenter", () => settle(0));
    m.addEventListener("pointerleave", () => settle(1));

    // Off-screen marquees don't need to tick.
    new IntersectionObserver(([e]) => {
      state.visible = !!e?.isIntersecting;
      state.visible ? loop.resume() : loop.pause();
    }).observe(m);

    return [state];
  });
  if (!loops.length) return;

  const dir = { v: 1 }; // eases toward the last scroll direction (±1)
  const speed = { boost: 1 };

  function apply() {
    for (const l of loops) l.loop.timeScale(l.base * dir.v * speed.boost * l.hover.k);
  }
  apply();

  let lastY = scrollY;
  let lastT = performance.now();
  addEventListener(
    "scroll",
    () => {
      const now = performance.now();
      const dy = scrollY - lastY;
      const v = (dy / Math.max(1, now - lastT)) * 1000; // px/s
      lastY = scrollY;
      lastT = now;
      if (Math.abs(dy) < 1) return;
      const to = dy < 0 ? -1 : 1;
      if (to !== Math.sign(dir.v) || Math.abs(dir.v) < 1)
        gsap.to(dir, { v: to, duration: 0.6, ease: "power2.inOut", overwrite: true, onUpdate: apply });
      // Ease up to the target speed, then settle back, instead of jumping per scroll event.
      const target = Math.min(MAX_BOOST, 1 + Math.abs(v) / 800);
      if (target > speed.boost)
        gsap
          .timeline({ onUpdate: apply })
          .to(speed, { boost: target, duration: 0.25, ease: "power2.out", overwrite: true })
          .to(speed, { boost: 1, duration: 1.2, ease: "power2.inOut" });
    },
    { passive: true },
  );
}
