(() => {
    function enhance(root) {
        const select = root.querySelector("select");
        if (select.hidden || select.disabled) return;

        const picker = document.createElement("div");
        picker.className = "gj-combobox-picker";
        const input = document.createElement("input");
        input.className = "gj-control";
        input.id = select.id;
        input.type = "text";
        input.autocomplete = "off";
        input.autofocus = select.autofocus;
        input.required = select.required;
        input.placeholder = select.options[0].text;
        input.setAttribute("role", "combobox");
        input.setAttribute("aria-autocomplete", "list");
        const list = document.createElement("ul");
        list.id = input.id + "-options";
        list.className = "gj-combobox-results";
        list.setAttribute("role", "listbox");
        for (const name of ["aria-describedby", "aria-invalid"]) {
            if (select.hasAttribute(name)) input.setAttribute(name, select.getAttribute(name));
        }
        input.setAttribute("aria-controls", list.id);
        const label = root.querySelector("label");
        if (label) {
            label.id = input.id + "-label";
            list.setAttribute("aria-labelledby", label.id);
        }
        const status = document.createElement("small");
        status.className = "gj-field-help";
        status.setAttribute("role", "status");
        status.hidden = true;

        const options = Array.from(select.options).slice(1).filter((option) => !option.disabled);
        let matches = [];
        let active = -1;

        function close() {
            input.setAttribute("aria-expanded", "false");
            input.removeAttribute("aria-activedescendant");
            list.hidden = true;
            status.hidden = true;
            status.textContent = "";
            active = -1;
        }

        function sync() {
            input.value = select.value ? select.selectedOptions[0].text : "";
            input.setCustomValidity("");
            close();
        }

        function focusOption(index) {
            list.children[active]?.removeAttribute("data-active");
            active = index;
            const option = list.children[index];
            option.setAttribute("data-active", "");
            input.setAttribute("aria-activedescendant", option.id);
            option.scrollIntoView({ block: "nearest" });
        }

        function show(query) {
            close();
            matches = options.filter((option) => option.text.toLocaleLowerCase().includes(query.toLocaleLowerCase()));
            list.replaceChildren(...matches.map((option, index) => {
                const row = document.createElement("li");
                row.id = list.id + "-" + index;
                row.dataset.index = index;
                row.setAttribute("role", "option");
                row.setAttribute("aria-selected", String(option.selected));
                row.textContent = option.text;
                return row;
            }));
            if (matches.length) {
                list.hidden = false;
                input.setAttribute("aria-expanded", "true");
            } else {
                status.hidden = false;
                status.textContent = root.dataset.noResults;
            }
        }

        function choose(option) {
            if (select.selectedIndex !== option.index) {
                select.selectedIndex = option.index;
                select.dispatchEvent(new Event("change", { bubbles: true }));
            } else {
                sync();
            }
        }

        select.removeAttribute("id");
        select.required = false;
        select.autofocus = false;
        select.hidden = true;
        picker.append(input, list, status);
        select.after(picker);
        sync();

        select.addEventListener("change", sync);
        root.addEventListener("gojang:combobox:reset", sync);
        input.addEventListener("click", () => { if (list.hidden) show(""); });
        input.addEventListener("input", () => show(input.value));
        input.addEventListener("blur", () => {
            if (!input.value && !input.required && select.value) choose(select.options[0]);
            else sync();
        });
        input.addEventListener("keydown", (event) => {
            if (event.isComposing) return;
            if (event.key === "Escape" && (!list.hidden || !status.hidden)) {
                event.preventDefault();
                event.stopPropagation();
                sync();
            }
            if (event.key === "ArrowDown" || event.key === "ArrowUp") {
                event.preventDefault();
                if (list.hidden) show(input.value === select.selectedOptions[0]?.text ? "" : input.value);
                if (!matches.length) return;
                const last = matches.length - 1;
                focusOption(event.key === "ArrowDown" ? (active === last ? 0 : active + 1) : (active <= 0 ? last : active - 1));
            }
            if (event.key === "Enter" && (!list.hidden || !status.hidden)) {
                event.preventDefault();
                if (matches.length) choose(matches[Math.max(0, active)]);
                else if (!input.value && !input.required) choose(select.options[0]);
            }
        });
        list.addEventListener("mousedown", (event) => {
            if (event.target.closest("[role=option]")) event.preventDefault();
        });
        list.addEventListener("click", (event) => {
            const row = event.target.closest("[role=option]");
            if (row) choose(matches[Number(row.dataset.index)]);
        });

        input.addEventListener("input", () => {
            const selected = select.value ? select.selectedOptions[0].text : "";
            input.setCustomValidity(input.value === selected ? "" : root.dataset.selectionRequired);
        });
    }

    function init() {
        document.querySelectorAll("[data-gojang-combobox]").forEach(enhance);
    }

    document.addEventListener("reset", (event) => setTimeout(() => {
        for (const field of event.target.elements) {
            if (field.matches("select")) field.closest("[data-gojang-combobox]")?.dispatchEvent(new Event("gojang:combobox:reset"));
        }
    }));
    document.addEventListener("htmx:after:settle", init);
    document.addEventListener("gojang:components:ready", init);
    init();
})();
