// Single client bundle for every page. Bundled + minified by tools/assets (esbuild).
import { initEffects } from "./effects";
import { initGuestbook } from "./guestbook";
import { initClock, initGallery, initGreetings, initHeader, initHome, initScrollTop } from "./ui";

initHeader();
initScrollTop();
initEffects();
initClock();
initGallery();
initHome();
initGreetings();
initGuestbook();

if ("serviceWorker" in navigator && location.hostname !== "localhost" && location.hostname !== "127.0.0.1") {
  navigator.serviceWorker.register("/sw.js");
}
