import { useId } from "react";
import { Link } from "react-router";
import { SITE_COPY } from "../../../domain/siteCopy";
import { Button } from "../../Button/Button";
import { MAIN_NAV_LINK_COUNT, MainNav } from "./MainNav";
import styles from "./MoreMenu.module.css";
import { useDropdown } from "./useDropdown";

export type MoreMenuProps = {
    folded: number;
};

export function MoreMenu({ folded }: MoreMenuProps) {
    const menuId = useId();
    const { open, setOpen, wrapperRef, triggerRef } = useDropdown();

    return (
        <div ref={wrapperRef} className={styles.wrapper}>
            <Button
                ref={triggerRef}
                size="small"
                variant="ghost"
                aria-expanded={open}
                aria-controls={menuId}
                onClick={() => {
                    setOpen(!open);
                }}
            >
                More
                <span className={styles.caret} aria-hidden="true">
                    ▾
                </span>
            </Button>
            {open && (
                <div id={menuId} className={styles.menu}>
                    {folded < MAIN_NAV_LINK_COUNT && (
                        <MainNav className={styles.links} label="More pages" start={folded} />
                    )}
                    <Link to="/search" className={styles.item}>
                        {SITE_COPY.advancedSearch}
                    </Link>
                </div>
            )}
        </div>
    );
}
