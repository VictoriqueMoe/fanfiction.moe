import type { ReactNode } from "react";
import { NavLink, useNavigate } from "react-router";
import { profileHref } from "../../../domain/profile";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useLogout } from "../../../hooks/mutations/auth";
import { Button } from "../../Button/Button";
import styles from "./AccountLinks.module.css";
import { CountBadge } from "./CountBadge";

export type AccountLinksProps = {
    id?: string;
    className: string;
    username: string;
    notes: number;
    letters: number;
    admin: boolean;
    onTheme?: () => void;
};

type MenuLinkProps = {
    to: string;
    count?: number;
    children: ReactNode;
};

function MenuLink({ to, count = 0, children }: MenuLinkProps) {
    return (
        <li>
            <NavLink to={to} className={styles.item}>
                <span>{children}</span>
                {count > 0 && (
                    <>
                        <CountBadge count={count} />
                        <span className="visually-hidden">, {count} new</span>
                    </>
                )}
            </NavLink>
        </li>
    );
}

export function AccountLinks({ id, className, username, notes, letters, admin, onTheme }: AccountLinksProps) {
    const navigate = useNavigate();
    const logout = useLogout();

    return (
        <ul id={id} className={`${styles.list} ${className}`}>
            <MenuLink to={profileHref(username)}>Your profile</MenuLink>
            <MenuLink to="/notifications" count={notes}>
                {SITE_COPY.inbox}
            </MenuLink>
            <MenuLink to="/messages" count={letters}>
                {SITE_COPY.letters}
            </MenuLink>
            <MenuLink to="/shelf">{SITE_COPY.shelf}</MenuLink>
            {admin && <MenuLink to="/admin">Admin</MenuLink>}
            <li className={styles.divided}>
                {onTheme !== undefined && (
                    <Button size="small" onClick={onTheme}>
                        Theme
                    </Button>
                )}
                <Button
                    size="small"
                    disabled={logout.isPending}
                    onClick={() => logout.mutate(undefined, { onSuccess: () => navigate("/") })}
                >
                    Log out
                </Button>
            </li>
        </ul>
    );
}
