import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { groupedByType, SEARCH_GROUP_LABELS, searchResultHint } from "../../../domain/search";
import { SITE_COPY } from "../../../domain/siteCopy";
import { useQuickSearch } from "../../../hooks/queries/search";
import type { SearchEntityType, SearchResult } from "../../../types/api";
import { Button } from "../../Button/Button";
import { Combobox, type ComboOption } from "../../Combobox/Combobox";
import styles from "./HeaderSearch.module.css";

export type HeaderSearchProps = {
    className: string;
};

type Suggestion = { kind: "search"; query: string } | { kind: "result"; result: SearchResult };

const SUGGESTIONS_PER_TYPE = 4;
const SUGGESTION_ORDER: readonly SearchEntityType[] = [
    "fanfic",
    "fandom",
    "universe",
    "character",
    "user",
    "announcement",
];
const SUGGESTION_TYPES = SUGGESTION_ORDER.join(",");

function describeSuggestion(suggestion: Suggestion): ComboOption {
    if (suggestion.kind === "search") {
        return { id: "search", label: `Search stories for “${suggestion.query}”` };
    }

    return {
        id: `${suggestion.result.type}-${suggestion.result.id}`,
        label: suggestion.result.title,
        hint: searchResultHint(suggestion.result),
        group: SEARCH_GROUP_LABELS[suggestion.result.type],
    };
}

function suggestionHref(suggestion: Suggestion): string {
    return suggestion.kind === "search" ? `/search?q=${encodeURIComponent(suggestion.query)}` : suggestion.result.url;
}

export function HeaderSearch({ className }: HeaderSearchProps) {
    const navigate = useNavigate();
    const [query, setQuery] = useState("");
    const { results } = useQuickSearch(query, SUGGESTION_TYPES, SUGGESTIONS_PER_TYPE);

    return (
        <form
            role="search"
            className={`${styles.form} ${className}`}
            onSubmit={event => {
                event.preventDefault();
                navigate(`/search?q=${encodeURIComponent(query.trim())}`);
            }}
        >
            <Combobox<Suggestion>
                label={SITE_COPY.searchLabel}
                labelHidden
                placeholder={SITE_COPY.searchPlaceholder}
                search={text =>
                    text === ""
                        ? []
                        : [
                              { kind: "search", query: text },
                              ...groupedByType(results, SUGGESTION_ORDER).map(result => ({
                                  kind: "result" as const,
                                  result,
                              })),
                          ]
                }
                describe={describeSuggestion}
                onSelect={suggestion => {
                    navigate(suggestionHref(suggestion));
                }}
                onQueryChange={setQuery}
            />
            <Button type="submit" size="small">
                {SITE_COPY.searchButton}
            </Button>
            <Link to="/search" className={styles.advanced}>
                {SITE_COPY.advancedSearch}
            </Link>
        </form>
    );
}
