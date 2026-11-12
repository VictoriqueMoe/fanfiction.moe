import { useRef } from "react";
import { Link } from "react-router";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useChatUnread } from "../../../hooks/queries/chat";
import { useUnreadCount } from "../../../hooks/queries/notifications";
import { useAuth } from "../../../hooks/useAuth";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { ButtonLink } from "../../Button/ButtonLink";
import { LibraryLogo } from "../../library/LibraryLogo/LibraryLogo";
import { AccountMenu } from "./AccountMenu";
import { AppearanceMenu } from "./AppearanceMenu";
import { HeaderSearch } from "./HeaderSearch";
import { MAIN_NAV_LINK_COUNT, MainNav } from "./MainNav";
import { MoreMenu } from "./MoreMenu";
import styles from "./SiteHeader.module.css";
import { useNavFold } from "./useNavFold";
import { useSiteHeaderHeight } from "./useSiteHeaderHeight";

export type SiteHeaderProps = {
    onOverflow: (needed: number) => void;
};

export function SiteHeader({ onOverflow }: SiteHeaderProps) {
    const siteInfo = useSiteInfo();
    const { user, permissions } = useAuth();
    const headerRef = useRef<HTMLElement>(null);
    const { count: unread } = useUnreadCount(user !== null);
    const { count: letters } = useChatUnread(user !== null);
    useSiteHeaderHeight(headerRef);
    const shown = useNavFold(headerRef, MAIN_NAV_LINK_COUNT, onOverflow);

    return (
        <header ref={headerRef} className={styles.header}>
            <Link to="/" className={styles.wordmark}>
                <LibraryLogo />
                <span>{siteInfo.site_name}</span>
            </Link>
            <div className={styles.nav}>
                <MainNav className={styles.links} end={shown} />
                <MoreMenu folded={shown} />
            </div>
            <HeaderSearch className={styles.search} />
            <div className={styles.account}>
                {user === null ? (
                    <>
                        <AppearanceMenu />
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
