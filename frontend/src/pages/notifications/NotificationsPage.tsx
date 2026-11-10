import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { NoteList } from "../../components/library/NoteList/NoteList";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { counted } from "../../domain/works";
import { useMarkAllNotificationsRead } from "../../hooks/mutations/notifications";
import { useNotifications, useUnreadCount } from "../../hooks/queries/notifications";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { NotificationShow } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./NotificationsPage.module.css";

function showFrom(raw: string | null): NotificationShow {
    return raw === "all" ? "all" : "unread";
}

export function NotificationsPage() {
    usePageTitle("Notifications");
    const [params] = useSearchParams();
    const table = usePagedList();
    const show = showFrom(params.get("show"));
    const { list, loading, error } = useNotifications(show, table.query, true);
    const { count } = useUnreadCount(true);
    const markAll = useMarkAllNotificationsRead();
    const notifications = list?.notifications ?? [];
    const [now] = useState(() => new Date());

    return (
        <div className={styles.page}>
            <PageTitle
                title="Notes for you"
                lede={count === 0 ? "You have read every note." : `${counted(count, "new note", "new notes")}.`}
                actions={
                    <Button disabled={count === 0 || markAll.isPending} onClick={() => markAll.mutate()}>
                        Mark all as read
                    </Button>
                }
            />

            <PaperSheet label="Your notes">
                <ToggleGroup
                    label="Which notes"
                    value={show}
                    options={[
                        { value: "unread", label: count === 0 ? "Unread" : `Unread (${count})` },
                        { value: "all", label: "All" },
                    ]}
                    onChange={next => {
                        table.setFilter("show", next === "unread" ? null : next);
                    }}
                />

                {error !== null && (
                    <Banner tone="danger">{errorMessage(error, "Notifications could not be loaded.")}</Banner>
                )}
                {loading && <p role="status">Loading…</p>}

                <PaginatedTable
                    label="Notes"
                    table={table}
                    total={list?.total ?? null}
                    empty={
                        show === "unread" ? (
                            <>
                                Nothing new. <Link to="/notifications?show=all">See every note</Link>
                            </>
                        ) : (
                            "Nothing here yet. Comments, replies and mentions will show up here."
                        )
                    }
                >
                    {notifications.length > 0 && <NoteList notifications={notifications} now={now} />}
                </PaginatedTable>
            </PaperSheet>
        </div>
    );
}
