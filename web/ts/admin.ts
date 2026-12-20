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
