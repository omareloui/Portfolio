// Admin-only enhancements, loaded by the admin pages alone. Every form works
// without this script; it only lists the files picked in an upload control
// (with image previews), lets files be dropped onto it, and adds a filter to
// the library of uploaded images. On the social preview page it also keeps
// the link-card previews in step with the form.

const fmtSize = (n: number): string =>
  n < 1024 ? `${n} B` : n < 1024 * 1024 ? `${(n / 1024).toFixed(0)} KB` : `${(n / 1024 / 1024).toFixed(1)} MB`;

/** Does file match an input's accept list (".db", "image/*", "image/png")? */
function accepts(input: HTMLInputElement, file: File): boolean {
  const rules = input.accept
    .split(",")
    .map((r) => r.trim().toLowerCase())
    .filter(Boolean);
  if (rules.length === 0) return true;
  const name = file.name.toLowerCase();
  const type = file.type.toLowerCase();
  return rules.some((r) =>
    r.startsWith(".") ? name.endsWith(r) : r.endsWith("/*") ? type.startsWith(r.slice(0, -1)) : type === r,
  );
}

function initUpload(root: HTMLElement): void {
  const input = root.querySelector<HTMLInputElement>(".upload__input");
  const list = root.querySelector<HTMLElement>("[data-upload-files]");
  const hint = root.querySelector<HTMLElement>("[data-upload-hint]");
  if (!input || !list) return;
  if (hint) hint.hidden = false;
  let urls: string[] = [];

  const render = (): void => {
    urls.forEach((u) => URL.revokeObjectURL(u));
    urls = [];
    const files = Array.from(input.files ?? []);
    list.replaceChildren(
      ...files.map((file) => {
        const li = document.createElement("li");
        li.className = "upload__file";
        if (file.type.startsWith("image/")) {
          const url = URL.createObjectURL(file);
          urls.push(url);
          const img = document.createElement("img");
          img.className = "px";
          img.src = url;
          img.alt = "";
          li.append(img);
        }
        const name = document.createElement("span");
        name.className = "upload__file-name";
        name.textContent = file.name;
        const size = document.createElement("span");
        size.className = "upload__file-size";
        size.textContent = fmtSize(file.size);
        li.append(name, size);
        return li;
      }),
    );
    list.hidden = files.length === 0;
    if (hint) hint.hidden = files.length > 0;
    root.toggleAttribute("data-filled", files.length > 0);
  };

  input.addEventListener("change", render);
  // A failed save re-renders the page; a reload keeps no files, so start clean.
  render();

  let depth = 0;
  const setDrag = (on: boolean): void => root.toggleAttribute("data-drag", on);
  root.addEventListener("dragenter", (e) => {
    if (!e.dataTransfer?.types.includes("Files")) return;
    e.preventDefault();
    depth++;
    setDrag(true);
  });
  root.addEventListener("dragover", (e) => {
    if (!e.dataTransfer?.types.includes("Files")) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "copy";
  });
  root.addEventListener("dragleave", () => {
    if (--depth <= 0) {
      depth = 0;
      setDrag(false);
    }
  });
  root.addEventListener("drop", (e) => {
    e.preventDefault();
    depth = 0;
    setDrag(false);
    const dropped = Array.from(e.dataTransfer?.files ?? []).filter((f) => accepts(input, f));
    if (dropped.length === 0) return;
    const dt = new DataTransfer();
    (input.multiple ? dropped : dropped.slice(0, 1)).forEach((f) => dt.items.add(f));
    input.files = dt.files;
    input.dispatchEvent(new Event("change", { bubbles: true }));
  });
}

document.querySelectorAll<HTMLElement>("[data-upload]").forEach(initUpload);

