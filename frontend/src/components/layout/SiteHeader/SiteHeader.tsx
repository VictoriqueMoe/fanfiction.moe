import { useState } from "react";
import { Link, NavLink, useNavigate } from "react-router";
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
    const navigate = useNavigate();
    const [query, setQuery] = useState("");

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
                    <ButtonLink to="/login" variant="ghost" size="small">
                        Log in
                    </ButtonLink>
                    <ButtonLink to="/register" variant="primary" size="small">
                        Sign up
                    </ButtonLink>
                </div>
            </div>
        </header>
    );
}
