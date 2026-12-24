(() => {
    function update(input) {
        input.closest(".gj-range").querySelector("output").value = input.value;
    }
    function init() {
        document.querySelectorAll(".gj-range input").forEach(update);
    }
    document.addEventListener("input", (event) => {
        if (event.target.matches(".gj-range input")) update(event.target);
    });
    document.addEventListener("reset", (event) => {
        setTimeout(() => Array.from(event.target.elements)
            .filter((input) => input.matches(".gj-range input")).forEach(update));
    });
    document.addEventListener("htmx:after:settle", init);
    document.addEventListener("gojang:components:ready", init);
    init();
})();
