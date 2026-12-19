-- Initial content, ported verbatim from the old src/data/*.ts files.
-- Runs once, only when the database is brand new (see migrate.go).
-- After that the database is the source of truth: edit content at /admin.

INSERT INTO settings (key, value) VALUES
  ('now_updated', '2026-12'),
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
  (1, '2026-10', '', 'Senior Associate Software Engineer', 'PwC', 'https://www.pwc.com', '', ''),
  (2, '2025-06', '2026-09', 'Sr. Security Full-Stack Software Engineer', 'Orange Cyberdefense', 'https://www.orangecyberdefense.com',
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
  (3, '2023-03', '2025-03', 'Back-End Developer', 'Arab African International Bank', 'https://aaib.com',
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
  (4, '2024-06', '2025-02', 'Full-Stack Software Engineer', 'What''s Cookin', 'https://whatscookin.us',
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
  (3, 'Spanish', 'Beginner', 25);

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
  (6, 'Get conversational in Spanish', 'planned'),
  (7, 'Ship an open-source tool people use', 'planned');

INSERT INTO counters (pos, value, label, raw, suffix) VALUES
  (1, 2017, 'Wrote my first line of code', 1, ''),
  (2, 40, 'Leather pieces made', 0, '+'),
  (3, 3, 'Languages spoken', 0, ''),
  (4, 1200, 'Neovim config commits', 0, '+');

INSERT INTO guestbook (name, message, tone, created_at) VALUES
  ('Omar', 'First! Testing my own guestbook like a pro.', '#e8643c', '2026-12-18T00:00:00Z');

-- Spanish and Egyptian Arabic versions of the content above, matched on the
-- English text.

UPDATE settings SET value_es = 'El Cairo', value_ar = 'القاهرة' WHERE key = 'city';
UPDATE settings SET value_es = 'Egipto', value_ar = 'مصر' WHERE key = 'country';
UPDATE settings SET value_es = 'Ingeniero de software asociado sénior', value_ar = 'مهندس سوفتوير سينيور أسوشيت' WHERE key = 'job_title';

UPDATE now_lines SET text_es = 'Adaptándome a mi nuevo puesto de Senior Associate SWE en', text_ar = 'لسه بتعوّد على شغلي الجديد كـ Senior Associate SWE في'
  WHERE text = 'Settling in as Senior Associate SWE at';
UPDATE now_lines SET text_es = 'Trasteando con mi configuración de Nix. Otra vez.', text_ar = 'بلعب في كونفيج الـ Nix بتاعي. تاني.'
  WHERE text = 'Tinkering with my Nix config. Again.';
UPDATE now_lines SET text_es = 'Una cartera de cuero a medio coser sobre el escritorio.', text_ar = 'محفظة جلد متخيّطة نصها على المكتب.'
  WHERE text = 'A leather wallet half-stitched on the desk.';

UPDATE work SET title_es = 'Ingeniero de software asociado sénior', title_ar = 'مهندس سوفتوير سينيور أسوشيت'
  WHERE title = 'Senior Associate Software Engineer';
UPDATE work SET title_es = 'Ingeniero de software full-stack sénior de seguridad', title_ar = 'مهندس سوفتوير فول ستاك سينيور (سيكيوريتي)',
  bullets_es = 'Automaticé el aprovisionamiento de infraestructura con Ansible y operé servicios en contenedores y PostgreSQL en producción.
Desarrollé integraciones en Python con sistemas de seguridad empresariales y búsquedas con ElasticSearch para afinar la detección de amenazas.
Modernicé aplicaciones heredadas en Angular y creé herramientas internas que hicieron más rápidos a mis compañeros.',
  bullets_ar = 'أتمتة تجهيز البنية التحتية بـ Ansible، وتشغيل سيرفسز في كونتينرز و PostgreSQL على البرودكشن.
بنيت إنتجريشنز بـ Python مع أنظمة سيكيوريتي للشركات، وسيرش بـ ElasticSearch عشان اكتشاف التهديدات يبقى أدق.
جدّدت أبلكيشنز Angular قديمة، وعملت أدوات داخلية خلّت زمايلي المطورين أسرع.'
  WHERE title = 'Sr. Security Full-Stack Software Engineer';
UPDATE work SET title_es = 'Desarrollador back-end', title_ar = 'مطوّر باك إند',
  bullets_es = 'Construí y mantuve sistemas distribuidos críticos en Go y NestJS (gRPC, RabbitMQ) para uso interno y público.
Creé herramientas y convenciones compartidas para que los equipos entregaran de forma consistente y se comunicaran mejor.
Ayudé a diseñar la arquitectura de un proyecto de plataforma clave.',
  bullets_ar = 'بنيت وصنت أنظمة موزّعة حساسة بـ Go و NestJS (gRPC, RabbitMQ) للاستخدام الداخلي والعام.
عملت أدوات وقواعد مشتركة عشان التيمز تسلّم بنفس الطريقة وتتواصل أحسن.
ساعدت في تصميم المعمارية بتاعة مشروع بلاتفورم كبير.'
  WHERE title = 'Back-End Developer';
UPDATE work SET title_es = 'Ingeniero de software full-stack', title_ar = 'مهندس سوفتوير فول ستاك',
  bullets_es = 'Diseñé y lancé funcionalidades de producto y optimicé consultas SQL para mejorar el rendimiento.
Construí modelos de datos seguros con ComposeDB y autenticación basada en DID.
Migré un pipeline de datos en Python a microservicios en tiempo real e hice más interactivo el front-end en React.',
  bullets_ar = 'صمّمت وطلّعت فيتشرز للبرودكت، وظبطت كويريز SQL عشان الأداء.
بنيت داتا موديلز آمنة بـ ComposeDB وأوثنتكيشن معتمد على DID.
نقلت داتا بايبلاين بـ Python لمايكروسيرفسز ريل تايم، وخلّيت الفرونت إند بتاع React تفاعلي أكتر.'
  WHERE title = 'Full-Stack Software Engineer';

UPDATE projects SET subtitle_es = 'Un anuario digital para mi promoción de la universidad', subtitle_ar = 'كتاب تخرّج ديجيتال لدفعتي في الكلية',
  description_es = 'Un anuario en línea privado para mi promoción de la universidad, para seguir en contacto mucho después de graduarnos. Solo para miembros, con autenticación.',
  description_ar = 'كتاب تخرّج أونلاين خاص بدفعتي في الكلية، عشان نفضل على تواصل بعد التخرّج بكتير. للأعضاء بس، وفيه أوثنتكيشن.'
  WHERE title = 'Alsun Yearbook';
UPDATE projects SET subtitle_es = 'Acortador de enlaces personal', subtitle_ar = 'مقصّر لينكات شخصي',
  description_es = 'Mi acortador de enlaces personal con seguimiento de clics: cada slug lo elijo yo.',
  description_ar = 'مقصّر اللينكات الشخصي بتاعي، بيتابع الكليكات — وكل slug أنا اللي بختاره.'
  WHERE title = 'Links';
UPDATE projects SET subtitle_es = 'API de procesamiento de imágenes con interfaz', subtitle_ar = 'API لمعالجة الصور وليها واجهة',
  description_es = 'Una API (con interfaz) para generar placeholders y redimensionar, filtrar y convertir imágenes. La hice durante la beca FWD; todavía la uso.',
  description_ar = 'API (وليها واجهة) بتعمل placeholders وبتغيّر مقاس الصور وتفلترها وتحوّلها. عملتها في منحة FWD، ولسه بستخدمها.'
  WHERE title = 'Image Processor';
UPDATE projects SET subtitle_es = 'Generador de colores aleatorios', subtitle_ar = 'مولّد ألوان عشوائي',
  description_es = 'Un generador de colores aleatorios divertido, inspirado en colorspark.app.',
  description_ar = 'مولّد ألوان عشوائي لطيف، مستوحى من colorspark.app.'
  WHERE title = 'Color Generator';
UPDATE projects SET subtitle_es = 'Herramientas para una biblioteca musical ordenada', subtitle_ar = 'أدوات عشان مكتبة المزيكا تفضل مترتّبة',
  description_es = 'Scripts que mantienen ordenada mi biblioteca de música: organizan archivos por metadatos, buscan letras y descargan pistas de alta calidad. Incluye una CLI y una API con un userscript para Spotify.',
  description_ar = 'سكريبتات بتخلّي مكتبة المزيكا بتاعتي مترتّبة: بتنظّم الملفات حسب الميتاداتا، بتجيب كلمات الأغاني، وبتنزّل تراكات بجودة عالية. فيها CLI و API مع userscript لـ Spotify.'
  WHERE title = 'Music Utils';
UPDATE projects SET subtitle_es = 'Gestor de cuentas que recuerda cómo iniciaste sesión', subtitle_ar = 'مدير حسابات فاكر إنت دخلت إزاي',
  description_es = 'Un gestor de cuentas que recuerda cómo iniciaste sesión —con contraseña o con “Iniciar sesión con Google/Facebook”—, no solo la contraseña.',
  description_ar = 'مدير حسابات بيفتكر إنت دخلت إزاي — بباسورد ولا بـ “Sign in with Google/Facebook” — مش الباسورد وبس.'
  WHERE title = 'LemmeIn';

UPDATE tech_groups SET title_es = 'Lenguajes', title_ar = 'لغات البرمجة', blurb_es = 'Con lo que pienso', blurb_ar = 'اللي بفكّر بيه' WHERE slug = 'languages';
UPDATE tech_groups SET title_es = 'Back-end y APIs', title_ar = 'الباك إند والـ APIs', blurb_es = 'Servicios, protocolos y mensajería', blurb_ar = 'سيرفسز وبروتوكولات وميسيجينج' WHERE slug = 'backend';
UPDATE tech_groups SET title_es = 'Datos y búsqueda', title_ar = 'الداتا والسيرش', blurb_es = 'Dónde se guardan y se encuentran las cosas', blurb_ar = 'الحاجات بتتخزّن وبتتلاقي فين' WHERE slug = 'data';
UPDATE tech_groups SET title_es = 'Front-end', title_ar = 'الفرونت إند', blurb_es = 'Frameworks, estilos y la plataforma web', blurb_ar = 'فريموركس وستايلينج والويب نفسه' WHERE slug = 'frontend';
UPDATE tech_groups SET title_es = 'Infra y DevOps', title_ar = 'الإنفرا والـ DevOps', blurb_es = 'Desplegarlo y mantenerlo en marcha', blurb_ar = 'تسليمه وتشغيله' WHERE slug = 'infra';
UPDATE tech_groups SET title_es = 'Build y calidad', title_ar = 'البيلد والجودة', blurb_es = 'Builds, paquetes y tests', blurb_ar = 'بيلدز وباكدجات وتستات' WHERE slug = 'tooling';
UPDATE tech_groups SET title_es = 'Espacio de trabajo', title_ar = 'مكان الشغل', blurb_es = 'Mi setup diario y herramientas de diseño', blurb_ar = 'السيت أب اليومي وأدوات التصميم' WHERE slug = 'workspace';
UPDATE tech_groups SET title_es = 'Herramientas de IA', title_ar = 'أدوات الذكاء الاصطناعي', blurb_es = 'Los modelos con los que programo en pareja', blurb_ar = 'الموديلز اللي ببرمج معاها' WHERE slug = 'ai';

UPDATE hobbies SET title_es = 'Trabajo en cuero', title_ar = 'شغل الجلد',
  body_es = 'Carteras, tarjeteros, correas: cortados, cosidos y bruñidos a mano. Trabajo lento, y de eso se trata.',
  body_ar = 'محافظ، وكارت هولدرز، وأحزمة — بتتقص وتتخيّط وتتلمّع بالإيد. شغل بطيء، وده المقصود.'
  WHERE title = 'Leatherwork';
UPDATE hobbies SET title_es = 'Idiomas', title_ar = 'اللغات',
  body_es = 'Estudié español e inglés en Al-Alsun antes de que el código me robara. Árabe en casa, inglés en el trabajo, español cuando nadie escucha.',
  body_ar = 'درست إسباني وإنجليزي في الألسن قبل ما البرمجة تخطفني. عربي في البيت، إنجليزي في الشغل، وإسباني لما محدش بيسمع.'
  WHERE title = 'Languages';
UPDATE hobbies SET title_es = 'Personalizar Linux', title_ar = 'تظبيط اللينكس',
  body_es = 'NixOS con toda la máquina en un flake, y una configuración de Neovim que nunca daré por terminada.',
  body_ar = 'NixOS والجهاز كله في flake واحد، وكونفيج Neovim عمري ما هقول إنه خلص.'
  WHERE title = 'Ricing Linux';
UPDATE hobbies SET title_es = 'Música', title_ar = 'المزيكا',
  body_es = 'Siempre hay algo sonando mientras trabajo. Casi siempre instrumental cuando estoy concentrado.',
  body_ar = 'دايماً في حاجة شغالة وأنا بشتغل. غالباً مزيكا من غير كلام لما أكون مركّز أوي.'
  WHERE title = 'Music';

UPDATE languages SET name_es = 'Árabe', name_ar = 'عربي', level_es = 'Nativo', level_ar = 'لغتي الأم' WHERE name = 'Arabic';
UPDATE languages SET name_es = 'Inglés', name_ar = 'إنجليزي', level_es = 'Fluido', level_ar = 'بطلاقة' WHERE name = 'English';
UPDATE languages SET name_es = 'Español', name_ar = 'إسباني', level_es = 'Principiante', level_ar = 'مبتدئ' WHERE name = 'Spanish';

UPDATE routine SET what_es = 'Café, sin pantallas', what_ar = 'قهوة، من غير شاشات' WHERE what = 'Coffee, no screens';
UPDATE routine SET what_es = 'Trabajo: bloque de concentración profunda', what_ar = 'شغل — وقت تركيز عميق' WHERE what = 'Work — deep focus block';
UPDATE routine SET what_es = 'Almuerzo + un paseo', what_ar = 'غدا + تمشية' WHERE what = 'Lunch + a walk';
UPDATE routine SET what_es = 'Banco de cuero', what_ar = 'ترابيزة الجلد' WHERE what = 'Leather bench';
UPDATE routine SET what_es = 'Proyectos personales / dotfiles', what_ar = 'مشاريع جانبية / dotfiles' WHERE what = 'Side projects / dotfiles';
UPDATE routine SET what_es = 'Dormir (en teoría)', what_ar = 'نوم (نظرياً)' WHERE what = 'Sleep (aspirationally)';

UPDATE plans SET what_es = 'Graduarme en Al-Alsun', what_ar = 'أتخرّج من الألسن' WHERE what = 'Graduate from Al-Alsun';
UPDATE plans SET what_es = 'Cambiar de carrera al software', what_ar = 'أغيّر مجالي للسوفتوير' WHERE what = 'Switch careers into software';
UPDATE plans SET what_es = 'Puesto de ingeniero sénior', what_ar = 'أوصل لمهندس سينيور' WHERE what = 'Senior engineer role';
UPDATE plans SET what_es = 'Setup de Nix totalmente declarativo', what_ar = 'سيت أب Nix declarative بالكامل' WHERE what = 'Fully declarative Nix setup';
UPDATE plans SET what_es = 'Reabrir la tienda de cuero', what_ar = 'أفتح محل الجلد تاني' WHERE what = 'Reopen the leather shop';
UPDATE plans SET what_es = 'Poder conversar en español', what_ar = 'أعرف أدردش بالإسباني' WHERE what = 'Get conversational in Spanish';
UPDATE plans SET what_es = 'Lanzar una herramienta open source que la gente use', what_ar = 'أطلّع أداة أوبن سورس الناس تستخدمها' WHERE what = 'Ship an open-source tool people use';

UPDATE counters SET label_es = 'Escribí mi primera línea de código', label_ar = 'كتبت أول سطر كود' WHERE label = 'Wrote my first line of code';
UPDATE counters SET label_es = 'Piezas de cuero hechas', label_ar = 'حتة جلد عملتها' WHERE label = 'Leather pieces made';
UPDATE counters SET label_es = 'Idiomas que hablo', label_ar = 'لغات بتكلّمها' WHERE label = 'Languages spoken';
UPDATE counters SET label_es = 'Commits en mi config de Neovim', label_ar = 'كوميت في كونفيج Neovim' WHERE label = 'Neovim config commits';
