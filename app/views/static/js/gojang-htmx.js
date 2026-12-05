// Shared public/admin request behavior. Register once per document.
(() => {
  if (window.gojangHTMX) return;
  window.gojangHTMX = true;
  const editorSelector = "#modal, #record-drawer";
  const editorVersions = new WeakMap();
  const requestEditors = new WeakMap();
  const drawerWrites = new WeakMap();
  let gridRevision = 0;
  let pendingGridRequest;
  const version = (editor) => editorVersions.get(editor) || 0;
  const advance = (editor) => editorVersions.set(editor, version(editor) + 1);

  // Invalidating an editor also prevents a pending GET from reopening it.
  window.gojangCloseEditor = (id) => {
    const editor = document.getElementById(id);
    if (editor) {
      advance(editor);
      editor.replaceChildren();
    }
  };

  document.addEventListener("htmx:config:request", (event) => {
    const ctx = event.detail.ctx;
    const token = document.querySelector('meta[name="csrf-token"]');
    if (token) ctx.request.headers["X-CSRF-Token"] = token.content;

    const sourceEditor = ctx.sourceElement.closest(editorSelector);
    const targetEditor =
      ctx.target instanceof Element && ctx.target.matches(editorSelector)
        ? ctx.target
        : null;
    const editor = sourceEditor || targetEditor;
    if (editor) {
      if (ctx.request.method === "GET" && targetEditor) advance(editor);
      requestEditors.set(ctx, { editor, version: version(editor) });
    }

    // An open drawer can outlive filter/pagination changes. Save against
    // the grid state currently on screen, rather than the opening URL.
    if (sourceEditor?.id === "record-drawer" && ctx.request.method !== "GET") {
      drawerWrites.set(ctx, {
        revision: gridRevision,
        hadPendingRequest: Boolean(pendingGridRequest),
      });
      const grid = document.querySelector("#workspace-grid [data-grid-query]");
      if (grid) {
        const action = new URL(ctx.request.action, document.baseURI);
        action.search = grid.dataset.gridQuery;
        ctx.request.action = action.pathname + action.search;
      }
    }
  });

  document.addEventListener("htmx:before:swap", (event) => {
    const { ctx, tasks } = event.detail;
    const grid = document.getElementById("workspace-grid");
    if (
      grid && ctx.target === grid &&
      ctx.request.method === "GET" && ctx !== pendingGridRequest
    ) {
      event.preventDefault();
      return;
    }
    const owner = requestEditors.get(ctx);
    if (!owner) return;
    // Keep list/grid refreshes from completed writes, but never let an old
    // response clear or replace an editor the user has since closed/opened.
    for (let i = tasks.length - 1; i >= 0; i--) {
      if (
        tasks[i].target === owner.editor &&
        owner.version !== version(owner.editor)
      )
        tasks.splice(i, 1);
    }
    if (tasks.some((task) => task.target === owner.editor))
      advance(owner.editor);

    const write = drawerWrites.get(ctx);
    if (
      grid && write && tasks.some((task) => task.target === grid) &&
      (write.hadPendingRequest || write.revision !== gridRevision)
    ) {
      // A newer grid selection needs fresh results after the write commits.
      const count = document.getElementById("workspace-record-count");
      for (let i = tasks.length - 1; i >= 0; i--) {
        if (tasks[i].target === grid || tasks[i].target === count) tasks.splice(i, 1);
      }
      const query = grid.querySelector("[data-grid-query]")?.dataset.gridQuery;
      const action =
        pendingGridRequest?.request.action || `${grid.dataset.gridUrl}?${query || ""}`;
      queueMicrotask(() => {
        if (grid.isConnected) {
          htmx.ajax("GET", action, { source: grid, target: grid, swap: "innerMorph" });
        }
      });
    }
  });

  document.addEventListener("htmx:error", () => {
    const errors = document.getElementById("request-errors");
    if (errors)
      errors.textContent = "The request could not complete. Please try again.";
  });
  document.addEventListener("htmx:before:request", (event) => {
    const { ctx } = event.detail;
    if (ctx.request.method === "GET" && ctx.target?.id === "workspace-grid") {
      gridRevision++;
      pendingGridRequest = ctx;
    }
    const errors = document.getElementById("request-errors");
    if (errors) errors.replaceChildren();
  });
  document.addEventListener("htmx:finally:request", (event) => {
    if (event.detail.ctx === pendingGridRequest) pendingGridRequest = undefined;
  });
})();