// The library of uploaded images works as plain checkboxes / radios; this
// adds a filter box and a count of what is picked.
function initLibrary(root: HTMLDetailsElement): void {
  const count = root.querySelector<HTMLElement>("[data-library-count]");
  const filter = root.querySelector<HTMLInputElement>("[data-library-filter]");
  const items = Array.from(root.querySelectorAll<HTMLElement>("[data-library-item]"));
  const folders = Array.from(root.querySelectorAll<HTMLElement>("[data-library-folder]"));
  const total = count?.textContent ?? "";

  const sync = (): void => {
    const n = root.querySelectorAll("[data-library-item] input:checked").length;
    if (count) count.textContent = n > 0 ? `${total} · ${n} picked` : total;
  };
  // A single-image field takes one pick: ticking one clears the others.
  if (root.hasAttribute("data-library-single")) {
    root.addEventListener("change", (e) => {
      const box = e.target as HTMLInputElement;
      if (!box.checked) return;
      root.querySelectorAll<HTMLInputElement>("[data-library-item] input:checked").forEach((b) => {
        if (b !== box) b.checked = false;
      });
    });
  }
  root.addEventListener("change", sync);
  sync(); // a back/forward visit can restore checked boxes

  if (filter) {
    filter.hidden = false;
    filter.addEventListener("input", () => {
      const q = filter.value.trim().toLowerCase();
      for (const it of items) it.hidden = q !== "" && !(it.dataset.libraryItem ?? "").toLowerCase().includes(q);
      for (const f of folders) f.hidden = !f.querySelector("[data-library-item]:not([hidden])");
    });
    // Enter in the filter would submit the whole form.
    filter.addEventListener("keydown", (e) => {
      if (e.key === "Enter") e.preventDefault();
    });
  }
}

document.querySelectorAll<HTMLDetailsElement>("[data-library]").forEach(initLibrary);

// A file dropped beside an upload control would make the browser open it and
// lose the form; swallow those drops.
for (const type of ["dragover", "drop"] as const) {
  document.addEventListener(type, (e) => {
    if (e.dataTransfer?.types.includes("Files") && !(e.target as Element | null)?.closest?.("[data-upload]")) {
      e.preventDefault();
      if (type === "dragover") e.dataTransfer.dropEffect = "none";
    }
  });
}

// The menu is open in the HTML so it works without JS. Fold it on narrow
// screens, where it sits above the page, and keep it open on wide ones,
// where it is a sidebar with no summary to reopen it.
const menu = document.querySelector<HTMLDetailsElement>("[data-admin-menu]");
if (menu) {
  const wide = matchMedia("(min-width: 760px)");
  const sync = () => {
    menu.open = wide.matches;
  };
  sync();
  wide.addEventListener("change", sync);
}

// ---- toasts ----------------------------------------------------------------
// The result of a change shows as a toast in the corner. The server renders
// the one for a redirect (?ok= / ?err=); this adds dismissing, timing and the
// toasts for saves made in place.

type ToastKind = "ok" | "error" | "busy";

const toastRegion = ((): HTMLElement => {
  let region = document.querySelector<HTMLElement>("[data-toasts]");
  if (!region) {
    region = document.createElement("div");
    region.className = "toasts";
    region.dataset.toasts = "";
    document.body.append(region);
  }
  region.dataset.js = ""; // timing is ours now, not the CSS fade-out
  return region;
})();

const toastTimers = new WeakMap<HTMLElement, number>();

function dismissToast(t: HTMLElement): void {
  clearTimeout(toastTimers.get(t));
  if (t.hasAttribute("data-leaving")) return;
  t.toggleAttribute("data-leaving", true);
  // A focused close button would be lost with the toast.
  if (t.contains(document.activeElement)) (document.activeElement as HTMLElement).blur();
  let gone = false;
  const remove = (): void => {
    if (gone) return;
    gone = true;
    t.remove();
  };
  t.addEventListener("animationend", (e) => e.animationName === "toast-out" && remove());
  setTimeout(remove, 400); // in case the animation never runs
}

/** Hide an "ok" toast after a while (longer for longer messages); the rest stay. */
function armToast(t: HTMLElement): void {
  clearTimeout(toastTimers.get(t));
  if (t.dataset.kind !== "ok" || t.hasAttribute("data-paused")) return;
  const ms = Math.min(10000, Math.max(4000, (t.textContent ?? "").length * 60));
  toastTimers.set(
    t,
    window.setTimeout(() => dismissToast(t), ms),
  );
}

