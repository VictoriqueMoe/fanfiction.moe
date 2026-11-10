import { useState } from "react";
import { AuthorLink } from "../../components/AuthorLink/AuthorLink";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { CommentBody } from "../../components/CommentBody/CommentBody";
import { TextAreaField } from "../../components/FormField/controls";
import { RequestSlip } from "../../components/library/RequestSlip/RequestSlip";
import { TextLink } from "../../components/TextLink/TextLink";
import { counted, formatDate } from "../../domain/works";
import { useSetSuggestionStatus, useUpdateSuggestion } from "../../hooks/mutations/suggestions";
import { useAuth } from "../../hooks/useAuth";
import type { Suggestion } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Suggestions.module.css";

export type SuggestionSlipProps = {
    suggestion: Suggestion;
    linked: boolean;
};

export function SuggestionSlip({ suggestion, linked }: SuggestionSlipProps) {
    const { user, permissions } = useAuth();
    const change = useSetSuggestionStatus();
    const edit = useUpdateSuggestion();
    const [editing, setEditing] = useState(false);
    const [draft, setDraft] = useState(suggestion.body);
    const canResolve = permissions.includes("manage_settings");
    const mine = user !== null && user.id === suggestion.author.id;

    return (
        <RequestSlip stamp={suggestion.status}>
            <p className={styles.when}>
                Sent by <AuthorLink author={suggestion.author} /> on {formatDate(suggestion.created_at)}
                {suggestion.edited_at !== undefined && `, edited ${formatDate(suggestion.edited_at)}`}
            </p>
            {editing ? (
                <form
                    className={styles.editForm}
                    onSubmit={event => {
                        event.preventDefault();
                        edit.mutate(
                            { id: suggestion.id, input: { body: draft.trim() } },
                            {
                                onSuccess: () => {
                                    setEditing(false);
                                },
                            },
                        );
                    }}
                >
                    <TextAreaField
                        label="Edit your suggestion"
                        labelHidden
                        rows={5}
                        value={draft}
                        onChange={event => {
                            setDraft(event.target.value);
                        }}
                    />
                    {edit.error !== null && (
                        <Banner tone="danger">{errorMessage(edit.error, "The suggestion could not be saved.")}</Banner>
                    )}
                    <div className={styles.actions}>
                        <Button
                            type="submit"
                            size="small"
                            variant="primary"
                            disabled={draft.trim() === "" || edit.isPending}
                        >
                            Save
                        </Button>
                        <Button
                            size="small"
                            variant="ghost"
                            onClick={() => {
                                setEditing(false);
                                setDraft(suggestion.body);
                            }}
                        >
                            Cancel
                        </Button>
                    </div>
                </form>
            ) : (
                <CommentBody body={suggestion.body} media={[]} />
            )}
            {linked && (
                <p>
                    <TextLink to={`/suggestions/${suggestion.id}#comments`}>
                        {suggestion.comment_count === 0
                            ? "Open to comment"
                            : counted(suggestion.comment_count, "comment", "comments")}
                    </TextLink>
                </p>
            )}
            {(canResolve || (mine && !editing)) && (
                <div className={styles.actions}>
                    {mine && !editing && (
                        <Button
                            size="small"
                            variant="ghost"
                            onClick={() => {
                                setDraft(suggestion.body);
                                setEditing(true);
                            }}
                        >
                            Edit
                        </Button>
                    )}
                    {canResolve && suggestion.status !== "done" && (
                        <Button
                            size="small"
                            variant="primary"
                            disabled={change.isPending}
                            onClick={() => {
                                change.mutate({ id: suggestion.id, status: "done" });
                            }}
                        >
                            Mark as done
                        </Button>
                    )}
                    {canResolve && suggestion.status !== "archived" && (
                        <Button
                            size="small"
                            disabled={change.isPending}
                            onClick={() => {
                                change.mutate({ id: suggestion.id, status: "archived" });
                            }}
                        >
                            Archive
                        </Button>
                    )}
                </div>
            )}
            {change.error !== null && (
                <Banner tone="danger">{errorMessage(change.error, "The suggestion could not be changed.")}</Banner>
            )}
        </RequestSlip>
    );
}
