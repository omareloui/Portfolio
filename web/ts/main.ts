// Single client bundle for every page. Bundled + minified by tools/assets (esbuild).
import { initAnalytics } from "./analytics";
import { initContact } from "./contact";
import { initEffects } from "./effects";
import { initGuestbook } from "./guestbook";
import { initDots } from "./motion/dots";
import { initMarquee } from "./motion/marquee";
import { initClock, initGallery, initGreetings, initHeader, initHome, initScrollTop, initTabs } from "./ui";

initAnalytics();
initHeader();
initScrollTop();
initEffects();
initClock();
initGallery();
initHome();
initGreetings();
initTabs();
initGuestbook();
initContact();
initMarquee();
initDots();

if ("serviceWorker" in navigator && location.hostname !== "localhost" && location.hostname !== "127.0.0.1") {
  navigator.serviceWorker.register("/sw.js");
}
