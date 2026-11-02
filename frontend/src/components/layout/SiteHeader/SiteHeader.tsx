import { useState } from "react";
import { Link, NavLink, useNavigate } from "react-router";
import { useLogout } from "../../../hooks/mutations/auth";
import { useUnreadCount } from "../../../hooks/queries/notifications";
import { useAuth } from "../../../hooks/useAuth";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { Button } from "../../Button/Button";
import { ButtonLink } from "../../Button/ButtonLink";
import { TextField } from "../../FormField/controls";
import styles from "./SiteHeader.module.css";

const NAV_ITEMS: readonly { to: string; label: string; end: boolean }[] = [
    { to: "/browse", label: "Browse", end: false },
    { to: "/stories/new", label: "Post a story", end: true },
];

export function SiteHeader() {
    const siteInfo = useSiteInfo();
    const { user, permissions } = useAuth();
    const logout = useLogout();
    const navigate = useNavigate();
    const [query, setQuery] = useState("");
    const { count: unread } = useUnreadCount(user !== null);

    return (
        <header className={styles.header}>
            <div className={styles.inner}>
                <Link to="/" className={styles.wordmark}>
                    {siteInfo.site_name}
                </Link>
                <nav aria-label="Main" className={styles.nav}>
                    <ul className={styles.items}>
                        {NAV_ITEMS.map(item => (
                            <li key={item.to}>
                                <NavLink
                                    to={item.to}
                                    end={item.end}
                                    className={({ isActive }) =>
                                        isActive ? `${styles.link} ${styles.active}` : styles.link
                                    }
                                >
                                    {item.label}
                                </NavLink>
                            </li>
                        ))}
                    </ul>
                </nav>
                <form
                    role="search"
                    className={styles.search}
                    onSubmit={event => {
                        event.preventDefault();
                        navigate(`/search?q=${encodeURIComponent(query.trim())}`);
                    }}
                >
                    <TextField
                        label="Search stories"
                        labelHidden
                        type="search"
                        placeholder="Search stories and fandoms"
                        value={query}
                        onChange={event => {
                            setQuery(event.target.value);
                        }}
                    />
                    <Button type="submit" size="small">
                        Search
                    </Button>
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
                            {permissions.includes("view_admin_panel") && (
                                <ButtonLink to="/admin" variant="ghost" size="small">
                                    Admin
                                </ButtonLink>
                            )}
                            <ButtonLink
                                to="/notifications"
                                variant="ghost"
                                size="small"
                                aria-label={unread === 0 ? "Notifications" : `Notifications, ${unread} unread`}
                            >
                                Inbox
                                {unread > 0 && (
                                    <span className={styles.badge} aria-hidden="true">
                                        {unread > 99 ? "99+" : unread}
                                    </span>
                                )}
                            </ButtonLink>
                            <ButtonLink to="/account" variant="ghost" size="small">
                                {user.display_name || user.username}
                            </ButtonLink>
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
            </div>
        </header>
    );
}
