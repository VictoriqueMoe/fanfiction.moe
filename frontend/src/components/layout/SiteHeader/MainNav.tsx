import type { ReactNode } from "react";
import { NavLink } from "react-router";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useUnseenAnnouncement } from "../../../hooks/useAnnouncementSeen";
import { WavyUnderline } from "../../library/WavyUnderline/WavyUnderline";
import styles from "./MainNav.module.css";

export type MainNavProps = {
    className: string;
};

type HeaderLinkProps = {
    to: string;
    end?: boolean;
    ariaLabel?: string;
    children: ReactNode;
};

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

export function MainNav({ className }: MainNavProps) {
    const freshNews = useUnseenAnnouncement();
    const navItems = [
        { to: "/", label: SITE_COPY.home, end: true },
        { to: "/browse", label: SITE_COPY.browse, end: false },
        { to: "/help", label: SITE_COPY.help, end: false },
    ];

    return (
        <nav aria-label="Main" className={className}>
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
    );
}
