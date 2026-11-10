import { type ReactNode, useLayoutEffect, useRef, useState } from "react";
import { Link, NavLink, useNavigate } from "react-router";
import { searchResultHint } from "../../../domain/search";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useChatUnread } from "../../../hooks/queries/chat";
import { useUnreadCount } from "../../../hooks/queries/notifications";
import { useQuickSearch } from "../../../hooks/queries/search";
import { useUnseenAnnouncement } from "../../../hooks/useAnnouncementSeen";
import { useAuth } from "../../../hooks/useAuth";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import type { SearchResult } from "../../../types/api";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { Combobox, type ComboOption } from "../../Combobox/Combobox";
import { LibraryLogo } from "../../library/LibraryLogo/LibraryLogo";
import { WavyUnderline } from "../../library/WavyUnderline/WavyUnderline";
import { AccountMenu } from "./AccountMenu";
import styles from "./SiteHeader.module.css";

type Suggestion = { kind: "search"; query: string } | { kind: "result"; result: SearchResult };

type HeaderLinkProps = {
    to: string;
    end?: boolean;
    ariaLabel?: string;
    children: ReactNode;
};

const SUGGESTIONS_PER_TYPE = 4;
const SUGGESTION_TYPES = "fanfic,fandom,universe,character,announcement";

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
    return (
        <NavLink to={to} end={end} aria-label={ariaLabel} className={styles.link}>
            {({ isActive }) => (
                <>
                    <span>{children}</span>
                    {isActive && <WavyUnderline tone={1} />}
                </>
            )}
        </NavLink>
    );
}

export function SiteHeader() {
    const siteInfo = useSiteInfo();
    const { user, permissions } = useAuth();
    const headerRef = useRef<HTMLElement>(null);
    const navigate = useNavigate();
    const [query, setQuery] = useState("");
    const { results } = useQuickSearch(query, SUGGESTION_TYPES, SUGGESTIONS_PER_TYPE);
    const { count: unread } = useUnreadCount(user !== null);
    const { count: letters } = useChatUnread(user !== null);
    const freshNews = useUnseenAnnouncement();
    const navItems = [
        { to: "/", label: SITE_COPY.home, end: true },
        { to: "/browse", label: SITE_COPY.browse, end: false },
        { to: "/help", label: SITE_COPY.help, end: false },
    ];

    useLayoutEffect(() => {
        const header = headerRef.current;
        if (header === null) {
            return;
        }

        const publish = () => {
            document.documentElement.style.setProperty("--site-header-height", `${header.offsetHeight}px`);
        };

        const resizes = new ResizeObserver(publish);
        resizes.observe(header);
        publish();

        return () => {
            resizes.disconnect();
            document.documentElement.style.removeProperty("--site-header-height");
        };
    }, []);

    return (
        <header ref={headerRef} className={styles.header}>
            <Link to="/" className={styles.wordmark}>
                <LibraryLogo />
                <span>{siteInfo.site_name}</span>
            </Link>
            <nav aria-label="Main" className={styles.nav}>
                {navItems.map(item => (
                    <HeaderLink key={item.to} to={item.to} end={item.end}>
                        {item.label}
                    </HeaderLink>
                ))}
                <HeaderLink
                    to="/announcements"
                    ariaLabel={freshNews ? `${SITE_COPY.announcements}, something new` : undefined}
                >
                    {SITE_COPY.announcements}
                    {freshNews && (
                        <span className={styles.news} aria-hidden="true">
                            New
                        </span>
                    )}
                </HeaderLink>
                <HeaderLink to="/suggestions">{SITE_COPY.suggestions}</HeaderLink>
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
                    label={SITE_COPY.searchLabel}
                    labelHidden
                    placeholder={SITE_COPY.searchPlaceholder}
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
                    {SITE_COPY.searchButton}
                </Button>
                <Link to="/search" className={styles.advanced}>
                    {SITE_COPY.advancedSearch}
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
                            {SITE_COPY.post}
                        </ButtonLink>
                        <AccountMenu
                            name={user.display_name || user.username}
                            username={user.username}
                            notes={unread}
                            letters={letters}
                            admin={permissions.includes("view_admin_panel")}
                        />
                    </>
                )}
            </div>
        </header>
    );
}
