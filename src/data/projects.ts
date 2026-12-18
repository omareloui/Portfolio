export interface Project {
  title: string;
  subtitle: string;
  description: string;
  /** Hover spotlight color for the card. */
  tone: string;
  link?: string;
  github: string;
  images: string[];
  technologies: string[];
}

export const projects: Project[] = [
  {
    title: "Alsun Yearbook",
    subtitle: "A digital yearbook for my college class",
    description:
      "A private online yearbook for my college class, so we can keep in touch long after graduation. Members-only, with authentication.",
    tone: "#e8643c",
    link: "https://links.omareloui.com/yearbook?s=portfolio",
    github: "https://links.omareloui.com/yearbook-gh?s=portfolio",
    images: [
      "/images/projects/alsun/01.webp",
      "/images/projects/alsun/02.webp",
      "/images/projects/alsun/03.webp",
      "/images/projects/alsun/04.webp",
      "/images/projects/alsun/05.webp",
      "/images/projects/alsun/06.webp",
      "/images/projects/alsun/07.webp",
    ],
    technologies: ["Nuxt", "Vue", "TypeScript", "Sass", "Node", "MongoDB", "JWT", "Figma", "Heroku"],
  },
  {
    title: "Links",
    subtitle: "Personal link shortener",
    description: "My personal link shortener with click tracking — every slug is mine to pick.",
    tone: "#2fa39a",
    link: "https://links.omareloui.com/links_?s=portfolio",
    github: "https://links.omareloui.com/links-gh?s=portfolio",
    images: [
      "/images/projects/links/01.webp",
      "/images/projects/links/02.webp",
      "/images/projects/links/03.webp",
      "/images/projects/links/04.webp",
    ],
    technologies: ["Nuxt", "Vue", "TypeScript", "Sass", "Node", "MongoDB", "RestAPI"],
  },
  {
    title: "Image Processor",
    subtitle: "Image processing API with a UI",
    description:
      "An API (with UI) for generating placeholders and resizing, filtering and converting images. Built during the FWD scholarship; I still reach for it.",
    tone: "#d9b56b",
    github: "https://links.omareloui.com/imageprocessor-gh?s=portfolio",
    images: ["/images/projects/image_processor/01.webp", "/images/projects/image_processor/02.webp"],
    technologies: ["Node", "TypeScript", "ExpressJs", "Sharp", "EJS", "AlpineJs", "Jasmine"],
  },
  {
    title: "Color Generator",
    subtitle: "Random color generator",
    description: "A playful random color generator, inspired by colorspark.app.",
    tone: "#c26bd9",
    link: "https://links.omareloui.com/colorgenerator?s=portfolio",
    github: "https://links.omareloui.com/colorgenerator-gh?s=portfolio",
    images: ["/images/projects/color_generator/01.webp", "/images/projects/color_generator/02.webp"],
    technologies: ["JavaScript", "Sass", "Html", "Netlify"],
  },
  {
    title: "Music Utils",
    subtitle: "Tools for a tidy music library",
    description:
      "Scripts that keep my music library tidy: organize files by metadata, fetch lyrics, and grab high-quality tracks. Ships as a CLI and an API with a Spotify userscript.",
    tone: "#5b8def",
    github: "https://links.omareloui.com/musicutils-gh?s=portfolio",
    images: ["/images/projects/music_utils/01.webp"],
    technologies: ["Python", "JavaScript"],
  },
  {
    title: "LemmeIn",
    subtitle: "Account manager that remembers how you signed in",
    description:
      "An account manager that remembers how you signed in — password or “Sign in with Google/Facebook” — not just the password.",
    tone: "#e04848",
    github: "https://links.omareloui.com/lemmein-gh?s=portfolio",
    images: ["/images/projects/lemmein/01.webp"],
    technologies: ["Deno", "TypeScript", "MongoDB", "JWT", "Nuxt", "Vue", "Sass"],
  },
];
