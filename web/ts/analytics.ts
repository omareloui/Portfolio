// First-party analytics: a pageview beacon and one per outbound link click.
// The server drops bots, the admin and unknown pages, and resolves the
// location from the IP (never stored).
//
// Cookie consent: the visitor cookie is only set after "Accept" (the server
// checks the `consent` cookie). While the banner is open the pageview waits
// for a choice, so an accepting visitor's first view carries their id; if
// they leave without choosing it is sent anonymously on the way out.

type Hit = { k: "pageview" | "outbound"; p: string; r?: string; t?: string };
type Choice = "yes" | "no";

const CONSENT = "consent";

function send(hit: Hit): void {
  try {
    fetch("/a/e", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(hit),
      keepalive: true,
      credentials: "same-origin",
    }).catch(() => {});
  } catch {
    // tracking must never break the page
  }
}

function readChoice(): Choice | null {
  const m = document.cookie.match(/(?:^|;\s*)consent=(yes|no)\b/);
  return m ? (m[1] as Choice) : null;
}

function saveChoice(c: Choice): void {
  const secure = location.protocol === "https:" ? "; Secure" : "";
  document.cookie = `${CONSENT}=${c}; Path=/; Max-Age=${400 * 24 * 3600}; SameSite=Lax${secure}`;
}

/** The browser already says no: Global Privacy Control or Do Not Track. */
function optedOut(): boolean {
  const nav = navigator as Navigator & { globalPrivacyControl?: boolean };
  return nav.globalPrivacyControl === true || navigator.doNotTrack === "1";
}

export function initAnalytics(): void {
  const path = location.pathname;
  let viewSent = false;
  const sendView = (): void => {
    if (viewSent) return;
    viewSent = true;
    if (readChoice() !== "no" && !optedOut()) send({ k: "pageview", p: path, r: document.referrer });
  };

  const banner = document.querySelector<HTMLElement>("[data-consent]");
  const open = (focus: boolean): void => {
    if (!banner) return;
    banner.hidden = false;
    // Only when asked for (from /privacy); never steal focus on page load.
    if (focus) banner.querySelector<HTMLButtonElement>("[data-consent-choice='yes']")?.focus({ preventScroll: true });
  };
  banner?.addEventListener("click", (e) => {
    const btn = (e.target as Element).closest<HTMLButtonElement>("[data-consent-choice]");
    if (!btn) return;
    const choice: Choice = btn.dataset.consentChoice === "yes" ? "yes" : "no";
    saveChoice(choice);
    banner.hidden = true;
    // The visitor cookie is HttpOnly: ask the server to drop it.
    if (choice === "no") fetch("/a/forget", { method: "POST", keepalive: true, credentials: "same-origin" }).catch(() => {});
    sendView();
  });

  // /privacy: let people change their mind.
  const reopen = document.querySelector<HTMLButtonElement>("[data-consent-open]");
  if (reopen && banner && !optedOut()) {
    reopen.hidden = false;
    reopen.addEventListener("click", () => open(true));
  }

  if (readChoice() === null && !optedOut()) {
    open(false);
    // Leaving without choosing: count the view anonymously.
    const flush = (): void => {
      if (document.visibilityState === "hidden") sendView();
    };
    document.addEventListener("visibilitychange", flush);
    addEventListener("pagehide", sendView);
  } else {
    sendView();
  }

  // Capture phase + auxclick: count middle clicks and links that stop
  // propagation too.
  const onClick = (e: MouseEvent): void => {
    if (e.type === "auxclick" && e.button !== 1) return;
    if (readChoice() === "no" || optedOut()) return;
    const a = (e.target as Element | null)?.closest?.("a[href]");
    if (!(a instanceof HTMLAnchorElement)) return;
    let url: URL;
    try {
      url = new URL(a.href, location.href);
    } catch {
      return;
    }
    if ((url.protocol !== "http:" && url.protocol !== "https:") || url.host === location.host) return;
    sendView(); // keep the order: the view before the click that ends it
    send({ k: "outbound", p: path, t: url.href });
  };
  document.addEventListener("click", onClick, true);
  document.addEventListener("auxclick", onClick, true);
}
