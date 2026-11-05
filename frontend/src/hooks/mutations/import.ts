import { useMutation, useQueryClient } from "@tanstack/react-query";
import { importStories } from "../../api/endpoints/import";
import { queryKeys } from "../../api/queryKeys";

export function useImportStories() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: importStories,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.works.all }),
    });
}
