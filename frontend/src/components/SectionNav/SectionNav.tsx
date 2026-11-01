import { NavLink } from "react-router";
import styles from "./SectionNav.module.css";

export type SectionLink = {
    to: string;
    label: string;
    end?: boolean;
};

export type SectionNavProps = {
    label: string;
    links: readonly SectionLink[];
};

export function SectionNav({ label, links }: SectionNavProps) {
    return (
        <nav aria-label={label} className={styles.nav}>
            <ul className={styles.list}>
                {links.map(link => (
                    <li key={link.to}>
                        <NavLink
                            to={link.to}
                            end={link.end}
                            className={({ isActive }) => (isActive ? `${styles.link} ${styles.active}` : styles.link)}
                        >
                            {link.label}
                        </NavLink>
                    </li>
                ))}
            </ul>
        </nav>
    );
}
