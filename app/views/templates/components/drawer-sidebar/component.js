
(() => {
    document.addEventListener("click", (event) => {
        if (!(event.target instanceof Element)) return;
        const link = event.target.closest(".gj-drawer a");
        if (link) link.closest("dialog").close();
    });
})();
