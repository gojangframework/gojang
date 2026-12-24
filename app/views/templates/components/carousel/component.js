(() => {
    function init() {
        document.querySelectorAll("[data-gojang-carousel]").forEach((root) => {
            const slides = Array.from(root.querySelector("[data-carousel-slides]").children);
            const controls = root.querySelector("[data-carousel-controls]");
            if (!controls?.hidden || slides.length < 2) return;
            let index = 0;
            function render() {
                slides.forEach((slide, current) => { slide.hidden = current !== index; });
            }
            controls.addEventListener("click", (event) => {
                const button = event.target.closest("[data-carousel-step]");
                if (!button) return;
                index = (index + Number(button.dataset.carouselStep) + slides.length) % slides.length;
                render();
            });
            render();
            controls.hidden = false;
        });
    }
    document.addEventListener("htmx:after:settle", init);
    document.addEventListener("gojang:components:ready", init);
    init();
})();
