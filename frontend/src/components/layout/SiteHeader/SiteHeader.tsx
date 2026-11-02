import { type ReactNode, useState } from "react";
import { Link, NavLink, useNavigate } from "react-router";
import { LOOK_COPY } from "../../../domain/look";
import { searchResultHint } from "../../../domain/search";
import { useLogout } from "../../../hooks/mutations/auth";
import { useUnreadCount } from "../../../hooks/queries/notifications";
import { useQuickSearch } from "../../../hooks/queries/search";
import { useAuth } from "../../../hooks/useAuth";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { useTheme } from "../../../hooks/useTheme";
import type { SearchResult } from "../../../types/api";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { Combobox, type ComboOption } from "../../Combobox/Combobox";
import { LibraryLogo } from "../../library/LibraryLogo/LibraryLogo";
import { WavyUnderline } from "../../library/WavyUnderline/WavyUnderline";
import styles from "./SiteHeader.module.css";

type Suggestion = { kind: "search"; query: string } | { kind: "result"; result: SearchResult };

type HeaderLinkProps = {
    to: string;
    end?: boolean;
    ariaLabel?: string;
    children: ReactNode;
};

const SUGGESTIONS_PER_TYPE = 4;
const SUGGESTION_TYPES = "fanfic,fandom,universe,character";

function describeSuggestion(suggestion: Suggestion): ComboOption {
    if (suggestion.kind === "search") {
        return { id: "search", label: `Search stories for “${suggestion.query}”` };
    }

    return {
        id: `${suggestion.result.type}-${suggestion.result.id}`,
        label: suggestion.result.title,
        hint: searchResultHint(suggestion.result),
    };
}

function suggestionHref(suggestion: Suggestion): string {
    return suggestion.kind === "search" ? `/search?q=${encodeURIComponent(suggestion.query)}` : suggestion.result.url;
}

function HeaderLink({ to, end = false, ariaLabel, children }: HeaderLinkProps) {
    const { look } = useTheme();

    return (
        <NavLink
            to={to}
            end={end}
            aria-label={ariaLabel}
            className={({ isActive }) => (isActive ? `${styles.link} ${styles.active}` : styles.link)}
        >
            {({ isActive }) => (
                <>
                    <span>{children}</span>
                    {isActive && look === "library" && <WavyUnderline tone={1} />}
                </>
            )}
        </NavLink>
    );
}

export function SiteHeader() {
    const siteInfo = useSiteInfo();
    const { user, permissions } = useAuth();
    const { look } = useTheme();
    const logout = useLogout();
    const navigate = useNavigate();
    const [query, setQuery] = useState("");
    const { results } = useQuickSearch(query, SUGGESTION_TYPES, SUGGESTIONS_PER_TYPE);
    const { count: unread } = useUnreadCount(user !== null);
    const copy = LOOK_COPY[look];
    const navItems = [
        { to: "/", label: copy.home, end: true },
        { to: "/browse", label: copy.browse, end: false },
    ];

    return (
        <header className={styles.header}>
            <Link to="/" className={styles.wordmark}>
                {look === "library" && <LibraryLogo />}
                <span>{siteInfo.site_name}</span>
            </Link>
            <nav aria-label="Main" className={styles.nav}>
                {navItems.map(item => (
                    <HeaderLink key={item.to} to={item.to} end={item.end}>
                        {item.label}
                    </HeaderLink>
                ))}
            </nav>
            <form
                role="search"
                className={styles.search}
                onSubmit={event => {
                    event.preventDefault();
                    navigate(`/search?q=${encodeURIComponent(query.trim())}`);
                }}
            >
                <Combobox<Suggestion>
                    label={copy.searchLabel}
                    labelHidden
                    placeholder={copy.searchPlaceholder}
                    search={text =>
                        text === ""
                            ? []
                            : [
                                  { kind: "search", query: text },
                                  ...results.map(result => ({ kind: "result" as const, result })),
                              ]
                    }
                    describe={describeSuggestion}
                    onSelect={suggestion => {
                        navigate(suggestionHref(suggestion));
                    }}
                    onQueryChange={setQuery}
                />
                <Button type="submit" size="small">
                    {copy.searchButton}
                </Button>
                <Link to="/search" className={styles.advanced}>
                    {copy.advancedSearch}
                </Link>
            </form>
            <div className={styles.account}>
                {user === null ? (
                    <>
                        <ButtonLink to="/login" variant="ghost" size="small">
                            Log in
                        </ButtonLink>
                        {siteInfo.registration_type !== "closed" && (
                            <ButtonLink to="/register" variant="primary" size="small">
                                Sign up
                            </ButtonLink>
                        )}
                    </>
                ) : (
                    <>
                        <ButtonLink to="/stories/new" variant="primary" size="small">
                            {copy.post}
                        </ButtonLink>
                        <HeaderLink
                            to="/notifications"
                            ariaLabel={unread === 0 ? copy.inbox : `${copy.inbox}, ${unread} new`}
                        >
                            {copy.inbox}
                            {unread > 0 && (
                                <span className={styles.badge} aria-hidden="true">
                                    {unread > 99 ? "99+" : unread}
                                </span>
                            )}
                        </HeaderLink>
                        {permissions.includes("view_admin_panel") && <HeaderLink to="/admin">Admin</HeaderLink>}
                        <HeaderLink to="/account">{user.display_name || user.username}</HeaderLink>
                        <Button
                            size="small"
                            disabled={logout.isPending}
                            onClick={() => logout.mutate(undefined, { onSuccess: () => navigate("/") })}
                        >
                            Log out
                        </Button>
                    </>
                )}
            </div>
        </header>
    );
}
