
(() => {
    const openers = new WeakMap();
    const observed = new WeakSet();
    const versions = new WeakMap();
    const requests = new WeakMap();
    const version = (target) => versions.get(target) || 0;
    const invalidate = (target) => versions.set(target, version(target) + 1);

    function restoreFocus(dialog) {
        const opener = openers.get(dialog);
        const original = opener?.isConnected ? opener : document.getElementById(opener?.id || "");
        const fallback = document.getElementById(dialog.dataset.gojangFocusFallback || "");
        (original || fallback)?.focus();
        openers.delete(dialog);
    }

    function closeDialog(dialog) {
        const remote = dialog.querySelector("[data-gojang-overlay-remote]");
        if (remote) {
            if (remote.dataset.gojangEditor && typeof window.gojangCloseEditor === "function") {
                window.gojangCloseEditor(remote.id);
            } else {
                invalidate(remote);
                remote.replaceChildren();
            }
        }
        dialog.close();
    }

    function initDialogs() {
        document.querySelectorAll("dialog[data-gojang-overlay]").forEach((dialog) => {
            if (observed.has(dialog)) return;
            observed.add(dialog);
            dialog.addEventListener("close", () => {
                restoreFocus(dialog);
                const errorBox = dialog.querySelector("[data-gojang-dialog-errors]");
                if (errorBox) {
                    errorBox.textContent = "";
                    errorBox.hidden = true;
                }
            });
            dialog.addEventListener("cancel", (event) => {
                if (event.defaultPrevented) return;
                event.preventDefault();
                closeDialog(dialog);
            });

            const remote = dialog.querySelector("[data-gojang-overlay-remote]");
            if (!remote) return;
            const sync = () => {
                if (!dialog.isConnected) return;
                if (!remote.firstElementChild) {
                    if (dialog.open) dialog.close();
                    return;
                }
                const title = remote.querySelector(".gj-dialog-header h2[id]");
                if (title) dialog.setAttribute("aria-labelledby", title.id);
                if (!dialog.open) dialog.showModal();
                const focused = remote.querySelector('[aria-invalid="true"]') ||
                    remote.querySelector('[data-gojang-initial-focus], input:not([type="hidden"], :disabled), textarea:not(:disabled), select:not(:disabled)');
                focused?.focus();
            };
            new MutationObserver(sync).observe(remote, {childList: true});
            sync();
        });
    }
    initDialogs();
    document.addEventListener("htmx:after:settle", initDialogs);
    document.addEventListener("gojang:components:ready", initDialogs);
    const errorRegion = document.getElementById("request-errors");
    if (errorRegion) {
        new MutationObserver(() => {
            const message = errorRegion.textContent.trim();
            document.querySelectorAll("dialog[open] [data-gojang-dialog-errors]").forEach((box) => {
                box.hidden = !message;
                box.textContent = message;
            });
        }).observe(errorRegion, {childList: true, characterData: true, subtree: true});
    }
    document.addEventListener("htmx:config:request", (event) => {
        const {ctx} = event.detail;
        const opening = ctx.request.method === "GET" && ctx.target instanceof Element &&
            ctx.target.matches("[data-gojang-overlay-remote]");
        const remote = opening ? ctx.target : ctx.sourceElement.closest("[data-gojang-overlay-remote]");
        const dialog = remote?.closest("dialog[data-gojang-overlay]");
        if (!dialog) return;
        if (opening) openers.set(dialog, ctx.sourceElement);
        // The existing Gojang editor owns request ordering for the posts pilot.
        if (remote.dataset.gojangEditor) return;
        if (opening) invalidate(remote);
        requests.set(ctx, {remote, version: version(remote)});
    });
    document.addEventListener("htmx:before:swap", (event) => {
        const {ctx, tasks} = event.detail;
        const owner = requests.get(ctx);
        if (!owner || owner.version === version(owner.remote)) return;
        for (let index = tasks.length - 1; index >= 0; index--) {
            if (tasks[index].target === owner.remote) tasks.splice(index, 1);
        }
    });
    document.addEventListener("click", (event) => {
        if (!(event.target instanceof Element)) return;
        const opener = event.target.closest("[data-gojang-open]");
        if (opener) {
            const dialog = document.getElementById(opener.dataset.gojangOpen);
            if (dialog instanceof HTMLDialogElement && !dialog.open) {
                openers.set(dialog, opener);
                dialog.showModal();
            }
            return;
        }
        const closer = event.target.closest("[data-gojang-close]");
        const dialog = closer?.closest("dialog[data-gojang-overlay]");
        if (dialog) closeDialog(dialog);
    });
})();
