(() => {
    const split = (value) => [...new Set(value.split(/\r?\n/).map((part) => part.trim()).filter(Boolean))];

    function enhance(root) {
        const textarea = root.querySelector("textarea");
        if (textarea.hidden || textarea.disabled) return;

        const input = document.createElement("input");
        input.type = "text";
        input.id = textarea.id;
        input.className = "gj-control";
        input.placeholder = textarea.placeholder;
        input.autofocus = textarea.autofocus;
        for (const name of ["aria-describedby", "aria-invalid"]) {
            if (textarea.hasAttribute(name)) input.setAttribute(name, textarea.getAttribute(name));
        }

        const list = document.createElement("ul");
        list.className = "gj-tag-list";
        const editor = document.createElement("div");
        editor.className = "gj-tag-editor";
        const add = document.createElement("button");
        add.type = "button";
        add.className = "gj-button gj-button--secondary";
        add.textContent = root.dataset.addLabel;

        const required = textarea.required;
        const maxLength = textarea.maxLength;
        let tags = split(textarea.value);

        function sync() {
            const draft = input.value.trim();
            textarea.value = [...new Set([...tags, draft].filter(Boolean))].join("\n");
            input.required = required && !tags.length;
            if (maxLength >= 0) input.maxLength = Math.max(0, maxLength - tags.join("\n").length - (tags.length ? 1 : 0));
        }

        function render() {
            list.replaceChildren(...tags.map((tag, index) => {
                const item = document.createElement("li");
                const remove = document.createElement("button");
                remove.type = "button";
                remove.textContent = tag + " ×";
                remove.setAttribute("aria-label", root.dataset.removeLabel + " " + tag);
                remove.addEventListener("click", () => {
                    tags.splice(index, 1);
                    render();
                    input.focus();
                });
                item.append(remove);
                return item;
            }));
            sync();
        }

        function commit() {
            tags = split(textarea.value);
            input.value = "";
            render();
            input.focus();
        }

        textarea.removeAttribute("id");
        textarea.required = false;
        textarea.autofocus = false;
        textarea.hidden = true;
        editor.append(input, add);
        textarea.after(list, editor);
        render();
        input.addEventListener("input", sync);
        input.addEventListener("keydown", (event) => {
            if (event.key === "Enter" && !event.isComposing && input.value.trim()) {
                event.preventDefault();
                commit();
            }
        });
        add.addEventListener("click", commit);
        root.addEventListener("gojang:tags:reset", () => {
            tags = split(textarea.value);
            input.value = "";
            render();
        });
    }

    function init() {
        document.querySelectorAll("[data-gojang-tags]").forEach(enhance);
    }
    document.addEventListener("reset", (event) => setTimeout(() => {
        for (const field of event.target.elements) {
            if (field.matches("textarea")) field.closest("[data-gojang-tags]")?.dispatchEvent(new Event("gojang:tags:reset"));
        }
    }));
    document.addEventListener("htmx:after:settle", init);
    document.addEventListener("gojang:components:ready", init);
    init();
})();
