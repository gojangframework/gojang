(() => {
    function visibleLinks(dialog) {
        return Array.from(dialog.querySelectorAll(".gj-command-links li:not([hidden]) a"));
    }

    document.addEventListener("input", (event) => {
        const input = event.target;
        if (!input.matches("[data-command-search]")) return;
        const dialog = input.closest("dialog");
        const query = input.value.trim().toLocaleLowerCase();
        dialog.querySelectorAll(".gj-command-links li").forEach((item) => {
            item.hidden = !item.textContent.toLocaleLowerCase().includes(query);
        });
        dialog.querySelector("[data-command-empty]").hidden = visibleLinks(dialog).length > 0;
    });
    document.addEventListener("click", (event) => {
        const link = event.target.closest(".gj-command-links a");
        if (!link || event.defaultPrevented || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
        link.closest("dialog").close();
    });
    document.addEventListener("keydown", (event) => {
        if (event.defaultPrevented || event.isComposing) return;
        if ((event.ctrlKey || event.metaKey) && !event.altKey && !event.shiftKey && event.key.toLowerCase() === "k") {
            const trigger = document.querySelector("[data-gojang-command-shortcut]");
            if (trigger?.getClientRects().length && !document.querySelector("dialog[open]")) {
                event.preventDefault();
                trigger.click();
            }
        }

        const dialog = event.target.closest(".gj-command-palette[open]");
        if (!dialog) return;
        const input = dialog.querySelector("[data-command-search]");
        const links = visibleLinks(dialog);
        const index = links.indexOf(event.target);
        if (event.key === "ArrowDown" && links.length) {
            event.preventDefault();
            (links[index + 1] || input).focus();
        }
        if (event.key === "ArrowUp" && links.length) {
            event.preventDefault();
            (index === -1 ? links.at(-1) : links[index - 1] || input).focus();
        }
        if (event.key === "Enter" && event.target === input && links.length) {
            event.preventDefault();
            links[0].click();
        }
    });
})();
