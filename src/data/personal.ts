// Everything on /personal lives here. Hardcoded on purpose — no DB.
// Lines marked TODO(omar) are placeholders: swap in the real thing.

export const greetings = ["Hello", "مرحبا", "Hola", "Hi there", "أهلاً", "¿Qué tal?"];

export type Hobby = {
  title: string;
  body: string;
  tone: string;
  link?: { label: string; href: string };
};

export const hobbies: Hobby[] = [
  {
    title: "Leatherwork",
    body: "Wallets, card holders, straps — cut, stitched and burnished by hand. Slow work, and that's the point.",
    tone: "#b07a4a",
    link: { label: "@odinleatherstore", href: "https://links.omareloui.com/odin-ig?s=portfolio" },
  },
  {
    title: "Languages",
    body: "Studied Spanish and English at Al-Alsun before code stole me. Arabic at home, English at work, Spanish when nobody's listening.",
    tone: "#2fa39a",
  },
  {
    title: "Ricing Linux",
    body: "Arch (btw), Nix for the reproducible bits, and a Neovim config I will never call finished.",
    tone: "#5b8def",
  },
  {
    // TODO(omar): replace with a real hobby of yours
    title: "Music",
    body: "Always something playing while I work. Mostly instrumental when I'm deep in it.",
    tone: "#c26bd9",
  },
];

export const languages = [
  { name: "Arabic", level: "Native", pct: 100 },
  { name: "English", level: "Fluent", pct: 92 },
  { name: "Spanish", level: "Conversational", pct: 65 },
];

export const setup = [
  ["os", "Arch Linux (btw)"],
  ["pkgs", "Nix + pacman"],
  ["editor", "Neovim"],
  ["shell", "zsh"], // TODO(omar): confirm
  ["wm", "Hyprland"], // TODO(omar): confirm
  ["design", "Figma"],
] as const;

// TODO(omar): replace with your actual routine
export const routine = [
  { time: "07:30", what: "Coffee, no screens" },
  { time: "09:00", what: "Work — deep focus block" },
  { time: "13:00", what: "Lunch + a walk" },
  { time: "18:00", what: "Leather bench" },
  { time: "21:00", what: "Side projects / dotfiles" },
  { time: "00:00", what: "Sleep (aspirationally)" },
];

export type PlanStatus = "done" | "ongoing" | "planned";

// TODO(omar): replace with your actual plans
export const plans: { what: string; status: PlanStatus }[] = [
  { what: "Graduate from Al-Alsun", status: "done" },
  { what: "Switch careers into software", status: "done" },
  { what: "Senior engineer role", status: "done" },
  { what: "Fully declarative Nix setup", status: "ongoing" },
  { what: "Reopen the leather shop", status: "ongoing" },
  { what: "Get fluent in Spanish again", status: "planned" },
  { what: "Ship an open-source tool people use", status: "planned" },
];

// TODO(omar): replace with real numbers
export const counters = [
  { value: 2017, label: "Wrote my first line of code", raw: true },
  { value: 40, label: "Leather pieces made", suffix: "+" },
  { value: 3, label: "Languages spoken" },
  { value: 1200, label: "Neovim config commits", suffix: "+" },
];
