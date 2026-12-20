importScripts("https://cdn.jsdelivr.net/npm/workbox-cdn/workbox/workbox-sw.js");

self.addEventListener("install", () => {
  self.skipWaiting();
});

self.addEventListener("activate", () => {
  self.clients.claim();
});

workbox.setConfig({ debug: false });

// Never cache the admin or live guestbook data (workbox only routes GETs,
// so form POSTs always go straight to the network).
const isPrivate = url =>
  url.pathname.startsWith("/admin") || url.pathname.startsWith("/a/") || url.pathname === "/guestbook/hearts";

// Navigation
workbox.routing.registerRoute(
  ({ request, url }) => request.mode === "navigate" && !isPrivate(url),
  new workbox.strategies.NetworkFirst({ cacheName: "navigation" })
);

// Content-hashed bundles never change
workbox.routing.registerRoute(
  ({ url }) => url.pathname.startsWith("/_assets/"),
  new workbox.strategies.CacheFirst({
    cacheName: "bundles",
    plugins: [new workbox.expiration.ExpirationPlugin({ maxEntries: 10 })],
  })
);

// Styles
workbox.routing.registerRoute(
  ({ request }) => request.destination === "style",
  new workbox.strategies.StaleWhileRevalidate({
    cacheName: "styles",
    plugins: [
      new workbox.cacheableResponse.CacheableResponsePlugin({
        statuses: [200],
      }),
    ],
  })
);

// Fonts
workbox.routing.registerRoute(
  ({ request }) => request.destination === "font",
  new workbox.strategies.CacheFirst({ cacheName: "fonts" })
);

// Scripts
workbox.routing.registerRoute(
  ({ request }) => request.destination === "script",
  new workbox.strategies.StaleWhileRevalidate({
    cacheName: "scripts",
    plugins: [
      new workbox.cacheableResponse.CacheableResponsePlugin({
        statuses: [200],
      }),
    ],
  })
);

// Images
workbox.routing.registerRoute(
  ({ request }) => request.destination === "image",
  new workbox.strategies.CacheFirst({
    cacheName: "images",
    plugins: [
      new workbox.cacheableResponse.CacheableResponsePlugin({
        statuses: [200, 404],
      }),
      new workbox.expiration.ExpirationPlugin({
        maxEntries: 50,
        maxAgeSeconds: 60 * 60 * 24 * 30, // 30 Days
      }),
    ],
  })
);
