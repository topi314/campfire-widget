(function () {
    function formatRelative(date) {
        const delta = date.getTime() - Date.now();
        const minutes = Math.round(delta / 60000);
        const rtf = new Intl.RelativeTimeFormat(undefined, {numeric: "auto"});

        if (Math.abs(minutes) < 60) {
            return rtf.format(minutes, "minute");
        }

        const hours = Math.round(minutes / 60);
        if (Math.abs(hours) < 48) {
            return rtf.format(hours, "hour");
        }

        const days = Math.round(hours / 24);
        return rtf.format(days, "day");
    }

    function enhanceTimes() {
        const nodes = document.querySelectorAll("[data-time]");
        for (let i = 0; i < nodes.length; i++) {
            const node = nodes[i];
            const iso = node.getAttribute("data-time");
            if (!iso) {
                continue;
            }
            const date = new Date(iso);
            if (Number.isNaN(date.getTime())) {
                continue;
            }
            const absolute = date.toLocaleString(undefined, {
                weekday: "short",
                month: "short",
                day: "numeric",
                hour: "2-digit",
                minute: "2-digit",
            });
            node.textContent = absolute + " · " + formatRelative(date);
            node.setAttribute("title", date.toISOString());
        }
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", enhanceTimes);
    } else {
        enhanceTimes();
    }
})();
