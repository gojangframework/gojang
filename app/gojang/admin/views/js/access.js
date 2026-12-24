// Progressive enhancement for the server-rendered access workspace.
(() => {
  const drawer = document.querySelector("[data-access-drawer]");
  if (!drawer) {
    const id = location.hash.slice(1);
    if (id.startsWith("role-") || id.startsWith("user-") || id === "access-new-role")
      document.getElementById(id)?.focus();
    return;
  }
  if (drawer.showModal) {
    drawer.removeAttribute("open");
    drawer.showModal();
  }

  let dirty = false;
  let submitting = false;
  const close = drawer.querySelector("[data-access-close]");
  const change = () => { dirty = true; };
  drawer.querySelectorAll("[data-access-dirty]").forEach(form => {
    form.addEventListener("input", event => {
      if (event.target.matches("input[name=grant], input[name=name], textarea[name=description], input[name=expires]")) change();
    });
  });
  const leaving = event => {
    if (dirty && !submitting) {
      event.preventDefault();
      event.returnValue = "";
    }
  };
  window.addEventListener("beforeunload", leaving);
  const allowClose = () => {
    if (submitting) return false;
    if (dirty && !window.confirm("Discard unsaved changes?")) return false;
    dirty = false;
    return true;
  };
  drawer.querySelectorAll("[data-access-close]").forEach(link => link.addEventListener("click", event => {
    if (!allowClose()) event.preventDefault();
  }));
  drawer.addEventListener("cancel", event => {
    event.preventDefault();
    if (allowClose() && close) window.location.assign(close.href);
  });
  drawer.querySelector("[data-expiration-date]")?.setAttribute("min", new Date(Date.now() + 86400000).toISOString().slice(0, 10));

  // Keep submitted values and the drawer visible when the server rejects a change.
  // Ordinary form submission remains available without JS.
  drawer.querySelectorAll("[data-access-mutation]").forEach(form => {
    form.addEventListener("submit", async event => {
      event.preventDefault();
      if (submitting) return;
      const button = event.submitter;
      if (button?.dataset.confirm && !window.confirm(button.dataset.confirm)) return;
      const error = form.querySelector(".access-inline-error");
      if (error) error.hidden = true;
      const body = new URLSearchParams(new FormData(form, button));
      submitting = true;
      const buttons = [...drawer.querySelectorAll("button[type=submit]")].filter(b => !b.disabled);
      buttons.forEach(b => { b.disabled = true; });
      try {
        const response = await fetch(form.getAttribute("action"), { method:"POST", body, credentials:"same-origin", cache:"no-store" });
        if (!response.ok || !response.redirected) {
          if (error) {
            error.textContent = response.status === 400 ? "The change was rejected. Check the role name, permissions, assignments, or expiration date." :
              response.status === 403 ? "Access denied. Sign in as an eligible superuser." : "Could not save this change. Refresh the page and try again.";
            error.hidden = false;
            error.scrollIntoView({block:"nearest"});
          }
          return;
        }
        dirty = false;
        window.location.assign(response.url);
      } catch {
        if (error) { error.textContent = "The request could not complete. Check the connection and refresh before retrying."; error.hidden = false; }
      } finally {
        submitting = false;
        buttons.forEach(b => { b.disabled = false; });
      }
    });
  });

  const editor = drawer.querySelector("[data-permission-editor]");
  if (!editor) return;
  const controls = [...editor.querySelectorAll("input[name=grant]")];
  const rows = [...editor.querySelectorAll("[data-matrix-row]")];
  const others = [...editor.querySelectorAll("[data-grant-item]")];
  const columns = [...editor.querySelectorAll("[data-select-column]")];
  const search = editor.querySelector("[data-permission-search]");
  const selectedOnly = editor.querySelector("[data-selected-only]");
  const byKey = new Map(controls.map(c => [c.value, c]));
  const rowControls = row => [...row.querySelectorAll("input[name=grant]")];
  const visibleColumn = col => rows.filter(r => !r.hidden).flatMap(rowControls).filter(c => c.dataset.column === col.dataset.selectColumn);
  const enabled = values => values.filter(c => !c.disabled);
  function reflect(selector, values) {
    if (!selector) return;
    const active = enabled(values);
    const count = active.filter(c=>c.checked).length;
    selector.checked = active.length > 0 && count === active.length;
    selector.indeterminate = count > 0 && count < active.length;
    selector.disabled = active.length === 0;
  }
  function missing() {
    const result = new Set();
    for (const row of rows) {
      const [view,...writes] = rowControls(row);
      if (writes.some(c=>c.checked) && !view.checked) result.add(view);
    }
    const workspace = byKey.get("admin.access");
    if (rows.some(row => rowControls(row).some(c=>c.checked)) && workspace && !workspace.checked) result.add(workspace);
    return [...result];
  }
  function refresh() {
    const query = search.value.trim().toLowerCase();
    for (const row of rows) {
      row.hidden = !row.dataset.search.toLowerCase().includes(query) || (selectedOnly.checked && !rowControls(row).some(c=>c.checked));
      reflect(row.querySelector("[data-select-row]"),rowControls(row));
    }
    for (const item of others) item.hidden = !item.dataset.search.toLowerCase().includes(query) || (selectedOnly.checked && !item.querySelector("input").checked);
    columns.forEach(c=>reflect(c,visibleColumn(c)));
    editor.querySelector("[data-selected-count]").textContent = controls.filter(c=>c.checked).length+" selected";
    editor.querySelector("[data-permission-empty]").hidden = [...rows,...others].some(el=>!el.hidden);
    const absent = missing();
    const warning = editor.querySelector("[data-dependency-warning]");
    warning.hidden = absent.length===0;
    warning.querySelector("[data-warning-text]").textContent = absent.length ?
      "For admin workspace CRUD, also grant: "+absent.map(c=>c.value).join(", ")+". Custom routes may use grants independently." : "";
  }
  const setAll = (values,checked) => { enabled(values).forEach(c=>{c.checked=checked;});change();refresh(); };
  rows.forEach(row=>{
    const selector=row.querySelector("[data-select-row]");
    selector?.addEventListener("change",()=>setAll(rowControls(row),selector.checked));
  });
  columns.forEach(col=>col.addEventListener("change",()=>setAll(visibleColumn(col),col.checked)));
  controls.forEach(c=>c.addEventListener("change",()=>{change();refresh();}));
  search.addEventListener("input",refresh);
  selectedOnly.addEventListener("change",refresh);
  editor.querySelector("[data-add-dependencies]")?.addEventListener("click",()=>setAll(missing(),true));
  refresh();
})();
