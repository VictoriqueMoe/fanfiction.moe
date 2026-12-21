import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { Choice } from "../../components/Choice/Choice";
import { ConfirmDialog } from "../../components/ConfirmDialog/ConfirmDialog";
import { TextField } from "../../components/FormField/controls";
import { SimpleTextEditor } from "../../components/SimpleTextEditor/SimpleTextEditor";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { TapedNote } from "../../components/library/TapedNote/TapedNote";
import { StoryTextEditor } from "../../components/StoryTextEditor/StoryTextEditor";
import { chapterHref, chapterTitle, countFormat, MAX_CHAPTER_NOTES_LENGTH, storyHref } from "../../domain/works";
import { useCreateChapter, useDeleteChapter, useUpdateChapter } from "../../hooks/mutations/works";
import { useChapter, useWork } from "../../hooks/queries/works";
import { usePageTitle } from "../../hooks/usePageTitle";
import { MAX_CHAPTER_BYTES } from "../../hooks/useStoryEditor";
import type { Chapter } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./PostWorkPage.module.css";

export function ChapterEditorPage() {
    const { workId = "", chapterNumber } = useParams();
    const number = chapterNumber === undefined ? 0 : Number(chapterNumber);
    const { work, loading } = useWork(workId);
    const existing = useChapter(workId, number);
    const action = number > 0 ? `Edit chapter ${number}` : "New chapter";
    usePageTitle(work === null ? undefined : `${action}: ${work.title}`);

    if (loading || (number > 0 && existing.loading)) {
        return <p role="status">Loading…</p>;
    }

    if (work === null || (number > 0 && existing.chapter === null)) {
        return <NotFoundPage />;
    }

    return (
        <ChapterForm
            key={existing.chapter?.id ?? "new"}
            workId={work.id}
            workTitle={work.title}
            nextNumber={work.chapter_count + 1}
            existing={existing.chapter}
            listed={work.status !== "draft" && work.visibility !== "unlisted"}
        />
    );
}

type ChapterFormProps = {
    workId: string;
    workTitle: string;
    nextNumber: number;
    existing: Chapter | null;
    listed: boolean;
};

function ChapterForm({ workId, workTitle, nextNumber, existing, listed }: ChapterFormProps) {
    const navigate = useNavigate();
    const [title, setTitle] = useState(existing?.title ?? "");
    const [body, setBody] = useState(existing?.body ?? "");
    const [notesBefore, setNotesBefore] = useState(existing?.notes_before ?? "");
    const [notesAfter, setNotesAfter] = useState(existing?.notes_after ?? "");
    const [showAsUpdate, setShowAsUpdate] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const input = { title, body, notes_before: notesBefore.trim(), notes_after: notesAfter.trim() };
    const create = useCreateChapter();
    const save = useUpdateChapter();
    const remove = useDeleteChapter();
    const bytes = new TextEncoder().encode(body).length;
    const empty = body.replaceAll(/<[^>]*>/g, "").trim() === "";
    const error = create.error ?? save.error;
    const pending = create.isPending || save.isPending || remove.isPending;

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: storyHref(workId), label: workTitle }]}
                title={existing === null ? `Chapter ${nextNumber}` : `Edit chapter ${existing.chapter_number}`}
            />
            <form
                className={styles.form}
                onSubmit={event => {
                    event.preventDefault();
                    if (existing === null) {
                        create.mutate(
                            { workId, input },
                            {
                                onSuccess: () => {
                                    navigate(chapterHref(workId, nextNumber));
                                },
                            },
                        );
                        return;
                    }

                    save.mutate(
                        { chapterId: existing.id, input: { ...input, show_as_update: showAsUpdate } },
                        {
                            onSuccess: () => {
                                navigate(chapterHref(workId, existing.chapter_number));
                            },
                        },
                    );
                }}
            >
                <div className={styles.main}>
                    <PaperSheet label="Chapter">
                        <TextField
                            label="Chapter title"
                            value={title}
                            onChange={event => {
                                setTitle(event.target.value);
                            }}
                        />
                        <SimpleTextEditor
                            label="Chapter notes"
                            hint="Shown above this chapter."
                            rows={3}
                            maxLength={MAX_CHAPTER_NOTES_LENGTH}
                            value={notesBefore}
                            onChange={setNotesBefore}
                        />
                        <StoryTextEditor
                            label="Chapter text (required)"
                            content={body}
                            chapter={{
                                title: chapterTitle({
                                    title: title.trim(),
                                    chapter_number: existing?.chapter_number ?? nextNumber,
                                }),
                                notesBefore,
                                notesAfter,
                            }}
                            onChange={setBody}
                        />
                        <SimpleTextEditor
                            label="End notes"
                            hint="Shown below this chapter."
                            rows={3}
                            maxLength={MAX_CHAPTER_NOTES_LENGTH}
                            value={notesAfter}
                            onChange={setNotesAfter}
                        />
                    </PaperSheet>
                </div>
                <aside className={styles.desk} aria-labelledby="chapter-desk-title">
                    <TapedNote tone="butter">
                        <div className={styles.deskBody}>
                            <h2 id="chapter-desk-title" className={styles.deskTitle}>
                                {existing === null ? "Post the chapter" : "Save the chapter"}
                            </h2>
                            <p className={styles.kept}>
                                {countFormat.format(Math.round(bytes / 1024))} KB of{" "}
                                {countFormat.format(MAX_CHAPTER_BYTES / 1024)} KB used.
                            </p>
                            {bytes > MAX_CHAPTER_BYTES && (
                                <Banner tone="warning">
                                    This chapter is longer than 2 MB. Split it into two chapters.
                                </Banner>
                            )}
                            {error !== null && (
                                <Banner tone="danger">{errorMessage(error, "The chapter could not be saved.")}</Banner>
                            )}
                            {existing !== null && listed && (
                                <Choice
                                    type="checkbox"
                                    label="Show this as an update"
                                    hint="Moves the story to the top of Just returned to the shelves. Leave it off for small fixes."
                                    checked={showAsUpdate}
                                    onChange={event => {
                                        setShowAsUpdate(event.target.checked);
                                    }}
                                />
                            )}
                            <div className={styles.actions}>
                                <Button
                                    type="submit"
                                    variant="primary"
                                    size="large"
                                    disabled={empty || bytes > MAX_CHAPTER_BYTES || pending}
                                >
                                    {existing === null ? "Post chapter" : "Save chapter"}
                                </Button>
                                <ButtonLink to={storyHref(workId)} variant="ghost" size="large">
                                    Cancel
                                </ButtonLink>
                                {existing !== null && (
                                    <Button
                                        variant="ghost"
                                        size="large"
                                        disabled={pending}
                                        aria-haspopup="dialog"
                                        onClick={() => {
                                            setDeleting(true);
                                        }}
                                    >
                                        Delete chapter
                                    </Button>
                                )}
                            </div>
                        </div>
                    </TapedNote>
                </aside>
            </form>
            {existing !== null && (
                <ConfirmDialog
                    isOpen={deleting}
                    title={`Delete chapter ${existing.chapter_number}?`}
                    confirm="Delete the chapter"
                    keep="Keep it"
                    pending={remove.isPending}
                    error={remove.error}
                    fallback="The chapter could not be deleted."
                    onConfirm={() => {
                        remove.mutate(existing.id, {
                            onSuccess: () => {
                                navigate(storyHref(workId));
                            },
                        });
                    }}
                    onClose={() => {
                        setDeleting(false);
                        remove.reset();
                    }}
                >
                    <p>The chapter and its comments are removed for good. This cannot be undone.</p>
                </ConfirmDialog>
            )}
        </div>
    );
}
