import { type SubmitEvent, useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextField } from "../../components/FormField/controls";
import { Pagination } from "../../components/Pagination/Pagination";
import { roleLabel } from "../../domain/roles";
import { formatDate } from "../../domain/works";
import { ADMIN_USERS_PAGE_SIZE, useAdminUsers } from "../../hooks/queries/admin";
import type { AdminUserItem } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type UserRowProps = {
    user: AdminUserItem;
};

function pageFrom(raw: string | null): number {
    const parsed = Number.parseInt(raw ?? "1", 10);

    return Number.isNaN(parsed) || parsed < 1 ? 1 : parsed;
}

function UserRow({ user }: UserRowProps) {
    return (
        <li className={styles.row}>
            <div className={styles.who}>
                <Link to={`/admin/users/${user.id}`}>{user.display_name || user.username}</Link>
                <span className={styles.muted}>@{user.username}</span>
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
    const [params, setParams] = useSearchParams();
    const search = params.get("search") ?? "";
    const page = pageFrom(params.get("page"));
    const [draft, setDraft] = useState(search);
    const { users, loading, error } = useAdminUsers(search, (page - 1) * ADMIN_USERS_PAGE_SIZE);

    function handleSearch(event: SubmitEvent<HTMLFormElement>) {
        event.preventDefault();

        const next = new URLSearchParams();
        if (draft.trim() !== "") {
            next.set("search", draft.trim());
        }

        setParams(next);
    }

    function hrefFor(target: number): string {
        const next = new URLSearchParams(params);
        next.set("page", String(target));

        return `/admin/users?${next.toString()}`;
    }

    const pageCount = users === null ? 1 : Math.max(1, Math.ceil(users.total / ADMIN_USERS_PAGE_SIZE));

    return (
        <section className={styles.section} aria-labelledby="members-title">
            <h2 id="members-title">Members</h2>
            <form role="search" className={styles.search} onSubmit={handleSearch}>
                <TextField
                    label="Find a member"
                    hint="Search usernames and display names."
                    type="search"
                    value={draft}
                    onChange={event => setDraft(event.target.value)}
                />
                <Button type="submit">Search</Button>
            </form>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The member list could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading members…</p>}
            {users !== null && (
                <>
                    <p className={styles.muted}>
                        {users.total === 1 ? "1 member" : `${users.total} members`}
                        {search !== "" && ` matching “${search}”`}
                    </p>
                    {users.users.length === 0 ? (
                        <p>No member matches that search.</p>
                    ) : (
                        <ul className={styles.rows}>
                            {users.users.map(user => (
                                <UserRow key={user.id} user={user} />
                            ))}
                        </ul>
                    )}
                    <Pagination label="Member pages" page={page} pageCount={pageCount} hrefFor={hrefFor} />
                </>
            )}
        </section>
    );
}
