// Glowing dot-matrix text. `<canvas data-dots="HELLO">` renders the word as a
// grid of tiny square lights that pulse softly in the card's tone, with a
// faint dot for every unlit cell. Decorative only (aria-hidden in the markup).
import { gsap, reducedMotion } from "./gsap";

const STEP = 6; // CSS px between dot centres
const DOT = 3; // CSS px dot size
const FPS = 60;

type Dot = { x: number; y: number; phase: number; speed: number; lit: boolean };

function sample(text: string, cols: number, rows: number): boolean[] {
  const c = document.createElement("canvas");
  c.width = cols;
  c.height = rows;
  const ctx = c.getContext("2d", { willReadFrequently: true })!;
  // Fit the word to the grid: one sample per dot.
  let size = rows;
  ctx.font = `${size}px "Departure Mono", monospace`;
  const w = ctx.measureText(text).width;
  if (w > cols) size = Math.floor((size * cols) / w);
  ctx.font = `${size}px "Departure Mono", monospace`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillStyle = "#fff";
  ctx.fillText(text, cols / 2, rows / 2 + size * 0.06);
  const data = ctx.getImageData(0, 0, cols, rows).data;
  const lit: boolean[] = [];
  for (let i = 0; i < cols * rows; i++) lit.push(data[i * 4 + 3]! > 110);
  return lit;
}

function setup(canvas: HTMLCanvasElement) {
  const ctx = canvas.getContext("2d");
  const text = canvas.dataset.dots ?? "";
  if (!ctx || !text) return;

  let dots: Dot[] = [];
  let color = "";
  let dpr = 1;

  const readColor = () => {
    color = getComputedStyle(canvas).color;
  };

  function layout() {
    const { width, height } = canvas.getBoundingClientRect();
    if (!width || !height) return;
    dpr = Math.min(2, devicePixelRatio || 1);
    canvas.width = Math.round(width * dpr);
    canvas.height = Math.round(height * dpr);
    const cols = Math.floor(width / STEP);
    const rows = Math.floor(height / STEP);
    const lit = sample(text, cols, rows);
    const ox = (width - cols * STEP) / 2;
    const oy = (height - rows * STEP) / 2;
    dots = lit.map((on, i) => ({
      x: ox + (i % cols) * STEP,
      y: oy + Math.floor(i / cols) * STEP,
      phase: Math.random() * Math.PI * 2,
      speed: 0.5 + Math.random() * 1.2,
      lit: on,
    }));
  }

  function draw(t: number) {
    ctx!.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx!.clearRect(0, 0, canvas.width, canvas.height);
    ctx!.fillStyle = color;

    // Unlit grid first, no glow.
    ctx!.shadowBlur = 0;
    ctx!.globalAlpha = 0.08;
    for (const d of dots) if (!d.lit) ctx!.fillRect(d.x, d.y, DOT, DOT);

    ctx!.shadowColor = color;
    ctx!.shadowBlur = 6;
    for (const d of dots) {
      if (!d.lit) continue;
      // Each light breathes on its own slow cycle.
      const pulse = 0.5 + 0.5 * Math.sin(t * d.speed + d.phase);
      ctx!.globalAlpha = 0.45 + 0.55 * pulse;
      ctx!.fillRect(d.x, d.y, DOT, DOT);
    }
    ctx!.globalAlpha = 1;
  }

  readColor();
  // Accent swatches flip `data-accent` on <html>; pick the new colour up.
  new MutationObserver(() => {
    readColor();
    if (reducedMotion()) draw(0);
  }).observe(document.documentElement, { attributes: true, attributeFilter: ["data-accent"] });

  let visible = false;
  let last = 0;
  const tick = (time: number) => {
    if (!visible || time - last < 1 / FPS) return;
    last = time;
    draw(time);
  };

  document.fonts.load('16px "Departure Mono"').finally(() => {
    layout();
    draw(0);
    if (reducedMotion()) return;

    new IntersectionObserver(([entry]) => {
      visible = !!entry?.isIntersecting;
    }).observe(canvas);
    gsap.ticker.add(tick);

    let raf = 0;
    new ResizeObserver(() => {
      cancelAnimationFrame(raf);
      raf = requestAnimationFrame(() => {
        layout();
        draw(last);
      });
    }).observe(canvas);
  });
}

export function initDots() {
  document.querySelectorAll<HTMLCanvasElement>("canvas[data-dots]").forEach(setup);
}
