import { useMutation, useQueryClient } from "@tanstack/react-query";
import { createReport, resolveReport } from "../../api/endpoints/report";
import { queryKeys } from "../../api/queryKeys";

export function useCreateReport() {
    return useMutation({ mutationFn: createReport });
}

export function useResolveReport() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: resolveReport,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.reports.all }),
    });
}
