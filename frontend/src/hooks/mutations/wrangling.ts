import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    approveCategory,
    approveCharacter,
    mergeCategory,
    mergeCharacter,
    moveCharacter,
    moveStories,
    rejectCategory,
    rejectCharacter,
    renameCategory,
    renameCharacter,
    setCategoryMediaType,
} from "../../api/endpoints/wrangling";
import { queryKeys } from "../../api/queryKeys";

async function refreshWrangling(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.wrangling.all }),
        qc.invalidateQueries({ queryKey: queryKeys.works.all }),
    ]);
}

export function useWrangleActions() {
    const qc = useQueryClient();
    const onSuccess = () => refreshWrangling(qc);

    return {
        approveCategory: useMutation({ mutationFn: approveCategory, onSuccess }),
        renameCategory: useMutation({ mutationFn: renameCategory, onSuccess }),
        setMediaType: useMutation({ mutationFn: setCategoryMediaType, onSuccess }),
        mergeCategory: useMutation({ mutationFn: mergeCategory, onSuccess }),
        rejectCategory: useMutation({ mutationFn: rejectCategory, onSuccess }),
        approveCharacter: useMutation({ mutationFn: approveCharacter, onSuccess }),
        renameCharacter: useMutation({ mutationFn: renameCharacter, onSuccess }),
        moveCharacter: useMutation({ mutationFn: moveCharacter, onSuccess }),
        mergeCharacter: useMutation({ mutationFn: mergeCharacter, onSuccess }),
        rejectCharacter: useMutation({ mutationFn: rejectCharacter, onSuccess }),
        moveStories: useMutation({ mutationFn: moveStories, onSuccess }),
    };
}