/** Give a toast its close button and hover/focus pause, once. */
function wireToast(t: HTMLElement): void {
  if (t.hasAttribute("data-wired")) return;
  t.toggleAttribute("data-wired", true);
  const close = document.createElement("button");
  close.type = "button";
  close.className = "toast__close";
  close.setAttribute("aria-label", "Dismiss");
  close.textContent = "×";
  close.addEventListener("click", () => dismissToast(t));
  t.append(close);
  const pause = (): void => {
    t.toggleAttribute("data-paused", true);
    clearTimeout(toastTimers.get(t));
  };
  const resume = (): void => {
    if (t.matches(":hover") || t.contains(document.activeElement)) return;
    t.removeAttribute("data-paused");
    armToast(t);
  };
  t.addEventListener("pointerenter", pause);
  t.addEventListener("pointerleave", resume);
  t.addEventListener("focusin", pause);
  t.addEventListener("focusout", () => setTimeout(resume));
}

/**
 * Show msg as a toast. A key reuses that toast (a save going from "busy" to
 * "ok"), so its message changes in place instead of stacking.
 */
function toast(msg: string, kind: ToastKind, key?: string): HTMLElement {
  let t = key
    ? Array.from(toastRegion.children).find(
        (el): el is HTMLElement =>
          el instanceof HTMLElement && el.dataset.toastKey === key && !el.hasAttribute("data-leaving"),
      )
    : undefined;
  if (!t) {
    t = document.createElement("div");
    t.className = "toast px-box";
    if (key) t.dataset.toastKey = key;
    t.setAttribute("role", kind === "error" ? "alert" : "status");
    const p = document.createElement("p");
    p.className = "toast__msg";
    t.append(p);
    wireToast(t);
    toastRegion.append(t);
  }
  t.dataset.kind = kind;
  t.querySelector(".toast__msg")!.textContent = msg;
  const close = t.querySelector<HTMLElement>(".toast__close");
  if (close) close.hidden = kind === "busy";
  armToast(t);
  return t;
}

toastRegion.querySelectorAll<HTMLElement>(".toast").forEach((t) => {
  wireToast(t);
  armToast(t);
});

// The message came in the URL; drop it so a reload or a shared link doesn't
// show it again.
{
  const url = new URL(location.href);
  if (url.searchParams.has("ok") || url.searchParams.has("err")) {
    url.searchParams.delete("ok");
    url.searchParams.delete("err");
    history.replaceState(history.state, "", url);
  }
}

// ---- list rows: show/hide toggle and drag to reorder ----------------------
// Both post the same forms the no-JS page does, asking for JSON so the list
// updates in place instead of reloading.

let listInFlight = 0;

/**
 * The toast for saves made in a list: "busy" while a save is in flight, "ok"
 * once it lands, "error" until dismissed or the next save.
 */
function listStatus(kind: ToastKind, msg: string): void {
  // Several saves can overlap (a toggle during a reorder): stay busy until
  // the last one lands, but let an error through.
  listInFlight = Math.max(0, listInFlight + (kind === "busy" ? 1 : -1));
  if (kind === "ok" && listInFlight > 0) return;
  toast(msg, kind, "list");
}

document.addEventListener("submit", async (e) => {
  const form = e.target as HTMLFormElement;
  if (!form.matches("form[data-toggle]")) return;
  e.preventDefault();
  const btn = form.querySelector<HTMLButtonElement>("button");
  const row = form.closest("tr");
  if (!btn || btn.disabled) return;
  const label = btn.textContent ?? "";
  btn.disabled = true;
  btn.setAttribute("aria-busy", "true");
  btn.textContent = "Saving…";
  row?.toggleAttribute("data-saving", true);
  listStatus("busy", "Saving…");
  try {
    const res = await fetch(form.action, { method: "POST", headers: { Accept: "application/json" } });
    if (!res.ok) throw new Error(String(res.status));
    const { shown } = (await res.json()) as { shown: boolean };
    btn.textContent = shown ? "Shown" : "Hidden";
    btn.setAttribute("aria-pressed", String(shown));
    row?.classList.toggle("is-hidden", !shown);
    listStatus("ok", shown ? "Shown on the site." : "Hidden from the site.");
  } catch {
    btn.textContent = label;
    form.submit(); // fall back to the plain POST and redirect
  } finally {
    btn.disabled = false;
    btn.removeAttribute("aria-busy");
    row?.removeAttribute("data-saving");
  }
});

