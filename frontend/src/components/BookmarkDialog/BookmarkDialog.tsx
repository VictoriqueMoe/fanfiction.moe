import { useState } from "react";
import { useRemoveBookmark, useSaveBookmark } from "../../hooks/mutations/shelf";
import type { Bookmark } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import { Choice, ChoiceGroup } from "../Choice/Choice";
import { TextAreaField } from "../FormField/controls";
import { Modal } from "../Modal/Modal";
import styles from "./BookmarkDialog.module.css";

export type BookmarkDialogProps = {
    workId: string;
    title: string;
    existing: Bookmark | null;
    onClose: () => void;
};

type Reach = "private" | "public" | "rec";

function reachOf(bookmark: Bookmark | null): Reach {
    if (bookmark === null || bookmark.is_private) {
        return "private";
    }

    return bookmark.is_rec ? "rec" : "public";
}

export function BookmarkDialog({ workId, title, existing, onClose }: BookmarkDialogProps) {
    const [notes, setNotes] = useState(existing?.notes ?? "");
    const [reach, setReach] = useState<Reach>(reachOf(existing));
    const save = useSaveBookmark();
    const remove = useRemoveBookmark();
    const failure = save.error ?? remove.error;

    return (
        <Modal
            isOpen
            title={existing === null ? `Bookmark ${title}` : `Your bookmark of ${title}`}
            onClose={onClose}
            footer={
                <>
                    {existing !== null && (
                        <Button
                            variant="ghost"
                            className={styles.remove}
                            disabled={remove.isPending}
                            onClick={() => {
                                remove.mutate(workId, { onSuccess: onClose });
                            }}
                        >
                            Remove bookmark
                        </Button>
                    )}
                    <Button onClick={onClose}>Cancel</Button>
                    <Button
                        variant="primary"
                        disabled={save.isPending}
                        onClick={() => {
                            save.mutate(
                                {
                                    workId,
                                    input: { notes, is_private: reach === "private", is_rec: reach === "rec" },
                                },
                                { onSuccess: onClose },
                            );
                        }}
                    >
                        Save bookmark
                    </Button>
                </>
            }
        >
            <div className={styles.body}>
                <TextAreaField
                    label="Notes (optional)"
                    hint="Why you kept it, where you stopped, anything you want to remember."
                    rows={4}
                    maxLength={5000}
                    value={notes}
                    onChange={event => {
                        setNotes(event.target.value);
                    }}
                />
                <ChoiceGroup legend="Who can see it">
                    <Choice
                        type="radio"
                        name="bookmark-reach"
                        label="Only me"
                        checked={reach === "private"}
                        onChange={() => {
                            setReach("private");
                        }}
                    />
                    <Choice
                        type="radio"
                        name="bookmark-reach"
                        label="Everyone"
                        hint="It shows with your public bookmarks."
                        checked={reach === "public"}
                        onChange={() => {
                            setReach("public");
                        }}
                    />
                    <Choice
                        type="radio"
                        name="bookmark-reach"
                        label="Everyone, as a recommendation"
                        hint="Marked as one you recommend to other readers."
                        checked={reach === "rec"}
                        onChange={() => {
                            setReach("rec");
                        }}
                    />
                </ChoiceGroup>
                {failure !== null && (
                    <Banner tone="danger">{errorMessage(failure, "The bookmark could not be saved.")}</Banner>
                )}
            </div>
        </Modal>
    );
}
