// Admin-only enhancements, loaded by the admin pages alone. Every form works
// without this script; it only lists the files picked in an upload control
// (with image previews) and lets files be dropped onto it.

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

// ---- list rows: show/hide toggle and drag to reorder ----------------------
// Both post the same forms the no-JS page does, asking for JSON so the list
// updates in place instead of reloading.

/**
 * The status line above a list: "busy" while a save is in flight, "ok" briefly
 * once it lands, "error" until the next save.
 */
function listStatus(near: Element, kind: "busy" | "ok" | "error", msg: string): void {
  const table = near.closest(".admin-scroll") ?? near.closest("table");
  if (!table) return;
  let p = table.previousElementSibling as HTMLElement | null;
  if (!p?.matches("[data-list-status]")) {
    p = document.createElement("p");
    p.className = "admin__flash admin-list-status";
    p.dataset.listStatus = "";
    p.setAttribute("role", "status");
    table.before(p);
  }
  const el = p;
  // Several saves can overlap (a toggle during a reorder): stay busy until
  // the last one lands, but let an error through.
  const inFlight = Math.max(0, Number(el.dataset.inFlight ?? 0) + (kind === "busy" ? 1 : -1));
  el.dataset.inFlight = String(inFlight);
  if (kind === "ok" && inFlight > 0) return;
  clearTimeout(Number(el.dataset.timer));
  el.dataset.kind = kind;
  el.textContent = msg;
  el.hidden = false;
  if (kind === "ok") el.dataset.timer = String(setTimeout(() => (el.hidden = true), 1500));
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
  listStatus(form, "busy", "Saving…");
  try {
    const res = await fetch(form.action, { method: "POST", headers: { Accept: "application/json" } });
    if (!res.ok) throw new Error(String(res.status));
    const { shown } = (await res.json()) as { shown: boolean };
    btn.textContent = shown ? "Shown" : "Hidden";
    btn.setAttribute("aria-pressed", String(shown));
    row?.classList.toggle("is-hidden", !shown);
    listStatus(form, "ok", shown ? "Shown on the site." : "Hidden from the site.");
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
    listStatus(body, "busy", "Saving order…");
    try {
      const res = await fetch(action, { method: "POST", headers: { Accept: "application/json" }, body: ids });
      if (!res.ok) throw new Error((await res.text()).trim() || `Saving the order failed (${res.status}).`);
      listStatus(body, "ok", "Order saved.");
    } catch (err) {
      body.append(...before); // put the rows back where the server has them
      oldPos.forEach((text, r) => {
        const pos = posOf(r);
        if (pos) pos.textContent = text;
      });
      listStatus(body, "error", err instanceof Error ? err.message : "Saving the order failed.");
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
