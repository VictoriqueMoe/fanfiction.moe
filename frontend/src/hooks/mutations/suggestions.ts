import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createSuggestion, setSuggestionStatus, updateSuggestion } from "../../api/endpoints/suggestions";
import { queryKeys } from "../../api/queryKeys";

export function useCreateSuggestion() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: createSuggestion,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.suggestions.all }),
    });
}

export function useUpdateSuggestion() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: updateSuggestion,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.suggestions.all }),
    });
}

export function useSetSuggestionStatus() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: setSuggestionStatus,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.suggestions.all }),
    });
}