function initSortable(body: HTMLTableSectionElement): void {
  const action = body.dataset.action;
  if (!action) return;
  const rows = (): HTMLTableRowElement[] => Array.from(body.rows);
  // Rows of a scoped list (shelf kinds) only move among their own group.
  const peers = (row: HTMLTableRowElement): HTMLTableRowElement[] =>
    rows().filter((r) => r.dataset.group === row.dataset.group);
  const posOf = (r: HTMLTableRowElement): Element | null => r.querySelector("[data-pos]");
  body.querySelectorAll<HTMLButtonElement>("[data-drag-handle]").forEach((h) => (h.hidden = false));

  // One save at a time: the list is locked (no new drags) until it lands.
  let busy = false;
  /** Post row's group order if it differs from the snapshot `before`. */
  const save = async (row: HTMLTableRowElement, before: HTMLTableRowElement[]): Promise<void> => {
    const group = peers(row);
    const was = before.filter((r) => r.dataset.group === row.dataset.group);
    if (group.every((r, i) => r === was[i])) return;
    const oldPos = new Map(group.map((r) => [r, posOf(r)?.textContent ?? ""]));
    group.forEach((r, i) => {
      const pos = posOf(r);
      if (pos) pos.textContent = String(i + 1);
    });
    const ids = new URLSearchParams();
    group.forEach((r) => ids.append("id", r.dataset.id ?? ""));
    busy = true;
    body.setAttribute("aria-busy", "true");
    row.toggleAttribute("data-saving", true);
    listStatus("busy", "Saving order…");
    try {
      const res = await fetch(action, { method: "POST", headers: { Accept: "application/json" }, body: ids });
      if (!res.ok) throw new Error((await res.text()).trim() || `Saving the order failed (${res.status}).`);
      listStatus("ok", "Order saved.");
    } catch (err) {
      body.append(...before); // put the rows back where the server has them
      oldPos.forEach((text, r) => {
        const pos = posOf(r);
        if (pos) pos.textContent = text;
      });
      listStatus("error", err instanceof Error ? err.message : "Saving the order failed.");
    } finally {
      busy = false;
      body.removeAttribute("aria-busy");
      row.removeAttribute("data-saving");
    }
  };

  // Pointer events cover mouse, pen and touch (HTML5 drag-and-drop skips touch).
  body.addEventListener("pointerdown", (e) => {
    const handle = (e.target as Element).closest<HTMLElement>("[data-drag-handle]");
    const row = handle?.closest("tr");
    if (!handle || !row || e.button !== 0) return;
    e.preventDefault();
    flush(); // save pending arrow-key moves first
    if (busy) return;
    handle.focus();
    const before = rows();
    row.toggleAttribute("data-dragging", true);
    document.body.classList.add("is-sorting");

    const move = (ev: PointerEvent): void => {
      if (ev.pointerId !== e.pointerId) return;
      const y = ev.clientY;
      for (const other of peers(row)) {
        if (other === row) continue;
        const box = other.getBoundingClientRect();
        if (y < box.top || y > box.bottom) continue;
        body.insertBefore(row, y > box.top + box.height / 2 ? other.nextElementSibling : other);
        break;
      }
      if (y < 40) scrollBy(0, -12);
      else if (y > innerHeight - 40) scrollBy(0, 12);
    };
    const end = (): void => {
      document.removeEventListener("pointermove", move);
      document.removeEventListener("pointerup", end);
      document.removeEventListener("pointercancel", end);
      row.removeAttribute("data-dragging");
      document.body.classList.remove("is-sorting");
      void save(row, before);
    };
    document.addEventListener("pointermove", move);
    document.addEventListener("pointerup", end);
    document.addEventListener("pointercancel", end);
  });

  // Arrow keys move the focused row one step; a burst of presses saves once.
  let pending: { row: HTMLTableRowElement; before: HTMLTableRowElement[]; timer: number } | null = null;
  const flush = (): void => {
    if (!pending) return;
    clearTimeout(pending.timer);
    const { row, before } = pending;
    pending = null;
    void save(row, before);
  };
  body.addEventListener("keydown", (e) => {
    const handle = (e.target as Element).closest<HTMLElement>("[data-drag-handle]");
    const row = handle?.closest("tr");
    if (!handle || !row || (e.key !== "ArrowUp" && e.key !== "ArrowDown")) return;
    e.preventDefault();
    if (busy) return;
    if (pending && pending.row !== row) flush();
    const before = pending?.before ?? rows();
    const group = peers(row);
    const i = group.indexOf(row);
    // Move the neighbour, not the row, so the handle keeps focus.
    if (e.key === "ArrowUp" && i > 0) body.insertBefore(group[i - 1], row.nextElementSibling);
    if (e.key === "ArrowDown" && i < group.length - 1) body.insertBefore(group[i + 1], row);
    if (pending) clearTimeout(pending.timer);
    pending = { row, before, timer: window.setTimeout(flush, 400) };
  });
}

