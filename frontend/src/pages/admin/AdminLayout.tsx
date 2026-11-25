import { Navigate, useLocation } from "react-router";
import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { type SectionLink, SectionNav } from "../../components/SectionNav/SectionNav";
import type { StaffPermission } from "../../domain/permissions";
import { useAuth } from "../../hooks/useAuth";
import styles from "./AdminPage.module.css";

type AdminSection = SectionLink & {
    permission: StaffPermission;
};

const SECTIONS: readonly AdminSection[] = [
    { to: "/admin/users", label: "Members", permission: "view_users" },
    { to: "/admin/reports", label: "Reports", permission: "manage_reports" },
    { to: "/admin/wrangling", label: "Wrangling", permission: "wrangle_categories" },
    { to: "/admin/audit-log", label: "Audit log", permission: "view_audit_log" },
    { to: "/admin/invites", label: "Invites", permission: "manage_roles" },
    { to: "/admin/roles", label: "Roles", permission: "manage_roles" },
    { to: "/admin/announcements", label: "Announcements", permission: "manage_settings" },
    { to: "/admin/genres", label: "Genres", permission: "manage_settings" },
    { to: "/admin/banned-gifs", label: "Banned GIFs", permission: "manage_settings" },
    { to: "/admin/settings", label: "Settings", permission: "manage_settings" },
];

export function AdminLayout() {
    const { permissions } = useAuth();
    const location = useLocation();
    const links = SECTIONS.filter(section => permissions.includes(section.permission));

    if (location.pathname === "/admin" && links.length > 0) {
        return <Navigate to={links[0].to} replace />;
    }

    return (
        <div className={styles.layout}>
            <PageTitle
                title="The back office"
                lede="Members, reports, wrangling, roles, invites, announcements, genres and the site’s settings."
            />
            {links.length > 0 ? (
                <SectionNav label="Administration" links={links} />
            ) : (
                <p className={styles.muted}>Your role can open the admin area, but no section in it yet.</p>
            )}
            <HeldOutlet />
        </div>
    );
}
