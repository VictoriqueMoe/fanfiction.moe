const TOKEN_FIELD = "token";

export function readLocationToken(): string {
    const fragment = new URLSearchParams(window.location.hash.replace(/^#/, ""));

    return fragment.get(TOKEN_FIELD) ?? "";
}

export function clearLocationToken(): void {
    if (window.location.hash === "") {
        return;
    }

    window.history.replaceState(window.history.state, "", `${window.location.pathname}${window.location.search}`);
}
