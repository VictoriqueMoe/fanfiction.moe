import { useRef, useState } from "react";
import { Link, useLocation } from "react-router";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useChatUnread } from "../../../hooks/queries/chat";
import { useUnreadCount } from "../../../hooks/queries/notifications";
import { useAuth } from "../../../hooks/useAuth";
import { useReaderLanguages } from "../../../hooks/useReaderLanguages";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { LibraryLogo } from "../../library/LibraryLogo/LibraryLogo";
import { Sheet } from "../../Sheet/Sheet";
import { AppearanceSettings } from "../../AppearanceSettings/AppearanceSettings";
import { LanguageSettings } from "../../LanguageSettings/LanguageSettings";
import { AccountLinks } from "../SiteHeader/AccountLinks";
import { CountBadge } from "../SiteHeader/CountBadge";
import { HeaderSearch } from "../SiteHeader/HeaderSearch";
import { MainNav } from "../SiteHeader/MainNav";
import { useSiteHeaderHeight } from "../SiteHeader/useSiteHeaderHeight";
import styles from "./MobileHeader.module.css";

export function MobileHeader() {
    const siteInfo = useSiteInfo();
    const { user, permissions } = useAuth();
    const headerRef = useRef<HTMLElement>(null);
    const { count: notes } = useUnreadCount(user !== null);
    const { count: letters } = useChatUnread(user !== null);
    const [open, setOpen] = useState(false);
    const { defaultLanguage, storyLanguages, chooseOnDevice } = useReaderLanguages();
    const location = useLocation();
    const [shownPath, setShownPath] = useState(location.pathname);
    const waiting = notes + letters;
    useSiteHeaderHeight(headerRef);

    if (shownPath !== location.pathname) {
        setShownPath(location.pathname);
        setOpen(false);
    }

    return (
        <header ref={headerRef} className={styles.bar}>
            <Button
                variant="ghost"
                size="small"
                className={styles.menuButton}
                aria-label={waiting === 0 ? "Menu" : `Menu, ${waiting} new`}
                aria-expanded={open}
                onClick={() => {
                    setOpen(true);
                }}
            >
                <span className={styles.lines} aria-hidden="true">
                    <span />
                    <span />
                    <span />
                </span>
                {waiting > 0 && <CountBadge count={waiting} />}
            </Button>
            <Link to="/" className={styles.wordmark}>
                <LibraryLogo />
                <span>{siteInfo.site_name}</span>
            </Link>
            {user === null ? (
                <ButtonLink to="/login" variant="ghost" size="small">
                    Log in
                </ButtonLink>
            ) : (
                <ButtonLink to="/stories/new" variant="primary" size="small">
                    {SITE_COPY.post}
                </ButtonLink>
            )}
            <Sheet
                isOpen={open}
                onClose={() => {
                    setOpen(false);
                }}
                title={siteInfo.site_name}
                side="start"
            >
                <div className={styles.menu}>
                    <HeaderSearch className={styles.search} />
                    <MainNav className={styles.nav} />
                    <section aria-labelledby="mobile-appearance" className={styles.appearance}>
                        <p id="mobile-appearance" className={styles.who}>
                            Theme
                        </p>
                        <AppearanceSettings />
                    </section>
                    {user === null && (
                        <section aria-labelledby="mobile-languages" className={styles.appearance}>
                            <p id="mobile-languages" className={styles.who}>
                                Languages
                            </p>
                            <div className={styles.languages}>
                                <LanguageSettings
                                    value={{ defaultLanguage, storyLanguages }}
                                    onChange={chooseOnDevice}
                                />
                            </div>
                        </section>
                    )}
                    {user === null ? (
                        <div className={styles.signIn}>
                            <ButtonLink to="/login" size="small">
                                Log in
                            </ButtonLink>
                            {siteInfo.registration_type !== "closed" && (
                                <ButtonLink to="/register" variant="primary" size="small">
                                    Sign up
                                </ButtonLink>
                            )}
                        </div>
                    ) : (
                        <section aria-labelledby="mobile-account" className={styles.account}>
                            <p id="mobile-account" className={styles.who} dir="auto">
                                {user.display_name || user.username}
                            </p>
                            <AccountLinks
                                className={styles.accountLinks}
                                username={user.username}
                                notes={notes}
                                letters={letters}
                                admin={permissions.includes("view_admin_panel")}
                            />
                        </section>
                    )}
                </div>
            </Sheet>
        </header>
    );
}
