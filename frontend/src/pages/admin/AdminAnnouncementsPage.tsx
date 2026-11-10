import { useState } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { TextAreaField, TextField } from "../../components/FormField/controls";
import { Modal } from "../../components/Modal/Modal";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ToggleGroup, type ToggleOption } from "../../components/ToggleGroup/ToggleGroup";
import { AnnouncedBy } from "../../components/AnnouncedBy/AnnouncedBy";
import { announcementHref, announcementHtml } from "../../domain/announcements";
import { formatDate } from "../../domain/works";
import {
    useCreateAnnouncement,
    useDeleteAnnouncement,
    usePinAnnouncement,
    useUpdateAnnouncement,
} from "../../hooks/mutations/announcements";
import { useAnnouncements } from "../../hooks/queries/announcements";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import type { Announcement } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AdminPage.module.css";

type Editing = { kind: "new" } | { kind: "existing"; announcement: Announcement };

type EditorView = "write" | "preview";

const EDITOR_VIEWS: readonly ToggleOption<EditorView>[] = [
    { value: "write", label: "Write" },
    { value: "preview", label: "Preview" },
];

type AnnouncementFormProps = {
    editing: Editing;
    onDone: () => void;
};

function AnnouncementForm({ editing, onDone }: AnnouncementFormProps) {
    const existing = editing.kind === "existing" ? editing.announcement : null;
    const [title, setTitle] = useState(existing?.title ?? "");
    const [body, setBody] = useState(existing?.body ?? "");
    const [view, setView] = useState<EditorView>("write");
    const create = useCreateAnnouncement();
    const update = useUpdateAnnouncement();
    const failure = create.error ?? update.error;
    const saving = create.isPending || update.isPending;

    return (
        <form
            aria-labelledby="announcement-editor-title"
            className={styles.form}
            onSubmit={event => {
                event.preventDefault();
                const input = { title: title.trim(), body };
                if (existing === null) {
                    create.mutate(input, { onSuccess: onDone });
                    return;
                }

                update.mutate({ id: existing.id, input }, { onSuccess: onDone });
            }}
        >
            <h3 id="announcement-editor-title">{existing === null ? "New announcement" : "Edit the announcement"}</h3>
            <TextField
                label="Title"
                maxLength={200}
                value={title}
                onChange={event => {
                    setTitle(event.target.value);
                }}
            />
            <ToggleGroup<EditorView> label="Write or preview" options={EDITOR_VIEWS} value={view} onChange={setView} />
            {view === "write" ? (
                <TextAreaField
                    label="Announcement"
                    hint="Markdown works: **bold**, *italics*, [a link](https://example.com), # a heading, - a list, > a quote."
                    rows={12}
                    value={body}
                    placeholder="What is new?"
                    onChange={event => {
                        setBody(event.target.value);
                    }}
                />
            ) : (
                <section aria-label="Preview" className={styles.preview}>
                    {body.trim() === "" ? (
                        <p className={styles.muted}>Nothing to preview yet.</p>
                    ) : (
                        <ChapterBody html={announcementHtml(body)} />
                    )}
                </section>
            )}
            {failure !== null && (
                <Banner tone="danger" takeFocus>
                    {errorMessage(failure, "The announcement could not be saved.")}
                </Banner>
            )}
            <div className={styles.actions}>
                <Button type="submit" variant="primary" disabled={title.trim() === "" || body.trim() === "" || saving}>
                    {existing === null ? "Publish" : "Save the changes"}
                </Button>
                <Button variant="ghost" onClick={onDone}>
                    Cancel
                </Button>
            </div>
        </form>
    );
}

export function AdminAnnouncementsPage() {
    usePageTitle("Back office: Announcements");
    const table = usePagedList();
    const { announcements, loading, error } = useAnnouncements(table.query);
    const [editing, setEditing] = useState<Editing | null>(null);
    const [doomed, setDoomed] = useState<Announcement | null>(null);
    const pin = usePinAnnouncement();
    const remove = useDeleteAnnouncement();
    const list = announcements?.announcements ?? [];

    const closeDelete = () => {
        setDoomed(null);
        remove.reset();
    };

    return (
        <section className={styles.section} aria-labelledby="announcements-title">
            <h2 id="announcements-title">Announcements</h2>
            <p className={styles.muted}>
                Announcements are listed for everyone at <Link to="/announcements">Announcements</Link>. The newest one,
                or a pinned one, is shown on the home page until a reader has seen it. Members who are online are told
                straight away, and anyone named with @ gets a note.
            </p>
            {editing === null ? (
                <div className={styles.actions}>
                    <Button
                        variant="primary"
                        onClick={() => {
                            setEditing({ kind: "new" });
                        }}
                    >
                        Write an announcement
                    </Button>
                </div>
            ) : (
                <AnnouncementForm
                    key={editing.kind === "existing" ? editing.announcement.id : "new"}
                    editing={editing}
                    onDone={() => {
                        setEditing(null);
                    }}
                />
            )}
            {pin.error !== null && (
                <Banner tone="danger">{errorMessage(pin.error, "The announcement could not be pinned.")}</Banner>
            )}
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The announcements could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading announcements…</p>}
            <PaginatedTable
                label="Announcements"
                table={table}
                total={announcements?.total ?? null}
                empty="Nothing has been announced yet."
            >
                <ul className={styles.rows}>
                    {list.map(announcement => (
                        <li key={announcement.id} className={styles.entry}>
                            <div className={styles.entryHead}>
                                <strong dir="auto">
                                    <Link to={announcementHref(announcement.id)}>{announcement.title}</Link>
                                    {announcement.pinned && " (pinned)"}
                                </strong>
                                <div className={styles.actions}>
                                    <Button
                                        size="small"
                                        onClick={() => {
                                            setEditing({ kind: "existing", announcement });
                                        }}
                                    >
                                        Edit
                                    </Button>
                                    <Button
                                        size="small"
                                        disabled={pin.isPending}
                                        onClick={() => {
                                            pin.mutate({ id: announcement.id, pinned: !announcement.pinned });
                                        }}
                                    >
                                        {announcement.pinned ? "Unpin" : "Pin"}
                                    </Button>
                                    <Button
                                        size="small"
                                        variant="danger"
                                        onClick={() => {
                                            setDoomed(announcement);
                                        }}
                                    >
                                        Delete
                                    </Button>
                                </div>
                            </div>
                            <span className={styles.muted}>
                                <AnnouncedBy author={announcement.author} />, {formatDate(announcement.created_at)}
                            </span>
                        </li>
                    ))}
                </ul>
            </PaginatedTable>
            <Modal
                isOpen={doomed !== null}
                onClose={closeDelete}
                title="Delete this announcement?"
                footer={
                    <>
                        <Button onClick={closeDelete}>Keep it</Button>
                        <Button
                            variant="danger"
                            disabled={remove.isPending}
                            onClick={() => {
                                if (doomed !== null) {
                                    remove.mutate(doomed.id, { onSuccess: closeDelete });
                                }
                            }}
                        >
                            Delete it and its comments
                        </Button>
                    </>
                }
            >
                <p dir="auto">“{doomed?.title}” and every comment on it are removed, and it cannot be undone.</p>
                {remove.error !== null && (
                    <Banner tone="danger">
                        {errorMessage(remove.error, "The announcement could not be deleted.")}
                    </Banner>
                )}
            </Modal>
        </section>
    );
}
