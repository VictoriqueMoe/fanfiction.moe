import { useState } from "react";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Choice } from "../../components/Choice/Choice";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { useUpdateRolePermissions } from "../../hooks/mutations/admin";
import { usePermissionSettings } from "../../hooks/queries/admin";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { PermissionCatalogueItem, RolePermissionsItem } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type RoleFormProps = {
    role: RolePermissionsItem;
    catalogue: readonly PermissionCatalogueItem[];
};

function sameSet(a: readonly string[], b: readonly string[]): boolean {
    return a.length === b.length && a.every(item => b.includes(item));
}

function RoleForm({ role, catalogue }: RoleFormProps) {
    const [granted, setGranted] = useState<string[]>(role.permissions);
    const update = useUpdateRolePermissions();
    const unchanged = sameSet(granted, role.permissions);

    function toggle(permission: string, on: boolean) {
        setGranted(current => (on ? [...current, permission] : current.filter(item => item !== permission)));
    }

    return (
        <PaperSheet labelledBy={`role-${role.role}`}>
            <h3 id={`role-${role.role}`}>{role.label}</h3>
            {update.error !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(update.error, "The permissions could not be saved.")}
                </Banner>
            )}
            <div className={styles.permissions}>
                {catalogue.map(item => (
                    <Choice
                        key={item.permission}
                        type="checkbox"
                        label={item.label}
                        checked={granted.includes(item.permission)}
                        onChange={event => toggle(item.permission, event.target.checked)}
                    />
                ))}
            </div>
            <div className={styles.actions}>
                <Button
                    variant="primary"
                    disabled={update.isPending || unchanged}
                    onClick={() => update.mutate({ role: role.role, permissions: granted })}
                >
                    Save {role.label.toLowerCase()} permissions
                </Button>
                {update.isSuccess && unchanged && <p role="status">Saved.</p>}
            </div>
        </PaperSheet>
    );
}

export function AdminRolesPage() {
    usePageTitle("Back office: Roles");
    const { permissions, loading, error } = usePermissionSettings();

    return (
        <section className={styles.section} aria-labelledby="roles-title">
            <h2 id="roles-title">Roles</h2>
            <p className={styles.muted}>
                Admins and the super admin can do everything. Choose what moderators and wranglers may do; site settings
                and roles stay with admins.
            </p>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The roles could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading roles…</p>}
            {permissions !== null && (
                <div className={styles.grid}>
                    {permissions.roles.map(role => (
                        <RoleForm
                            key={`${role.role}:${role.permissions.join(",")}`}
                            role={role}
                            catalogue={permissions.permissions}
                        />
                    ))}
                </div>
            )}
        </section>
    );
}
