import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { TextAreaField } from "../../components/FormField/controls";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { RequestSlipList } from "../../components/library/RequestSlip/RequestSlip";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ToggleGroup } from "../../components/ToggleGroup/ToggleGroup";
import { useCreateSuggestion } from "../../hooks/mutations/suggestions";
import { useSuggestions } from "../../hooks/queries/suggestions";
import { useAuth } from "../../hooks/useAuth";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import type { SuggestionFilter } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { SuggestionSlip } from "./SuggestionSlip";
import styles from "./Suggestions.module.css";

const FILTERS: readonly { value: SuggestionFilter; label: string }[] = [
    { value: "open", label: "Open" },
    { value: "done", label: "Done" },
    { value: "archived", label: "Archived" },
    { value: "all", label: "All" },
];

function filterFrom(raw: string | null): SuggestionFilter {
    return raw === "done" || raw === "archived" || raw === "all" ? raw : "open";
}

function SuggestionComposer() {
    const create = useCreateSuggestion();
    const [draft, setDraft] = useState("");

    return (
        <form
            className={styles.composer}
            onSubmit={event => {
                event.preventDefault();
                create.mutate(
                    { body: draft.trim() },
                    {
                        onSuccess: () => {
                            setDraft("");
                        },
                    },
                );
            }}
        >
            <TextAreaField
                label="Your suggestion"
                rows={4}
                value={draft}
                onChange={event => {
                    setDraft(event.target.value);
                }}
            />
            {create.error !== null && (
                <Banner tone="danger">{errorMessage(create.error, "The suggestion could not be sent.")}</Banner>
            )}
            <div className={styles.actions}>
                <Button type="submit" variant="primary" disabled={draft.trim() === "" || create.isPending}>
                    Send suggestion
                </Button>
            </div>
        </form>
    );
}

export function SuggestionsPage() {
    usePageTitle("Suggestions");
    const { user } = useAuth();
    const [params] = useSearchParams();
    const table = usePagedList();
    const view = useTableView("suggestions");
    const filter = filterFrom(params.get("status"));
    const { suggestions, loading, error } = useSuggestions(filter, table.query);
    const list = suggestions?.suggestions ?? [];

    return (
        <div className={styles.page}>
            <PageTitle
                title="Suggestions"
                lede="Ideas for the site and problems you have found. The site is run by one person, who reads every suggestion and marks it done once it is in."
            />
            {user === null ? (
                <p className={styles.muted}>
                    <Link to="/login">Log in</Link> to make a suggestion.
                </p>
            ) : (
                <SuggestionComposer />
            )}
            <ToggleGroup
                label="Which suggestions"
                value={filter}
                options={FILTERS}
                onChange={next => {
                    table.setFilter("status", next === "open" ? null : next);
                }}
            />
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The suggestions could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            <PaginatedTable
                label="Suggestions"
                table={table}
                total={suggestions?.total ?? null}
                view={view}
                empty={filter === "open" ? "No open suggestions." : "No suggestions here."}
            >
                {list.length > 0 && (
                    <RequestSlipList view={view.mode}>
                        {list.map(suggestion => (
                            <SuggestionSlip key={suggestion.id} suggestion={suggestion} linked />
                        ))}
                    </RequestSlipList>
                )}
            </PaginatedTable>
        </div>
    );
}
