import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    approveCategory,
    approveCharacter,
    approveFanMadeCharacter,
    makeCharacterOriginal,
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
    const onKindChange = async (_: void, id: string) => {
        await Promise.all([
            refreshWrangling(qc),
            qc.invalidateQueries({ queryKey: queryKeys.universes.character(id) }),
        ]);
    };

    return {
        approveCategory: useMutation({ mutationFn: approveCategory, onSuccess }),
        renameCategory: useMutation({ mutationFn: renameCategory, onSuccess }),
        setMediaType: useMutation({ mutationFn: setCategoryMediaType, onSuccess }),
        mergeCategory: useMutation({ mutationFn: mergeCategory, onSuccess }),
        rejectCategory: useMutation({ mutationFn: rejectCategory, onSuccess }),
        approveCharacter: useMutation({ mutationFn: approveCharacter, onSuccess }),
        approveFanMade: useMutation({ mutationFn: approveFanMadeCharacter, onSuccess: onKindChange }),
        makeOriginal: useMutation({ mutationFn: makeCharacterOriginal, onSuccess: onKindChange }),
        renameCharacter: useMutation({ mutationFn: renameCharacter, onSuccess }),
        moveCharacter: useMutation({ mutationFn: moveCharacter, onSuccess }),
        mergeCharacter: useMutation({ mutationFn: mergeCharacter, onSuccess }),
        rejectCharacter: useMutation({ mutationFn: rejectCharacter, onSuccess }),
        moveStories: useMutation({ mutationFn: moveStories, onSuccess }),
    };
}
