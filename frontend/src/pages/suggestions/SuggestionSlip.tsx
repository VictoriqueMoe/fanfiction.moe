import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { CommentBody } from "../../components/CommentBody/CommentBody";
import { RequestSlip } from "../../components/library/RequestSlip/RequestSlip";
import { authorName, formatDate } from "../../domain/works";
import { useSetSuggestionStatus } from "../../hooks/mutations/suggestions";
import { useAuth } from "../../hooks/useAuth";
import type { Suggestion } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Suggestions.module.css";

export type SuggestionSlipProps = {
    suggestion: Suggestion;
    linked: boolean;
};

export function SuggestionSlip({ suggestion, linked }: SuggestionSlipProps) {
    const { permissions } = useAuth();
    const change = useSetSuggestionStatus();
    const canResolve = permissions.includes("manage_settings");
    const sent = `Sent by ${authorName(suggestion.author)} on ${formatDate(suggestion.created_at)}`;

    return (
        <RequestSlip stamp={suggestion.status}>
            <p className={styles.when}>{linked ? <Link to={`/suggestions/${suggestion.id}`}>{sent}</Link> : sent}</p>
            <CommentBody body={suggestion.body} media={[]} />
            {canResolve && (
                <div className={styles.actions}>
                    {suggestion.status !== "done" && (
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
                    {suggestion.status !== "archived" && (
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
