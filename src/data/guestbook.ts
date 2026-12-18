// Guestbook entries are added by hand (no DB). People sign by email;
// copy good ones in here. TODO(omar): replace the seed entries with real ones.

export type GuestbookEntry = {
  name: string;
  message: string;
  date: string;
  tone: string;
};

export const guestbook: GuestbookEntry[] = [
  { name: "Omar", message: "First! Testing my own guestbook like a pro.", date: "2026-12-18", tone: "#e8643c" },
  { name: "A friendly stranger", message: "The grain on this site is very satisfying.", date: "2026-12-18", tone: "#d9b56b" },
  { name: "Neovim enjoyer", message: ":wq — nice site.", date: "2026-12-18", tone: "#2fa39a" },
  { name: "Arch user", message: "I use Arch too, btw.", date: "2026-12-18", tone: "#5b8def" },
  { name: "Leather fan", message: "Bring the leather shop back!", date: "2026-12-18", tone: "#b07a4a" },
  { name: "Recruiter #4", message: "Are you open to opportunities? (jk, hi Omar)", date: "2026-12-18", tone: "#c26bd9" },
];

export const signEmail = "contact@omareloui.com";
