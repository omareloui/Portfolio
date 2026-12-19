// Single place GSAP is imported. `gsap` resolves to the vendored copy in
// web/vendor/gsap through the tsconfig `paths` entry (esbuild honours it too).
// Only the core (+ CSSPlugin) ships; plugins are left out to keep the bundle lean.
import { gsap } from "gsap";

export const reducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

export { gsap };
