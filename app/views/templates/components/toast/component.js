
(() => {
    document.addEventListener("click", (event) => {
        if (!(event.target instanceof Element)) return;
        event.target.closest("[data-gojang-dismiss-toast]")?.closest(".gj-toast")?.remove();
    });
})();
