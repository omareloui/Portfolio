package i18n

import "sort"

// Text is one piece of site copy in every language.
//
// Values may use a tiny inline syntax (rendered by view.inline):
//
//	[label](/path or https://url)  link; /paths get the language prefix
//	~~text~~                       scribbled-out text
//	*text*                         highlighted (accent) text
//	_text_                         emphasis
//
// and {placeholders} filled in by the code that uses the key.
type Text struct {
	Note       string // shown in the admin
	EN, ES, AR string
}

// Get returns the default for l, falling back to English.
func (t Text) Get(l Lang) string { return Pick(l, t.EN, t.ES, t.AR) }

// Defaults is the built-in copy. Every key is inserted into the ui_text table
// on startup (INSERT OR IGNORE), so the admin can edit it; the DB value wins.
var Defaults = map[string]Text{
	// ---- site / SEO ----
	"site.title": {Note: "Default <title> (home page)",
		EN: "Omar Eloui | Senior Software Engineer",
		ES: "Omar Eloui | Ingeniero de software sénior",
		AR: "Omar Eloui | مهندس سوفتوير سينيور"},
	"site.description": {Note: "Default meta description (home page)",
		EN: "Omar Eloui — senior software engineer focused on backend, distributed systems and security tooling. Explore my experience, projects and the tech I work with.",
		ES: "Omar Eloui — ingeniero de software sénior centrado en backend, sistemas distribuidos y herramientas de seguridad. Conoce mi experiencia, mis proyectos y la tecnología con la que trabajo.",
		AR: "Omar Eloui — مهندس سوفتوير سينيور شغله على الباك إند والأنظمة الموزّعة وأدوات السيكيوريتي. اتفرّج على خبرتي ومشاريعي والتكنولوجي اللي بشتغل بيها."},
	"site.og_image_alt": {Note: "Alt text of the social preview image",
		EN: "Omar Eloui — Senior Software Engineer",
		ES: "Omar Eloui — Ingeniero de software sénior",
		AR: "Omar Eloui — مهندس سوفتوير سينيور"},
	"site.og_site_name": {Note: "og:site_name",
		EN: "Omar Eloui Portfolio",
		ES: "Portafolio de Omar Eloui",
		AR: "بورتفوليو Omar Eloui"},
	"site.name": {Note: "Your name as shown in the hero, footer and badges",
		EN: "Omar Eloui", ES: "Omar Eloui", AR: "Omar Eloui"},
	"personal.title": {Note: "<title> of /personal",
		EN: "Off the clock | Omar Eloui",
		ES: "Fuera del trabajo | Omar Eloui",
		AR: "بعد الشغل | Omar Eloui"},
	"personal.description": {Note: "Meta description of /personal",
		EN: "The personal side of Omar Eloui: leatherwork, languages, NixOS and Neovim, and what he's working toward.",
		ES: "El lado personal de Omar Eloui: trabajo en cuero, idiomas, NixOS y Neovim, y las metas en las que está trabajando.",
		AR: "الجانب الشخصي من Omar Eloui: شغل الجلد، اللغات، NixOS و Neovim، والحاجات اللي بيشتغل عشان يوصلها."},
	"guestbook.title": {Note: "<title> of /guestbook",
		EN: "Guestbook | Omar Eloui",
		ES: "Libro de visitas | Omar Eloui",
		AR: "دفتر الزوار | Omar Eloui"},
	"guestbook.description": {Note: "Meta description of /guestbook",
		EN: "Leave a note on Omar Eloui's guestbook — say hi, share a tip, or just prove you were here.",
		ES: "Deja una nota en el libro de visitas de Omar Eloui: saluda, comparte un consejo o simplemente demuestra que pasaste por aquí.",
		AR: "سيب رسالة في دفتر زوار Omar Eloui — قول أهلاً، شارك نصيحة، أو بس أثبت إنك عدّيت من هنا."},
	"notfound.title": {Note: "<title> of the 404 page",
		EN: "Page not found | Omar Eloui",
		ES: "Página no encontrada | Omar Eloui",
		AR: "الصفحة مش موجودة | Omar Eloui"},

	// ---- chrome ----
	"nav.skip":           {EN: "Skip to content", ES: "Saltar al contenido", AR: "روح للمحتوى"},
	"nav.aria":           {Note: "Screen-reader label of the main nav", EN: "Main", ES: "Principal", AR: "الرئيسية"},
	"nav.home_aria":      {Note: "Screen-reader label of the logo link", EN: "Omar Eloui, home", ES: "Omar Eloui, inicio", AR: "Omar Eloui، الصفحة الرئيسية"},
	"nav.pro":            {Note: "Mode switch, wide screens", EN: "Professional", ES: "Profesional", AR: "الشغل"},
	"nav.pro_short":      {Note: "Mode switch, narrow screens", EN: "Pro", ES: "Pro", AR: "الشغل"},
	"nav.personal":       {Note: "Mode switch, wide screens", EN: "Personal", ES: "Personal", AR: "الشخصي"},
	"nav.personal_short": {Note: "Mode switch, narrow screens", EN: "Personal", ES: "Personal", AR: "الشخصي"},
	"nav.guestbook":      {EN: "Guestbook", ES: "Visitas", AR: "دفتر الزوار"},
	"nav.resume":         {EN: "Resume", ES: "CV", AR: "السي في"},
	"nav.lang_aria":      {Note: "Screen-reader label of the language switcher", EN: "Language", ES: "Idioma", AR: "اللغة"},
	"nav.scroll_top":     {EN: "Scroll to top", ES: "Volver arriba", AR: "اطلع لفوق"},
	"footer.aria":        {EN: "Footer", ES: "Pie de página", AR: "الفوتر"},
	"footer.source":      {EN: "Source", ES: "Código", AR: "الكود"},
	"footer.privacy":     {EN: "Privacy", ES: "Privacidad", AR: "الخصوصية"},

	// ---- cookie consent banner ----
	"consent.aria": {Note: "Screen-reader name of the cookie banner",
		EN: "Cookie consent", ES: "Consentimiento de cookies", AR: "الموافقة على الكوكيز"},
	"consent.text": {Note: "[label](/path) = link",
		EN: "I count visits with my own analytics, no third parties. May I set one cookie to tell new visitors from returning ones? [Details](/privacy)",
		ES: "Cuento las visitas con mi propia analítica, sin terceros. ¿Puedo guardar una cookie para distinguir visitantes nuevos de los que vuelven? [Detalles](/privacy)",
		AR: "بعدّ الزيارات بأناليتكس بتاعتي، من غير أي طرف تالت. ينفع أحط كوكي واحدة عشان أفرّق بين الزوار الجداد واللي راجعين؟ [التفاصيل](/privacy)"},
	"consent.accept":  {EN: "Accept", ES: "Aceptar", AR: "موافق"},
	"consent.decline": {EN: "Decline", ES: "Rechazar", AR: "لأ، شكراً"},

	// ---- privacy ----
	"privacy.title": {Note: "<title> of /privacy",
		EN: "Privacy | Omar Eloui",
		ES: "Privacidad | Omar Eloui",
		AR: "الخصوصية | Omar Eloui"},
	"privacy.description": {Note: "Meta description of /privacy",
		EN: "What this site records about visits, why, and for how long.",
		ES: "Qué registra este sitio sobre las visitas, por qué y durante cuánto tiempo.",
		AR: "الموقع ده بيسجّل إيه عن الزيارات، وليه، ولحد إمتى."},
	"pv.heading": {EN: "Privacy", ES: "Privacidad", AR: "الخصوصية"},
	"pv.lead": {Note: "*x* = highlighted",
		EN: "This site counts visits with its own small analytics. *No Google Analytics, no ads, no third-party trackers*, and nothing is sold or shared.",
		ES: "Este sitio cuenta las visitas con su propia analítica sencilla. *Sin Google Analytics, sin anuncios ni rastreadores de terceros*, y no se vende ni se comparte nada.",
		AR: "الموقع ده بيعدّ الزيارات بأناليتكس صغيرة بتاعته هو. *من غير Google Analytics، ولا إعلانات، ولا تراكرز من برّه*، ومفيش حاجة بتتباع أو بتتشارك."},
	"pv.collect_h": {EN: "What is recorded", ES: "Qué se registra", AR: "إيه اللي بيتسجّل"},
	"pv.collect": {Note: "One item per line",
		EN: "The page you open and the site that linked you here (its domain only)\nYour browser, operating system and device type\nAn approximate location (country and city) looked up from your IP address; the IP itself is never stored\nLinks to other sites you click, resume downloads, and guestbook notes and hearts",
		ES: "La página que abres y el sitio que te enlazó (solo su dominio)\nTu navegador, sistema operativo y tipo de dispositivo\nUna ubicación aproximada (país y ciudad) obtenida de tu dirección IP; la IP nunca se guarda\nLos enlaces a otros sitios en los que haces clic, las descargas del currículum y las notas y corazones del libro de visitas",
		AR: "الصفحة اللي بتفتحها والموقع اللي جابك هنا (الدومين بس)\nالبراوزر والسيستم ونوع الجهاز\nمكان تقريبي (البلد والمدينة) بيتعرف من الـ IP بتاعك؛ الـ IP نفسه عمره ما بيتحفظ\nاللينكات اللي بتدوس عليها لمواقع تانية، وتحميل السي ڤي، ورسايل وقلوب دفتر الزوار"},
	"pv.cookies_h": {EN: "Cookies", ES: "Cookies", AR: "الكوكيز"},
	"pv.cookies": {
		EN: "Only if you accept cookies, one first-party cookie (vid) holds a random ID so a returning visit isn't counted as a new visitor. It is never shared with anyone and expires after about 13 months. Until you choose, visits are counted without any cookie. A second cookie (consent) remembers your choice, and hearting a guestbook note sets another (gbv) so you can take the heart back.",
		ES: "Solo si aceptas las cookies, una cookie propia (vid) guarda un ID aleatorio para que una visita repetida no cuente como un visitante nuevo. Nunca se comparte con nadie y caduca a los 13 meses aproximadamente. Hasta que elijas, las visitas se cuentan sin ninguna cookie. Otra cookie (consent) recuerda tu elección, y dar un corazón a una nota del libro de visitas crea otra (gbv) para que puedas quitarlo.",
		AR: "بس لو وافقت على الكوكيز، فيه كوكي واحدة من الموقع نفسه (vid) فيها ID عشوائي عشان لو رجعت تاني متتحسبش زائر جديد. مش بتتشارك مع حد، وبتنتهي بعد حوالي ١٣ شهر. لحد ما تختار، الزيارات بتتعدّ من غير أي كوكي. فيه كوكي تانية (consent) بتفتكر اختيارك، ولو عملت قلب على رسالة في دفتر الزوار بتتعمل كوكي (gbv) عشان تقدر تشيل القلب."},
	"pv.keep_h": {EN: "How long it's kept", ES: "Cuánto tiempo se guarda", AR: "بيتحفظ لحد إمتى"},
	"pv.keep": {
		EN: "Individual visits are deleted after 90 days; only daily totals are kept after that. Guestbook notes are public until removed; for spam limits, the IP of whoever signs is kept as a one-way keyed hash.",
		ES: "Las visitas individuales se borran a los 90 días; después solo se guardan los totales diarios. Las notas del libro de visitas son públicas hasta que se eliminan; para limitar el spam, la IP de quien firma se guarda como un hash irreversible.",
		AR: "الزيارات الفردية بتتمسح بعد ٩٠ يوم؛ وبعدها بيفضل بس إجمالي كل يوم. رسايل دفتر الزوار بتفضل ظاهرة لحد ما تتشال؛ وعشان نحدّ من السبام، الـ IP بتاع اللي بيكتب بيتحفظ كهاش مش بيرجع."},
	"pv.optout_h": {EN: "Opting out", ES: "Excluirte", AR: "لو مش عايز تتحسب"},
	"pv.optout": {
		EN: "Decline cookies, or turn on Global Privacy Control or Do Not Track in your browser, and none of your visits are recorded at all.",
		ES: "Rechaza las cookies, o activa Global Privacy Control o Do Not Track en tu navegador, y no se registrará ninguna de tus visitas.",
		AR: "ارفض الكوكيز، أو شغّل Global Privacy Control أو Do Not Track في البراوزر، ومفيش ولا زيارة ليك هتتسجّل خالص."},
	"pv.change": {EN: "Change my cookie choice", ES: "Cambiar mi elección de cookies", AR: "غيّر اختياري للكوكيز"},
	"pv.contact": {Note: "[label](/path) = link",
		EN: "Questions, or want your data removed? [Get in touch](/#contact).",
		ES: "¿Preguntas, o quieres que se borren tus datos? [Escríbeme](/#contact).",
		AR: "عندك سؤال، أو عايز بياناتك تتمسح؟ [كلّمني](/#contact)."},
	"pv.geo": {Note: "Credit required by the DB-IP licence",
		EN: "IP geolocation by [DB-IP](https://db-ip.com).",
		ES: "Geolocalización IP por [DB-IP](https://db-ip.com).",
		AR: "تحديد المكان من الـ IP عن طريق [DB-IP](https://db-ip.com)."},
	"gallery.prev":       {EN: "previous image", ES: "imagen anterior", AR: "الصورة اللي قبل"},
	"gallery.next":       {EN: "next image", ES: "imagen siguiente", AR: "الصورة اللي بعد"},
	"gallery.close":      {EN: "close gallery", ES: "cerrar galería", AR: "اقفل الجاليري"},
	"gallery.img_alt":    {EN: "a preview image of one of my projects", ES: "una vista previa de uno de mis proyectos", AR: "صورة من مشروع من مشاريعي"},

	// ---- card labels (shown as /label) ----
	"label.hello":       {EN: "hello", ES: "hola", AR: "أهلاً"},
	"label.me":          {EN: "me", ES: "yo", AR: "أنا"},
	"label.now":         {EN: "now", ES: "ahora", AR: "دلوقتي"},
	"label.time":        {EN: "local time", ES: "hora local", AR: "الساعة كام"},
	"label.resume":      {EN: "resume", ES: "cv", AR: "السي-في"},
	"label.experience":  {EN: "experience", ES: "experiencia", AR: "الخبرة"},
	"label.projects":    {Note: "Heading before the project cards", EN: "side-projects", ES: "proyectos", AR: "مشاريع-جانبية"},
	"label.stack":       {EN: "stack", ES: "stack", AR: "الأدوات"},
	"label.contact":     {EN: "contact", ES: "contacto", AR: "تواصل"},
	"label.offclock":    {EN: "off the clock", ES: "fuera del trabajo", AR: "بعد الشغل"},
	"label.guestbook":   {Note: "Card label on the home page and /guestbook", EN: "guestbook", ES: "visitas", AR: "دفتر-الزوار"},
	"label.paint":       {EN: "paint it", ES: "píntalo", AR: "لوّنها"},
	"label.personal":    {EN: "personal", ES: "personal", AR: "شخصي"},
	"label.setup":       {EN: "setup", ES: "setup", AR: "السيت-أب"},
	"label.languages":   {EN: "languages", ES: "idiomas", AR: "اللغات"},
	"label.routine":     {EN: "daily routine", ES: "rutina diaria", AR: "يومي"},
	"label.plans":       {EN: "plans", ES: "planes", AR: "خطط"},
	"label.guestbook_p": {Note: "Guestbook card label on /personal", EN: "guestbook", ES: "visitas", AR: "دفتر-الزوار"},
	"label.tinker":      {EN: "tinkering", ES: "cacharreo", AR: "تفنيص"},
	"label.shelf":       {EN: "shelf", ES: "estante", AR: "الرف"},

	// ---- home ----
	"home.tag": {Note: "Hero tagline. ~~x~~ = scribbled out",
		EN: "Senior software engineer who builds ~~shiny demos~~ reliable backends.",
		ES: "Ingeniero de software sénior que construye ~~demos vistosas~~ backends confiables.",
		AR: "مهندس سوفتوير سينيور بيبني ~~ديموهات بتلمع~~ باك إند يعتمد عليه."},
	"home.bio": {Note: "Hero bio. [label](url) = link; links to /personal disappear when the personal page is hidden",
		EN: "I like the backend side of things — distributed systems, security tooling, and the developer experience that ties it all together. Currently at [PwC](https://www.pwc.com), previously [Orange Cyberdefense](https://www.orangecyberdefense.com) and a bank's worth of Go microservices. I started out studying languages, fell for code in 2017, and never left. Off the clock I [stitch leather and rice Linux](/personal).",
		ES: "Me gusta el lado backend de las cosas: sistemas distribuidos, herramientas de seguridad y la experiencia de desarrollo que lo une todo. Ahora estoy en [PwC](https://www.pwc.com); antes, en [Orange Cyberdefense](https://www.orangecyberdefense.com) y en un banco lleno de microservicios en Go. Empecé estudiando idiomas, me enamoré del código en 2017 y nunca me fui. Fuera del trabajo [coso cuero y personalizo Linux](/personal).",
		AR: "بحب ناحية الباك إند — الأنظمة الموزّعة، أدوات السيكيوريتي، وتجربة المطوّر اللي بتربط ده كله ببعضه. شغال دلوقتي في [PwC](https://www.pwc.com)، وقبلها في [Orange Cyberdefense](https://www.orangecyberdefense.com) وبنك مليان مايكروسيرفسز بـ Go. بدأت بدراسة اللغات، وحبيت البرمجة في 2017 وماسبتهاش من ساعتها. وبعد الشغل [بخيّط جلد وبظبّط اللينكس بتاعي](/personal)."},
	"home.cta":       {EN: "Get in touch", ES: "Hablemos", AR: "كلّمني"},
	"home.photo_alt": {EN: "Portrait of Omar Eloui", ES: "Retrato de Omar Eloui", AR: "صورة Omar Eloui"},
	"now.updated":    {Note: "{date} = the “Now” updated setting", EN: "Updated {date}", ES: "Actualizado: {date}", AR: "آخر تحديث {date}"},
	"clock.in":       {Note: "{city} = the City setting", EN: "In {city}", ES: "En {city}", AR: "في {city}"},
	"clock.you":      {EN: "Where you are", ES: "Donde estás tú", AR: "عندك"},
	"clock.same":     {EN: "Same time as you", ES: "La misma hora que tú", AR: "نفس الوقت اللي عندك"},
	"clock.ahead":    {Note: "{d} = e.g. 2h", EN: "{d} ahead of you", ES: "{d} por delante de ti", AR: "سابقك بـ {d}"},
	"clock.behind":   {Note: "{d} = e.g. 2h", EN: "{d} behind you", ES: "{d} por detrás de ti", AR: "وراك بـ {d}"},
	"clock.hours":    {Note: "{n} = number of hours", EN: "{n}h", ES: "{n} h", AR: "{n} ساعة"},
	"resume.big":     {EN: "Two pages.", ES: "Dos páginas.", AR: "صفحتين."},
	"resume.muted":   {EN: "No fluff.", ES: "Sin relleno.", AR: "من غير حشو."},
	"resume.download": {Note: "Button when the PDF size is unknown",
		EN: "Download PDF", ES: "Descargar PDF", AR: "نزّل الـ PDF"},
	"resume.download_size": {Note: "{kb} = size in KB",
		EN: "Download PDF · {kb} KB", ES: "Descargar PDF · {kb} KB", AR: "نزّل الـ PDF · {kb} كيلوبايت"},
	"work.heading":   {EN: "Where I've worked", ES: "Dónde he trabajado", AR: "اشتغلت فين"},
	"work.aria":      {EN: "Work experience", ES: "Experiencia laboral", AR: "خبرة الشغل"},
	"work.present":   {Note: "End date of the current role", EN: "now", ES: "hoy", AR: "لحد دلوقتي"},
	"work.current":   {Note: "Tooltip of the live dot", EN: "Current role", ES: "Puesto actual", AR: "الشغل الحالي"},
	"work.fresh":     {Note: "Shown when a role has no bullets", EN: "Just started — ask me again in a few months.", ES: "Acabo de empezar: pregúntame otra vez en unos meses.", AR: "لسه مبتدي — اسألني تاني كمان كام شهر."},
	"work.tech_aria": {EN: "Technologies used", ES: "Tecnologías usadas", AR: "التكنولوجي المستخدمة"},
	"project.shots":  {Note: "{title}, {n}", EN: "Open {title} screenshots ({n})", ES: "Ver capturas de {title} ({n})", AR: "افتح صور {title} ({n})"},
	"project.live":   {EN: "Live", ES: "En vivo", AR: "شوفه لايف"},
	"project.source": {EN: "Source", ES: "Código", AR: "الكود"},
	"stack.heading":  {EN: "Tools I reach for", ES: "Herramientas que uso", AR: "الأدوات اللي بستخدمها"},
	"stack.aria":     {EN: "Tech stack", ES: "Stack tecnológico", AR: "التكنولوجي اللي بستخدمها"},
	"contact.aria":   {EN: "Contact", ES: "Contacto", AR: "تواصل"},
	"contact.dots":   {Note: "Dot-matrix word on the contact card (short, Latin letters render best)", EN: "HELLO", ES: "HOLA", AR: "HELLO"},
	"contact.title":  {EN: "Let's build something together.", ES: "Construyamos algo juntos.", AR: "يلا نبني حاجة سوا."},
	"contact.lead":   {EN: "Got a role, a project, or a question? My inbox is open.", ES: "¿Tienes un puesto, un proyecto o una pregunta? Mi bandeja está abierta.", AR: "عندك شغل، مشروع، أو سؤال؟ الإيميل مفتوح."},
	"contact.copy":   {EN: "Copy", ES: "Copiar", AR: "انسخ"},
	"contact.copied": {EN: "Copied ✓", ES: "Copiado ✓", AR: "اتنسخ ✓"},
	"contact.failed": {EN: "Couldn't copy", ES: "No se pudo copiar", AR: "مقدرتش أنسخ"},
	"offclock.title": {Note: "*x* = accent color", EN: "Leather, languages & *NixOS*", ES: "Cuero, idiomas y *NixOS*", AR: "جلد، ولغات، و *NixOS*"},
	"offclock.body":  {EN: "The personal side: hobbies, my setup, what I'm working toward.", ES: "El lado personal: hobbies, mi setup y lo que persigo.", AR: "الجانب الشخصي: هواياتي، السيت أب بتاعي، والحاجات اللي بشتغل عشانها."},
	"gbcard.title":   {EN: "Sign the guestbook", ES: "Firma el libro de visitas", AR: "اكتب في دفتر الزوار"},
	"gbcard.body":    {EN: "Leave a note. I read every one.", ES: "Deja una nota. Las leo todas.", AR: "سيب رسالة. بقرا كل واحدة."},
	"picker.note":    {EN: "Pick an accent:", ES: "Elige un color:", AR: "اختار لون:"},
	"picker.aria":    {EN: "Accent color", ES: "Color de acento", AR: "لون الموقع"},
	"accent.ember":   {EN: "Ember", ES: "Brasa", AR: "جمر"},
	"accent.leather": {EN: "Leather", ES: "Cuero", AR: "جلد"},
	"accent.nile":    {EN: "Nile", ES: "Nilo", AR: "نيل"},
	"accent.sand":    {EN: "Sand", ES: "Arena", AR: "رملي"},
	"accent.brick":   {EN: "Brick", ES: "Ladrillo", AR: "طوبي"},

	// ---- personal ----
	"personal.kicker": {EN: "Hello again?", ES: "¿Hola otra vez?", AR: "أهلاً تاني؟"},
	"personal.heading": {Note: "*x* = highlighted name",
		EN: "Off the clock, I'm just *Omar*.",
		ES: "Fuera del trabajo, solo soy *Omar*.",
		AR: "بعد الشغل، أنا بس *عمر*."},
	"personal.lead": {
		EN: "This is the side of me that doesn't fit on a resume: things I make with my hands, languages I collect, and a Linux setup I keep tweaking.",
		ES: "Este es el lado mío que no cabe en un CV: cosas que hago con las manos, idiomas que colecciono y un setup de Linux que no paro de ajustar.",
		AR: "ده الجانب اللي مايتكتبش في السي في: حاجات بعملها بإيدي، لغات بجمّعها، وسيت أب لينكس مابطّلش أظبّط فيه."},
	"plans.heading":     {EN: "Things I'm working toward", ES: "Metas en las que trabajo", AR: "حاجات بشتغل عشان أوصلها"},
	"plan.done":         {EN: "Done", ES: "Hecho", AR: "خلصت"},
	"plan.ongoing":      {EN: "Ongoing", ES: "En curso", AR: "شغال فيها"},
	"plan.planned":      {EN: "Planned", ES: "Pendiente", AR: "في الخطة"},
	"personal.gb_title": {EN: "You made it this far. Sign the guestbook?", ES: "Llegaste hasta aquí. ¿Firmas el libro de visitas?", AR: "وصلت لحد هنا. تكتب في دفتر الزوار؟"},
	"tinker.title":      {Note: "*x* = accent color", EN: "Tinkering with my *Voyager*", ES: "Cacharreando con mi *Voyager*", AR: "بفنّص في الـ *Voyager*"},
	"tinker.body": {
		EN: "A split, low-profile keyboard running Magic Sturdy, a layout I keep re-tuning. Same itch as the NixOS config, just with switches.",
		ES: "Un teclado partido y de perfil bajo con Magic Sturdy, una distribución que no paro de reajustar. La misma manía que con la configuración de NixOS, pero con switches.",
		AR: "كيبورد سبليت لو-بروفايل على ليّاوت Magic Sturdy، ومابطّلش أعدّل فيه. نفس هوس كونفيج الـ NixOS، بس بسويتشات."},
	"tinker.link":      {EN: "My Voyager config", ES: "Mi configuración del Voyager", AR: "كونفيج الـ Voyager بتاعي"},
	"keymap.name":      {Note: "Caption of the keyboard preview", EN: "Magic Sturdy · home row mods", ES: "Magic Sturdy · home row mods", AR: "Magic Sturdy · home row mods"},
	"keymap.aria":      {EN: "My Voyager keyboard layout: Magic Sturdy with home row mods", ES: "La distribución de mi teclado Voyager: Magic Sturdy con home row mods", AR: "ليّاوت كيبورد الـ Voyager بتاعي: Magic Sturdy مع home row mods"},
	"keymap.hrm":       {Note: "Legend: underlined keys", EN: "tap letter, hold modifier", ES: "toque: letra, mantener: modificador", AR: "دوسة = حرف، ضغطة طويلة = مودِفاير"},
	"keymap.magic":     {Note: "Legend: the ★ key", EN: "magic key", ES: "tecla mágica", AR: "الزرار السحري"},
	"keymap.repeat":    {Note: "Legend: the ↻ key", EN: "repeat key", ES: "repetir", AR: "زرار التكرار"},
	"tinker.shots":     {Note: "{n} = number of photos", EN: "Open tinkering photos ({n})", ES: "Ver fotos de cacharreo ({n})", AR: "افتح صور التفنيص ({n})"},
	"hobby.shots":      {Note: "{title}, {n}", EN: "Open {title} photos ({n})", ES: "Ver fotos de {title} ({n})", AR: "افتح صور {title} ({n})"},
	"photo.soon":       {Note: "Placeholder where a photo will go", EN: "photo soon", ES: "foto pronto", AR: "الصورة جاية"},
	"shelf.heading":    {EN: "Things I keep coming back to", ES: "Cosas a las que siempre vuelvo", AR: "حاجات دايماً برجعلها"},
	"shelf.aria":       {EN: "Favourite movies, games and books", ES: "Películas, juegos y libros favoritos", AR: "أفلام وألعاب وكتب بحبها"},
	"shelf.movie":      {Note: "Shelf tab", EN: "Movies", ES: "Películas", AR: "أفلام"},
	"shelf.game":       {Note: "Shelf tab", EN: "Games", ES: "Juegos", AR: "ألعاب"},
	"shelf.book":       {Note: "Shelf tab", EN: "Books", ES: "Libros", AR: "كتب"},
	"shelf.empty":      {Note: "Shelf tab with no items yet", EN: "Still picking these. Check back soon.", ES: "Todavía los estoy eligiendo. Vuelve pronto.", AR: "لسه بختارهم. ارجع قريب."},
	"personal.gb_body": {EN: "Say hi, leave a tip, tell me which Neovim plugin I'm missing.", ES: "Saluda, deja un consejo, dime qué plugin de Neovim me falta.", AR: "قول أهلاً، سيب نصيحة، أو قولّي أنهي بلجن Neovim ناقصني."},

	// ---- guestbook ----
	"gb.heading": {EN: "Leave a note", ES: "Deja una nota", AR: "سيب رسالة"},
	"gb.lead": {
		EN: "Old-school web, old-school guestbook. Say hi, share a tip, or just prove you were here. Notes go up right away, and you can leave a ♥ on the ones you like.",
		ES: "Web de la vieja escuela, libro de visitas de la vieja escuela. Saluda, comparte un consejo o simplemente demuestra que pasaste por aquí. Las notas se publican al momento y puedes dejar un ♥ en las que te gusten.",
		AR: "ويب قديم، ودفتر زوار قديم. قول أهلاً، شارك نصيحة، أو بس أثبت إنك عدّيت من هنا. الرسايل بتتنشر على طول، وتقدر تحط ♥ على اللي تعجبك."},
	"gb.name":         {EN: "Name", ES: "Nombre", AR: "الاسم"},
	"gb.name_ph":      {EN: "How should I call you?", ES: "¿Cómo te llamo?", AR: "أناديك بإيه؟"},
	"gb.message":      {EN: "Message", ES: "Mensaje", AR: "الرسالة"},
	"gb.message_ph":   {EN: "Say something nice (or at least funny)", ES: "Di algo bonito (o al menos gracioso)", AR: "قول حاجة حلوة (أو على الأقل تضحّك)"},
	"gb.honeypot":     {Note: "Hidden spam trap label", EN: "Leave this empty", ES: "Deja esto vacío", AR: "سيب دي فاضية"},
	"gb.submit":       {EN: "✎ Pin it up", ES: "✎ Clávala", AR: "✎ علّقها"},
	"gb.chars_left":   {Note: "{n} = characters left", EN: "{n} left", ES: "quedan {n}", AR: "فاضل {n}"},
	"gb.empty":        {EN: "No notes yet. Be the first!", ES: "Aún no hay notas. ¡Sé el primero!", AR: "مفيش رسايل لسه. خليك أول واحد!"},
	"gb.entries_aria": {Note: "{n} = count", EN: "{n} guestbook entries", ES: "{n} notas en el libro de visitas", AR: "{n} رسالة في دفتر الزوار"},
	"gb.signed":       {EN: "Pinned! Thanks for stopping by ♥", ES: "¡Clavada! Gracias por pasar ♥", AR: "اتعلّقت! شكراً إنك عدّيت ♥"},
	"gb.like":         {Note: "{n} = hearts", EN: "Like this note ({n} hearts)", ES: "Me gusta esta nota ({n} corazones)", AR: "عجبتني الرسالة دي ({n} قلب)"},
	"gb.unlike":       {Note: "{n} = hearts", EN: "Unlike this note ({n} hearts)", ES: "Ya no me gusta esta nota ({n} corazones)", AR: "شيل القلب من الرسالة دي ({n} قلب)"},
	"gb.owner_title":  {EN: "Omar liked this", ES: "A Omar le gustó", AR: "عمر حبّها"},
	"gb.owner_name":   {Note: "Badge next to the owner's heart", EN: "Omar", ES: "Omar", AR: "عمر"},
	"gb.err_form":     {EN: "That note was too long.", ES: "Esa nota era demasiado larga.", AR: "الرسالة دي طويلة أوي."},
	"gb.err_missing":  {EN: "Both a name and a message, please.", ES: "Un nombre y un mensaje, por favor.", AR: "اسم ورسالة الاتنين لو سمحت."},
	"gb.err_name":     {EN: "That name is a bit long.", ES: "Ese nombre es un poco largo.", AR: "الاسم ده طويل شوية."},
	"gb.err_message":  {Note: "{n} = max characters", EN: "Keep it under {n} characters.", ES: "Que no pase de {n} caracteres.", AR: "خليها أقل من {n} حرف."},
	"gb.err_links":    {EN: "Too many links in there.", ES: "Hay demasiados enlaces.", AR: "فيها لينكات كتير."},
	"gb.err_rate":     {EN: "You've signed a lot already. Try again in an hour.", ES: "Ya firmaste bastante. Inténtalo de nuevo en una hora.", AR: "إنت كتبت كتير خلاص. جرّب تاني كمان ساعة."},

	// ---- 404 ----
	"nf.label":   {EN: "Not found", ES: "No encontrada", AR: "مش موجودة"},
	"nf.heading": {Note: "_x_ = emphasis", EN: "This page _wandered off._", ES: "Esta página _se fue de paseo._", AR: "الصفحة دي _تاهت._"},
	"nf.body": {
		EN: "The link might be broken, or the page may have moved. Let's get you back on track.",
		ES: "Puede que el enlace esté roto o que la página se haya movido. Volvamos al camino.",
		AR: "يمكن اللينك بايظ، أو الصفحة اتنقلت. يلا نرجّعك للطريق."},
	"nf.home":    {EN: "Take me home", ES: "Llévame al inicio", AR: "رجّعني للرئيسية"},
	"nf.gif_alt": {EN: "John Travolta looking around, confused", ES: "John Travolta mirando a su alrededor, confundido", AR: "جون ترافولتا بيبص حواليه ومتلخبط"},
	"nf.quote":   {EN: "A quote before you go", ES: "Una cita antes de irte", AR: "اقتباس قبل ما تمشي"},
}

// Keys returns every default key, sorted.
func Keys() []string {
	keys := make([]string, 0, len(Defaults))
	for k := range Defaults {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
