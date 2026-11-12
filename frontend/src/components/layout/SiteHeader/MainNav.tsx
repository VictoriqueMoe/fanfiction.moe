import type { ReactNode } from "react";
import { NavLink } from "react-router";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useUnseenAnnouncement } from "../../../hooks/useAnnouncementSeen";
import { WavyUnderline } from "../../library/WavyUnderline/WavyUnderline";
import styles from "./MainNav.module.css";

export type MainNavProps = {
    className: string;
    label?: string;
    start?: number;
    end?: number;
};

type HeaderLinkProps = {
    to: string;
    end?: boolean;
    ariaLabel?: string;
    children: ReactNode;
};

export const MAIN_NAV_LINK_COUNT = 5;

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

export function MainNav({ className, label = "Main", start = 0, end = MAIN_NAV_LINK_COUNT }: MainNavProps) {
    const freshNews = useUnseenAnnouncement();
    const links = [
        <HeaderLink key="/" to="/" end>
            {SITE_COPY.home}
        </HeaderLink>,
        <HeaderLink key="/browse" to="/browse">
            {SITE_COPY.browse}
        </HeaderLink>,
        <HeaderLink key="/help" to="/help">
            {SITE_COPY.help}
        </HeaderLink>,
        <HeaderLink
            key="/announcements"
            to="/announcements"
            ariaLabel={freshNews ? `${SITE_COPY.announcements}, something new` : undefined}
        >
            {SITE_COPY.announcements}
            {freshNews && (
                <span className={styles.news} aria-hidden="true">
                    New
                </span>
            )}
        </HeaderLink>,
        <HeaderLink key="/suggestions" to="/suggestions">
            {SITE_COPY.suggestions}
        </HeaderLink>,
    ];

    return (
        <nav aria-label={label} className={className}>
            {links.slice(start, end)}
        </nav>
    );
}
