
(() => {
    document.addEventListener("click", (event) => {
        if (!(event.target instanceof Element)) return;
        document.querySelectorAll(".gj-dropdown[open]").forEach((dropdown) => {
            if (!dropdown.contains(event.target) || event.target.closest(".gj-dropdown a")) dropdown.open = false;
        });
    });
    document.addEventListener("keydown", (event) => {
        if (event.key !== "Escape" || !(event.target instanceof Element)) return;
        const dropdown = event.target.closest(".gj-dropdown[open]");
        if (!dropdown) return;
        dropdown.open = false;
        dropdown.querySelector("summary").focus();
        event.stopPropagation();
        event.preventDefault();
    });
})();
