
(() => {
    document.querySelectorAll(".gj-avatar img").forEach((image) => {
        if (image.complete && image.naturalWidth === 0) image.hidden = true;
    });
    document.addEventListener("error", (event) => {
        if (event.target instanceof HTMLImageElement && event.target.matches(".gj-avatar img")) {
            event.target.hidden = true;
        }
    }, true);
})();
