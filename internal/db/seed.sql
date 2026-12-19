-- Initial content, ported verbatim from the old src/data/*.ts files.
-- Runs once, only when the database is brand new (see migrate.go).
-- After that the database is the source of truth: edit content at /admin.

INSERT INTO settings (key, value) VALUES
  ('now_updated', 'Dec 2026'),
  ('city', 'Cairo'),
  ('country', 'Egypt'),
  ('time_zone', 'Africa/Cairo'),
  ('resume_url', 'https://docs.google.com/document/d/1bnDG2nmA_nEA9bUAqrBCYPAzzlWZh_vcDr4ts7ZApQo/export?format=pdf'),
  ('contact_email', 'contact@omareloui.com'),
  ('phone', '+201119447500'),
  ('job_title', 'Senior Associate Software Engineer');

INSERT INTO socials (pos, slug, label) VALUES
  (1, 'github', 'GitHub'),
  (2, 'linkedin', 'LinkedIn'),
  (3, 'telegram', 'Telegram');

INSERT INTO now_lines (pos, text, link_label, link_href) VALUES
  (1, 'Settling in as Senior Associate SWE at', 'PwC', 'https://www.pwc.com'),
  (2, 'Tinkering with my Nix config. Again.', '', ''),
  (3, 'A leather wallet half-stitched on the desk.', '', '');

INSERT INTO work (pos, from_date, to_date, title, company, link, bullets, tech) VALUES
  (1, 'Oct 2026', '', 'Senior Associate Software Engineer', 'PwC', 'https://www.pwc.com', '', ''),
  (2, 'Jun 2025', 'Sep 2026', 'Sr. Security Full-Stack Software Engineer', 'Orange Cyberdefense', 'https://www.orangecyberdefense.com',
   'Automated infrastructure provisioning with Ansible and ran containerized services and PostgreSQL in production.
Built Python integrations with enterprise security systems and ElasticSearch-powered search to sharpen threat detection.
Modernized legacy Angular apps and built internal tools that made fellow developers faster.',
   'Python
Angular
Ansible
ElasticSearch
Docker
PostgreSQL
RSyslog
Microservices
TypeScript
JavaScript
LDAP
Git
GitLab'),
  (3, 'Mar 2023', 'Mar 2025', 'Back-End Developer', 'Arab African International Bank', 'https://aaib.com',
   'Built and maintained critical distributed systems in Go and NestJS (gRPC, RabbitMQ) for internal and public use.
Created shared tooling and conventions so teams could ship consistently and communicate better.
Helped design the architecture of a major platform project.',
   'Microservices
Go
gRPC
Protobuf
NestJS
Node
ExpressJs
TypeScript
JavaScript
RabbitMQ
Jest
GraphQL
LDAP
Docker
Makefile
Bazel
Prettier
ESLint
Pug
MJML
Git
GitLab'),
  (4, 'Jun 2024', 'Feb 2025', 'Full-Stack Software Engineer', 'What''s Cookin', 'https://whatscookin.us',
   'Designed and shipped product features and tuned SQL queries for performance.
Built secure data models with ComposeDB and DID-based authentication.
Migrated a Python data pipeline to real-time microservices and made the React front-end more interactive.',
   'Microservices
ExpressJs
Node
Python
ReactJs
TypeScript
JavaScript
Docker
Prettier
ESLint
Git
GitHub');

INSERT INTO projects (pos, title, subtitle, description, tone, link, github, images, technologies) VALUES
  (1, 'Alsun Yearbook', 'A digital yearbook for my college class',
   'A private online yearbook for my college class, so we can keep in touch long after graduation. Members-only, with authentication.',
   '#e8643c', 'https://links.omareloui.com/yearbook?s=portfolio', 'https://links.omareloui.com/yearbook-gh?s=portfolio',
   '/images/projects/alsun/01.webp
/images/projects/alsun/02.webp
/images/projects/alsun/03.webp
/images/projects/alsun/04.webp
/images/projects/alsun/05.webp
/images/projects/alsun/06.webp
/images/projects/alsun/07.webp',
   'Nuxt
Vue
TypeScript
Sass
Node
MongoDB
JWT
Figma
Heroku'),
  (2, 'Links', 'Personal link shortener',
   'My personal link shortener with click tracking — every slug is mine to pick.',
   '#2fa39a', 'https://links.omareloui.com/links_?s=portfolio', 'https://links.omareloui.com/links-gh?s=portfolio',
   '/images/projects/links/01.webp
/images/projects/links/02.webp
/images/projects/links/03.webp
/images/projects/links/04.webp',
   'Nuxt
Vue
TypeScript
Sass
Node
MongoDB
RestAPI'),
  (3, 'Image Processor', 'Image processing API with a UI',
   'An API (with UI) for generating placeholders and resizing, filtering and converting images. Built during the FWD scholarship; I still reach for it.',
   '#d9b56b', '', 'https://links.omareloui.com/imageprocessor-gh?s=portfolio',
   '/images/projects/image_processor/01.webp
/images/projects/image_processor/02.webp',
   'Node
TypeScript
ExpressJs
Sharp
EJS
AlpineJs
Jasmine'),
  (4, 'Color Generator', 'Random color generator',
   'A playful random color generator, inspired by colorspark.app.',
   '#c26bd9', 'https://links.omareloui.com/colorgenerator?s=portfolio', 'https://links.omareloui.com/colorgenerator-gh?s=portfolio',
   '/images/projects/color_generator/01.webp
/images/projects/color_generator/02.webp',
   'JavaScript
Sass
Html
Netlify'),
  (5, 'Music Utils', 'Tools for a tidy music library',
   'Scripts that keep my music library tidy: organize files by metadata, fetch lyrics, and grab high-quality tracks. Ships as a CLI and an API with a Spotify userscript.',
   '#5b8def', '', 'https://links.omareloui.com/musicutils-gh?s=portfolio',
   '/images/projects/music_utils/01.webp',
   'Python
JavaScript'),
  (6, 'LemmeIn', 'Account manager that remembers how you signed in',
   'An account manager that remembers how you signed in — password or “Sign in with Google/Facebook” — not just the password.',
   '#e04848', '', 'https://links.omareloui.com/lemmein-gh?s=portfolio',
   '/images/projects/lemmein/01.webp',
   'Deno
TypeScript
MongoDB
JWT
Nuxt
Vue
Sass');

INSERT INTO tech_groups (pos, slug, title, blurb, items, visible) VALUES
  (1, 'languages', 'Languages', 'What I think in', 'Go
TypeScript
JavaScript
Python
Rust
Lua', 1),
  (2, 'backend', 'Back-End & APIs', 'Services, protocols and messaging', 'Node
Deno
NestJS
ExpressJs
Microservices
gRPC
Protobuf
RestAPI
GraphQL
RabbitMQ
JWT
LDAP
Sharp', 1),
  (3, 'data', 'Data & Search', 'Where things are stored and found', 'PostgreSQL
MySQL
MongoDB
ElasticSearch', 1),
  (4, 'frontend', 'Front-End', 'Frameworks, styling and the web platform', 'Angular
ReactJs
Vue
Nuxt
Astro
Lit
Htmx
AlpineJs
Html
Css
Sass
TailWindCss
SkeletonCss
PWA
ThreeJs
WebGL
P5Js
Pug
EJS
MJML
MarkDown', 1),
  (5, 'infra', 'Infra & DevOps', 'Shipping and running it', 'Docker
Ansible
Nginx
Traefik
RSyslog
AWS
DigitalOcean
Netlify
Heroku
Git
GitHub
GitLab', 1),
  (6, 'tooling', 'Build & Quality', 'Builds, packages and tests', 'Vite
Bazel
Makefile
NPM
PNPM
Jest
Jasmine
ESLint
Prettier', 1),
  (7, 'workspace', 'Workspace', 'My daily setup and design tools', 'Linux
Nix
Neovim
Vim
VSCode
Windows
Figma
Illustrator', 0),
  (8, 'ai', 'AI Tooling', 'Models I pair-program with', 'Claude Code
GitHub Copilot', 1);

INSERT INTO greetings (pos, text) VALUES
  (1, 'Hello'), (2, 'مرحبا'), (3, 'Hola'), (4, 'Hi there'), (5, 'أهلاً'), (6, '¿Qué tal?');

INSERT INTO hobbies (pos, title, body, tone, link_label, link_href) VALUES
  (1, 'Leatherwork', 'Wallets, card holders, straps — cut, stitched and burnished by hand. Slow work, and that''s the point.',
   '#b07a4a', '@odinleatherstore', 'https://links.omareloui.com/odin-ig?s=portfolio'),
  (2, 'Languages', 'Studied Spanish and English at Al-Alsun before code stole me. Arabic at home, English at work, Spanish when nobody''s listening.',
   '#2fa39a', '', ''),
  (3, 'Ricing Linux', 'NixOS with the whole machine in a flake, and a Neovim config I will never call finished.',
   '#5b8def', '', ''),
  (4, 'Music', 'Always something playing while I work. Mostly instrumental when I''m deep in it.',
   '#c26bd9', '', '');

INSERT INTO languages (pos, name, level, pct) VALUES
  (1, 'Arabic', 'Native', 100),
  (2, 'English', 'Fluent', 92),
  (3, 'Spanish', 'Conversational', 65);

INSERT INTO setup (pos, key, value) VALUES
  (1, 'os', 'NixOS'),
  (2, 'pkgs', 'Nix'),
  (3, 'editor', 'Neovim'),
  (4, 'shell', 'zsh'),
  (5, 'wm', 'Hyprland'),
  (6, 'design', 'Figma');

INSERT INTO routine (pos, time, what) VALUES
  (1, '07:30', 'Coffee, no screens'),
  (2, '09:00', 'Work — deep focus block'),
  (3, '13:00', 'Lunch + a walk'),
  (4, '18:00', 'Leather bench'),
  (5, '21:00', 'Side projects / dotfiles'),
  (6, '00:00', 'Sleep (aspirationally)');

INSERT INTO plans (pos, what, status) VALUES
  (1, 'Graduate from Al-Alsun', 'done'),
  (2, 'Switch careers into software', 'done'),
  (3, 'Senior engineer role', 'done'),
  (4, 'Fully declarative Nix setup', 'ongoing'),
  (5, 'Reopen the leather shop', 'ongoing'),
  (6, 'Get fluent in Spanish again', 'planned'),
  (7, 'Ship an open-source tool people use', 'planned');

INSERT INTO counters (pos, value, label, raw, suffix) VALUES
  (1, 2017, 'Wrote my first line of code', 1, ''),
  (2, 40, 'Leather pieces made', 0, '+'),
  (3, 3, 'Languages spoken', 0, ''),
  (4, 1200, 'Neovim config commits', 0, '+');

INSERT INTO guestbook (name, message, tone, created_at) VALUES
  ('Omar', 'First! Testing my own guestbook like a pro.', '#e8643c', '2026-12-18T00:00:00Z');
