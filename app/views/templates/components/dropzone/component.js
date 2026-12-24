(() => {
    function droppedFiles(event) {
        return event.dataTransfer?.types.includes("Files");
    }

    function zoneFor(event) {
        const zone = event.target.closest(".gj-dropzone");
        const input = zone?.querySelector("input[type=file]");
        return input && !input.matches(":disabled") ? zone : null;
    }

    document.addEventListener("dragover", (event) => {
        const zone = zoneFor(event);
        if (!zone || !droppedFiles(event)) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "copy";
        zone.setAttribute("data-dragging", "");
    });

    document.addEventListener("dragleave", (event) => {
        const zone = event.target.closest(".gj-dropzone");
        if (zone && !zone.contains(event.relatedTarget)) zone.removeAttribute("data-dragging");
    });

    document.addEventListener("drop", (event) => {
        const zone = zoneFor(event);
        if (!zone || !droppedFiles(event)) return;
        event.preventDefault();
        zone.removeAttribute("data-dragging");
        const input = zone.querySelector("input[type=file]");
        const files = new DataTransfer();
        const accepted = input.accept.toLowerCase().split(",").map((type) => type.trim()).filter(Boolean);
        for (const file of event.dataTransfer.files) {
            const mime = file.type.toLowerCase();
            const filename = file.name.toLowerCase();
            if (accepted.length && !accepted.some((type) => {
                if (type.startsWith(".")) return filename.endsWith(type);
                if (type.endsWith("/*")) return mime.startsWith(type.slice(0, -1));
                return mime === type;
            })) continue;
            files.items.add(file);
            if (!input.multiple) break;
        }
        if (!files.files.length) return;
        input.files = files.files;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        input.dispatchEvent(new Event("change", { bubbles: true }));
    });
})();
