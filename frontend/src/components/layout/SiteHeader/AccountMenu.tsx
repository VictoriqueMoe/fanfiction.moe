import { type ReactNode, useEffect, useId, useRef, useState } from "react";
import { NavLink, useLocation, useNavigate } from "react-router";
import { profileHref } from "../../../domain/profile";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useLogout } from "../../../hooks/mutations/auth";
import { Button } from "../../Button/Button";
import styles from "./AccountMenu.module.css";

export type AccountMenuProps = {
    name: string;
    username: string;
    notes: number;
    letters: number;
    admin: boolean;
};

type MenuLinkProps = {
    to: string;
    count?: number;
    children: ReactNode;
};

function shown(count: number): string {
    return count > 99 ? "99+" : String(count);
}

function MenuLink({ to, count = 0, children }: MenuLinkProps) {
    return (
        <li>
            <NavLink to={to} className={styles.item}>
                <span>{children}</span>
                {count > 0 && (
                    <>
                        <span className={styles.badge} aria-hidden="true">
                            {shown(count)}
                        </span>
                        <span className="visually-hidden">, {count} new</span>
                    </>
                )}
            </NavLink>
        </li>
    );
}

export function AccountMenu({ name, username, notes, letters, admin }: AccountMenuProps) {
    const menuId = useId();
    const [open, setOpen] = useState(false);
    const wrapperRef = useRef<HTMLDivElement>(null);
    const triggerRef = useRef<HTMLButtonElement>(null);
    const location = useLocation();
    const [shownPath, setShownPath] = useState(location.pathname);
    const navigate = useNavigate();
    const logout = useLogout();
    const waiting = notes + letters;

    if (shownPath !== location.pathname) {
        setShownPath(location.pathname);
        setOpen(false);
    }

    useEffect(() => {
        if (!open) {
            return;
        }

        const onPointer = (event: PointerEvent) => {
            if (event.target instanceof Node && !wrapperRef.current?.contains(event.target)) {
                setOpen(false);
            }
        };

        const onKey = (event: KeyboardEvent) => {
            if (event.key === "Escape") {
                setOpen(false);
                triggerRef.current?.focus();
            }
        };

        document.addEventListener("pointerdown", onPointer);
        document.addEventListener("keydown", onKey);

        return () => {
            document.removeEventListener("pointerdown", onPointer);
            document.removeEventListener("keydown", onKey);
        };
    }, [open]);

    return (
        <div ref={wrapperRef} className={styles.wrapper}>
            <Button
                ref={triggerRef}
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={menuId}
                aria-label={waiting === 0 ? `${name}, your menu` : `${name}, your menu, ${waiting} new`}
                onClick={() => {
                    setOpen(!open);
                }}
            >
                <span dir="auto">{name}</span>
                {waiting > 0 && (
                    <span className={styles.badge} aria-hidden="true">
                        {shown(waiting)}
                    </span>
                )}
                <span className={styles.caret} aria-hidden="true">
                    ▾
                </span>
            </Button>
            {open && (
                <ul id={menuId} className={styles.menu}>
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
                        <Button
                            size="small"
                            disabled={logout.isPending}
                            onClick={() => logout.mutate(undefined, { onSuccess: () => navigate("/") })}
                        >
                            Log out
                        </Button>
                    </li>
                </ul>
            )}
        </div>
    );
}
