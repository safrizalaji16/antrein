/*
 * Antrein service worker. It exists only so mobile browsers can show a ticket
 * notification while the ticket page is open. It caches nothing, receives no
 * push messages and stores no ticket data.
 */
self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()));

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil(
    self.clients.matchAll({ type: "window", includeUncontrolled: true }).then((pages) => {
      const ticket = pages.find((page) => new URL(page.url).pathname.startsWith("/q/"));
      return ticket ? ticket.focus() : self.clients.openWindow("/");
    }),
  );
});
