(() => {
    function panelFor(tab) {
        const panel = document.getElementById(tab.hash.slice(1));
        const widget = tab.closest("[data-gojang-tabs]");
        return panel && panel.closest("[data-gojang-tabs]") === widget ? panel : null;
    }

    function tabsFor(list) {
        return [...list.querySelectorAll("[data-gojang-tab]")].filter((tab) => panelFor(tab));
    }

    function activate(tabs, active) {
        for (const tab of tabs) {
            const selected = tab === active;
            tab.setAttribute("aria-selected", String(selected));
            tab.tabIndex = selected ? 0 : -1;
            panelFor(tab).hidden = !selected;
        }
    }

    function initializeTabs() {
        document.querySelectorAll("[data-gojang-tabs] [data-gojang-tablist]").forEach((list) => {
            const tabs = tabsFor(list);
            if (!tabs.length) return;
            list.setAttribute("role", "tablist");
            for (const tab of tabs) {
                const panel = panelFor(tab);
                tab.setAttribute("role", "tab");
                tab.setAttribute("aria-controls", panel.id);
                panel.setAttribute("role", "tabpanel");
                panel.setAttribute("aria-labelledby", tab.id);
                panel.tabIndex = 0;
            }
            const selected = tabs.find((tab) => tab.getAttribute("aria-selected") === "true");
            const deepLink = tabs.find((tab) => tab.hash === location.hash);
            activate(tabs, selected || deepLink || tabs[0]);
        });
    }

    function eventTab(event) {
        return event.target instanceof Element && event.target.closest("[data-gojang-tab][role=tab]");
    }

    document.addEventListener("click", (event) => {
        const tab = eventTab(event);
        if (!tab) return;
        event.preventDefault();
        activate(tabsFor(tab.closest("[data-gojang-tablist]")), tab);
    });

    document.addEventListener("keydown", (event) => {
        const tab = eventTab(event);
        if (!tab) return;
        const tabs = tabsFor(tab.closest("[data-gojang-tablist]"));
        const index = tabs.indexOf(tab);
        if (index < 0) return;
        if (event.key === " ") {
            event.preventDefault();
            activate(tabs, tab);
            return;
        }
        const moves = {ArrowLeft: index - 1, ArrowRight: index + 1, Home: 0, End: tabs.length - 1};
        if (!Object.hasOwn(moves, event.key)) return;
        event.preventDefault();
        tabs[(moves[event.key] + tabs.length) % tabs.length].focus();
    });

    initializeTabs();
    document.addEventListener("htmx:after:settle", initializeTabs);
    document.addEventListener("gojang:components:ready", initializeTabs);
})();
