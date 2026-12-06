
(() => {
    const tooltipFor = (target) => target instanceof Element && target.closest(".gj-tooltip");
    document.addEventListener("keydown", (event) => {
        const tooltip = tooltipFor(event.target);
        if (event.key !== "Escape" || !tooltip || tooltip.hasAttribute("data-gojang-dismissed")) return;
        tooltip.setAttribute("data-gojang-dismissed", "");
        event.preventDefault();
    });
    for (const name of ["focusout", "pointerout"]) {
        document.addEventListener(name, (event) => {
            const tooltip = tooltipFor(event.target);
            if (tooltip && (!event.relatedTarget || !tooltip.contains(event.relatedTarget))) {
                tooltip.removeAttribute("data-gojang-dismissed");
            }
        });
    }
})();
