(() => {
    function init() {
        if (navigator.clipboard?.writeText) {
            document.querySelectorAll("[data-gojang-copy][hidden]").forEach((button) => { button.hidden = false; });
        }
    }
    document.addEventListener("click", async (event) => {
        const button = event.target.closest("[data-gojang-copy]");
        if (!button) return;
        const root = button.closest(".gj-copy-button");
        const status = root.querySelector("[role=status]");
        status.textContent = "";
        try {
            await navigator.clipboard.writeText(button.dataset.gojangCopy);
            status.textContent = root.dataset.success;
        } catch {
            status.textContent = root.dataset.failure;
        }
    });
    document.addEventListener("htmx:after:settle", init);
    document.addEventListener("gojang:components:ready", init);
    init();
})();
