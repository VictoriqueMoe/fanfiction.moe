import { useLocation } from "react-router";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { TextLink } from "../../components/TextLink/TextLink";
import { roleLabel } from "../../domain/roles";
import { formatDate } from "../../domain/works";
import { useAdminUsers } from "../../hooks/queries/admin";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { AdminUserItem } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type UserRowProps = {
    user: AdminUserItem;
};

function UserRow({ user }: UserRowProps) {
    return (
        <li className={styles.row}>
            <div className={styles.who}>
                <AuthorLink author={user} />
                <span className={styles.muted}>@{user.username}</span>
                <TextLink to={`/admin/users/${user.id}`} tone="muted">
                    Manage
                </TextLink>
            </div>
            <div className={styles.tags}>
                {user.role !== undefined && user.role !== "" && (
                    <span className={styles.tag}>{roleLabel(user.role)}</span>
                )}
                {user.banned && <span className={`${styles.tag} ${styles.danger}`}>Banned</span>}
                {user.locked && <span className={`${styles.tag} ${styles.warning}`}>Locked</span>}
            </div>
            <span className={styles.muted}>Joined {formatDate(user.created_at)}</span>
        </li>
    );
}

export function AdminUsersPage() {
    usePageTitle("Back office: Members");
    const table = usePagedList();
    const { users, loading, error } = useAdminUsers(table.query);
    const { state } = useLocation();
    const deleted =
        typeof state === "object" && state !== null && "deleted" in state && typeof state.deleted === "string"
            ? state.deleted
            : null;

    return (
        <section className={styles.section} aria-labelledby="members-title">
            <h2 id="members-title">Members</h2>
            {deleted !== null && <Banner tone="success">{deleted}’s account was deleted.</Banner>}
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The member list could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading members…</p>}
            <PaginatedTable
                label="Members"
                table={table}
                total={users?.total ?? null}
                totalCapped={users?.total_capped ?? false}
                searchLabel="Find a member by username or display name"
                empty="No members yet."
            >
                <ul className={styles.rows}>
                    {(users?.users ?? []).map(user => (
                        <UserRow key={user.id} user={user} />
                    ))}
                </ul>
            </PaginatedTable>
        </section>
    );
}