document.querySelectorAll<HTMLTableSectionElement>("tbody[data-sortable]").forEach(initSortable);

// ---- Social preview ------------------------------------------------------
// Fills the link-card previews from the form as it is edited, in the
// previewed language (empty translations fall back to English, as on the
// site), and counts the characters of titles and descriptions.

function initSocial(root: HTMLElement): void {
  const form = document.querySelector<HTMLFormElement>("[data-og-form]");
  const cards = root.querySelector<HTMLElement>("[data-og-cards]");
  if (!form || !cards) return;
  const titleKey = root.dataset.ogTitleKey ?? "";
  const descKey = root.dataset.ogDescKey ?? "";
  const defaultImage = root.dataset.ogDefaultImage ?? "";
  let lang = root.dataset.ogLang ?? "en";
  let fileURL = "";

  const input = (name: string): HTMLInputElement | HTMLTextAreaElement | null =>
    form.querySelector<HTMLInputElement | HTMLTextAreaElement>(`[name="${CSS.escape(name)}"]`);
  const text = (key: string): string => {
    const own = lang === "en" ? "" : (input(`${key}_${lang}`)?.value.trim() ?? "");
    return own || (input(key)?.value.trim() ?? "");
  };
  const image = (): string => {
    const file = form.querySelector<HTMLInputElement>('input[type="file"][name="upload-og_image"]')?.files?.[0];
    if (fileURL) URL.revokeObjectURL(fileURL);
    fileURL = file ? URL.createObjectURL(file) : "";
    if (fileURL) return fileURL;
    const picked = form.querySelectorAll<HTMLInputElement>('input[name="pick-og_image"]:checked');
    if (picked.length > 0) return picked[picked.length - 1].value;
    return input("og_image")?.value.trim() || defaultImage;
  };

  const render = (): void => {
    const vals: Record<string, string> = {
      title: text(titleKey),
      description: text(descKey),
      site: text("site.og_site_name"),
    };
    cards.querySelectorAll<HTMLElement>("[data-og]").forEach((el) => {
      const k = el.dataset.og ?? "";
      if (k in vals) el.textContent = vals[k];
    });
    const src = image();
    const alt = text("site.og_image_alt");
    cards.querySelectorAll<HTMLImageElement>('img[data-og="image"]').forEach((img) => {
      if (img.getAttribute("src") !== src) img.src = src;
      img.alt = alt;
    });
  };

  // Character counters under every title / description input.
  const limits: [string, number][] = [
    [titleKey, 60],
    [descKey, 160],
  ];
  for (const [key, max] of limits) {
    for (const suffix of ["", "_es", "_ar"]) {
      const el = input(key + suffix);
      if (!el) continue;
      const count = document.createElement("span");
      count.className = "field__count";
      count.setAttribute("aria-live", "polite");
      const update = (): void => {
        const n = [...el.value.trim()].length;
        count.textContent = `${n} / ${max}`;
        count.toggleAttribute("data-over", n > max);
      };
      el.addEventListener("input", update);
      el.after(count);
      update();
    }
  }

  // Switching the preview language keeps unsaved edits.
  root.querySelectorAll<HTMLAnchorElement>("[data-og-lang-link]").forEach((a) => {
    a.addEventListener("click", (e) => {
      e.preventDefault();
      lang = a.dataset.ogLangLink ?? "en";
      root.querySelectorAll("[data-og-lang-link]").forEach((b) => b.removeAttribute("aria-current"));
      a.setAttribute("aria-current", "page");
      cards.lang = lang;
      cards.dir = lang === "ar" ? "rtl" : "ltr";
      history.replaceState(null, "", a.href);
      form.action = a.href; // come back to the same language after saving
      render();
    });
  });

  form.addEventListener("input", render);
  form.addEventListener("change", render);
  render();
}

document.querySelectorAll<HTMLElement>("[data-og-preview]").forEach(initSocial);
